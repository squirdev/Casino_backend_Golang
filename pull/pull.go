package pull

import (
	"fmt"
	"github.com/valyala/bytebufferpool"
	"github.com/valyala/fasthttp"
	"time"
)

var (
	topic = "game_record"
)

type Plat_t interface {
	//拉单
	PullOrder(args []string) error
}

var (
	evo      pull_evo_t
	pg       pull_pg_t
	cq9      pull_cq9_t
	habanero pull_habanero_t
	gemini   pull_gemini_t
	fastspin pull_fastspin_t
	playtech pull_playtech_t
)

var (
	Pull = map[string]Plat_t{
		"evo":      evo,
		"pg":       pg,
		"cq9":      cq9,
		"habanero": habanero,
		"gemini":   gemini,
		"fastspin": fastspin,
		"playtech": playtech,
	}
)

func gunzip(p []byte) ([]byte, error) {

	var bb bytebufferpool.ByteBuffer
	_, err := fasthttp.WriteGunzip(&bb, p)
	if err != nil {
		return nil, err
	}
	return bb.B, nil
}

// OrderPullServ 拉单服务 厂商 node
func OrderPullServ(args ...string) {

	if len(args) != 2 {
		fmt.Println("args error")
		return
	}

	venue := args[0]
	cmd, ok := Pull[venue]
	if !ok {
		fmt.Println("venue not supported", venue)
		return
	}

	venueSleeps := map[string]int{
		"evo":      1,
		"pg":       5,
		"cq9":      2,
		"habanero": 2,
		"gemini":   2,
		"fastspin": 1,
		"playtech": 1,
	}

	node := args[1]
	for {

		pullArgs := []string{
			"min", node,
		}

		err := cmd.PullOrder(pullArgs)
		if err != nil {
			fmt.Println("OrderPullServ.PullOrder.ERR", venue, node, err)
		}

		sleeps, ok1 := venueSleeps[venue]
		if !ok1 {
			sleeps = 1
		}
		time.Sleep(time.Duration(sleeps) * time.Minute)
	}
}
