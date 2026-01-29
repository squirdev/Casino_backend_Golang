package utils

import (
	"context"
	"database/sql"
	"fmt"
	"game/modules"
	"github.com/apache/rocketmq-clients/golang"
	"github.com/bytedance/gopkg/util/xxhash3"
	"github.com/levi380/contrib/apollo"
	"github.com/levi380/contrib/conn"
	"github.com/levi380/contrib/fluent"
	session "github.com/levi380/contrib/session_cluster"
	"log"
	"net/url"
	"os"

	"strings"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/bsm/redislock"
	"github.com/valyala/fasthttp"
	"github.com/valyala/fastjson"
)

var (
	CheckKyc      bool
	Prefix        string
	GamePort      string
	GameRpcPort   string
	Socket5       string
	Flog          *fluent.Fluent
	Ctx           = context.Background()
	Locker        *redislock.Client
	MerchantDB    *sql.DB
	OrderDoris    *sql.DB
	MerchantRedis *redis.ClusterClient
	PlatConfig    PlatCfg_t
	SubPlatConfig PlatCfg_t
	a             = &fastjson.Arena{}
	Cfg           modules.Config
	Producer      golang.Producer
)

var topics = []string{"dev_game_record", "fat_game_record", "pcr_game_record", "uat_game_record", "fbt_game_record"}

type BuildInfo struct {
	Program        string
	GitReversion   string
	BuildTime      string
	BuildGoVersion string
}

func UTCUnix(fctx *fasthttp.RequestCtx) int64 {

	if fctx == nil {
		return time.Now().UTC().Unix()
	}

	return fctx.Time().UTC().Unix()
}

func UTCUnixMicro(fctx *fasthttp.RequestCtx) int64 {

	if fctx == nil {
		return time.Now().UTC().UnixMicro()
	}

	return fctx.Time().UTC().UnixMicro()
}

func UTCUnixMilli(fctx *fasthttp.RequestCtx) int64 {

	if fctx == nil {
		return time.Now().UTC().UnixMilli()
	}

	return fctx.Time().UTC().UnixMilli()
}

func Xxhash(str string, seed uint32) uint64 {

	ss := fmt.Sprintf("%s%d", str, seed)
	v := xxhash3.HashString(ss)

	return v
}

func Parse(b BuildInfo, uri, username, password, name, flag string) {

	cfg := modules.Config{}
	endpoints := strings.Split(uri, ",")

	config := apollo.New(endpoints, username, password)
	err := config.Parse(name, &cfg)
	if err != nil {
		log.Fatal("CfgParseERR", err)
	}

	platPath := "/filbet/platform.toml"
	subPlatPath := "/filbet/platform_sub.toml"
	if cfg.Prefix == "uat" {
		platPath = "/filbet/uat_platform.toml"
		subPlatPath = "/filbet/uat_platform_sub.toml"
	}

	fmt.Println("PlatCfgPath", platPath, subPlatPath)
	err = config.Parse(platPath, &PlatConfig)
	if err != nil {
		log.Fatal("PlatConfigParseERR", err)
	}
	err = config.Parse(subPlatPath, &SubPlatConfig)
	if err != nil {
		log.Fatal("SubPlatConfigParseERR", err)
	}

	config = nil
	Cfg = cfg
	fmt.Printf("utils.Parse.cfg.Db.Merchant=%v, cfg.Db.MaxIdleConn=%v, cfg.Db.MaxOpenConn=%v\n", cfg.Db.Merchant, cfg.Db.MaxIdleConn, cfg.Db.MaxOpenConn)
	MerchantDB = conn.InitDB(cfg.Db.Merchant, cfg.Db.MaxIdleConn, cfg.Db.MaxOpenConn)
	fmt.Printf("cfg.Redis.Addr=%v, cfg.Redis.Password=%v, cfg.Redis.Db=%v, cfg.Redis.PoolSize=%v\n", cfg.Redis.Addr, cfg.Redis.Password, cfg.Redis.Db, cfg.Redis.PoolSize)
	MerchantRedis = conn.InitRedisCluster(cfg.Redis.Addr, cfg.Redis.Password, cfg.Redis.Db, cfg.Redis.PoolSize)
	OrderDoris = conn.InitDB(cfg.Db.OrdersDoris, cfg.Db.MaxIdleConn, cfg.Db.MaxOpenConn)

	err = modules.InitKafka(cfg.Kafka.Brokers)
	if err != nil {
		fmt.Printf("InitKafka.err=%v\n", err)
		return
	}

	Flog, err = fluent.New(fluent.Config{
		FluentHost: cfg.Fluent.Host,
		FluentPort: cfg.Fluent.Port,
	})
	if err != nil {
		fmt.Printf("fluent.New error: %s", err.Error())
		os.Exit(1)
	}

	modules.InitConfig(&cfg)
	Locker = redislock.New(MerchantRedis)
	CheckKyc = cfg.Finance.CheckKyc
	Prefix = cfg.Prefix
	GamePort = cfg.Port.Game
	GameRpcPort = cfg.Port.GameRPC
	Socket5 = cfg.Sock5
	New(cfg.Sock5)
	session.New(MerchantRedis)
	if flag != "pull" {
		// 启动小飞机推送版本信息
		telegramBotNotice(b.Program, b.GitReversion, b.BuildTime, b.BuildGoVersion, flag, cfg.Prefix, cfg.Telebot.Proxy, cfg.Telebot.Token, cfg.Telebot.GroupID)
	}
}

func PushCallbackLog(ctx *fasthttp.RequestCtx, platform, responseBody string) {

	domain := string(ctx.Request.Header.Peek("domain"))
	requestURI := fmt.Sprintf("https://%s/%s", domain, ctx.QueryArgs().String())
	data := map[string]interface{}{
		"method":       string(ctx.Method()),
		"platform":     strings.ToLower(platform),
		"requestURI":   requestURI,
		"requestBody":  string(ctx.PostBody()),
		"responseBody": responseBody,
	}
	topic := "game_plat_callback"
	_ = Flog.Post(topic, data)
}

func Close() {

	Flog.Close()
	MerchantDB.Close()
	MerchantRedis.Close()
}

func ParamEncode(args map[string]string) string {

	if len(args) < 1 {
		return ""
	}

	data := url.Values{}
	for k, v := range args {
		data.Set(k, v)
	}
	return data.Encode()
}
