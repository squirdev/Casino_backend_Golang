package utils

import (
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

var (
	mu            sync.Mutex
	messageBuffer []string
	flushTimer    *time.Timer
)

func telegramBotNotice(program, gitReversion, buildTime, buildGoVersion, flag, prefix, proxy, token string, chatId int64) {

	var localIp string
	proxy = "0.0.0.0"
	ts := time.Now()
	httpClient := &http.Client{Timeout: 5 * time.Second}
	//fmt.Println("proxy:", proxy)
	if len(proxy) > 0 && proxy != "0.0.0.0" {
		proxyUrl, _ := url.Parse(fmt.Sprintf(`http://%s`, proxy))
		httpClient = &http.Client{Transport: &http.Transport{Proxy: http.ProxyURL(proxyUrl)}, Timeout: 5 * time.Second}
		fmt.Println("使用了代理")
	}
	bot, err := tgbotapi.NewBotAPIWithClient(token, tgbotapi.APIEndpoint, httpClient)
	if err != nil {
		fmt.Printf("bot init error: %s\n", err.Error())
		return
	}

	bot.Debug = false
	format := "‼️‼️%s服务启动‼️‼️\r\n✅✅✅✅✅✅️\r\n⚠️Datetime: \t%s\r\n⚠️GitReversion: \t%s\r\n⚠️BuildTime: \t%s\r\n⚠️BuildGoVersion: \t%s\r\n⚠️Hostname: \t%s\r\n⚠️IP: \t%s\r\n⚠️Flag: \t%s\r\n⚠️Prefix: \t%s\n✨ ✨ ✨ ✨ ✨ ✨\r\n"
	hostname, err := os.Hostname()
	if err != nil {
		fmt.Printf("bot init os.Hostname error: %s\n", err.Error())
		return
	}

	addrs, err := net.InterfaceAddrs()
	if err != nil {
		fmt.Printf("bot init net.InterfaceAddrs() error: %s\n", err.Error())
		return
	}

	for _, address := range addrs {
		// 检查ip地址判断是否回环地址
		if ipnet, ok := address.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
			if ipnet.IP.To4() != nil {
				localIp = ipnet.IP.String()
				break
			}
		}
	}

	msg := tgbotapi.NewMessage(chatId, "")
	msg.Text = fmt.Sprintf(format, program, ts.Format("2006-01-02 15:04:05"), gitReversion, buildTime, buildGoVersion, hostname, localIp, flag, prefix)
	if _, err := bot.Send(msg); err != nil {
		fmt.Println("tgbot error : ", err.Error())
	}
}

func TgSend(format string, a ...any) {
	message := fmt.Sprintf(format, a...)
	bufferSize := 10
	wasEmpty := len(messageBuffer) == 0
	messageBuffer = append(messageBuffer, message)
	if len(messageBuffer) > bufferSize {
		messageBuffer = messageBuffer[len(messageBuffer)-bufferSize:]
	}
	if wasEmpty {
		// Start 5s timer only on first message of batch (fixed window from first)
		flushTimer = time.AfterFunc(time.Minute, func() {
			mu.Lock()
			if len(messageBuffer) > 0 {
				combined := strings.Join(messageBuffer, "\n")
				messageBuffer = nil
				flushTimer = nil
				mu.Unlock()
				sendCombined(fmt.Sprintf("%v\n%v", Cfg.Prefix, combined), Cfg.Telebot.Token, Cfg.Telebot.GroupID)
			} else {
				flushTimer = nil
				mu.Unlock()
			}
		})
	}
	// Subsequent messages during window append without resetting timer
}

func TgSendNow(format string, a ...any) {
	message := fmt.Sprintf(format, a...)
	sendCombined(fmt.Sprintf("%v\n%v", Cfg.Prefix, message), Cfg.Telebot.Token, Cfg.Telebot.GroupID)
}

func sendCombined(combined string, tgToken string, tgGroupId int64) {
	httpClient := &http.Client{Timeout: 5 * time.Second}
	bot, err := tgbotapi.NewBotAPIWithClient(tgToken, tgbotapi.APIEndpoint, httpClient)
	if err != nil {
		fmt.Printf("bot init error: %s\n", err.Error())
		return
	}

	bot.Debug = false
	msg := tgbotapi.NewMessage(tgGroupId, "")
	msg.Text = fmt.Sprintf("```\n%s\n```", combined)
	msg.ParseMode = tgbotapi.ModeMarkdownV2
	if _, err := bot.Send(msg); err != nil {
		fmt.Println("tgbot error : ", err.Error())
	}
}
