package middleware

import (
	b64 "encoding/base64"
	"fmt"
	"net/url"

	"github.com/twmb/murmur3"
	"github.com/valyala/fasthttp"
)

func checkHeaderMiddleware(ctx *fasthttp.RequestCtx) (string, bool) {

	var (
		allows = map[string]bool{
			"/member/version":             true,
			"/member/needcode":            true,
			"/member/game/hot/list":       true,
			"/member/game/rec/list":       true,
			"/member/game/fav/list":       true,
			"/member/game/search":         true,
			"/member/game/list":           true,
			"/member/platform/list":       true,
			"/member/platform/venue/list": true,
			"/member/game/detail":         true,
		}
	)

	path := string(ctx.Path())
	if _, ok := allows[path]; ok {
		return "", true
	}

	device := string(ctx.Request.Header.Peek("d"))
	reqTime := string(ctx.Request.Header.Peek("X-Ca-Timestamp"))
	nonce := string(ctx.Request.Header.Peek("X-Ca-Nonce"))

	keys := uint32(24)
	if reqTime == "" {
		//fmt.Println("reqTime = ")
		return "forbidden", false
	}
	if nonce == "" {
		//fmt.Println("nonce = ")
		return "forbidden", false
	}

	uri := string(ctx.RequestURI())
	decodedValue, err := url.QueryUnescape(uri)
	if err != nil {
		fmt.Println("url.QueryUnescape = ", err.Error())
		return "forbidden", false
	}

	if ctx.IsGet() {

		str := fmt.Sprintf("%s%s%s", device, reqTime, decodedValue)
		h2 := verify(str, keys)
		if h2 != nonce {
			fmt.Println("GET device = ", device)
			fmt.Println("GET h2 = ", h2)
			fmt.Println("GET nonce = ", nonce)
			fmt.Println("GET str = ", str)
			return "forbidden", false
		}
	} else if ctx.IsPost() {

		bb := ctx.PostBody()
		sEnc := b64.StdEncoding.EncodeToString(bb)

		str := fmt.Sprintf("%s%s%s%s", sEnc, device, reqTime, decodedValue)
		h2 := verify(str, keys)
		if h2 != nonce {
			fmt.Println("POST device = ", device)
			fmt.Println("POST h2 = ", h2)
			fmt.Println("POST nonce = ", nonce)
			fmt.Println("POST PostBody = ", string(bb))
			fmt.Println("POST str = ", str)
			return "forbidden", false
		}

		/*
			data, err := base64.StdEncoding.DecodeString(b)
			if err != nil {
				fmt.Println("POST DecodeString err = ", err.Error())
				return forbidden
			}

			decryptData := xxtea.Decrypt(data, []byte(keys))
			//decryptData := string(xxtea.Decrypt(data, []byte(keys)))
			args.ParseBytes(decryptData)

			postArgs := ctx.PostArgs()
			postArgs.Reset()
			args.CopyTo(postArgs)
		*/
	} else {
		return "forbidden", false
	}

	return "", true
}

func verify(str string, seed uint32) string {

	h32 := murmur3.SeedNew32(seed)
	h32.Write([]byte(str))
	v := h32.Sum32()

	return fmt.Sprintf("%d", v)
}

func isFullWidth(r rune) bool {
	return (r >= 'Ａ' && r <= 'Ｚ') || (r >= 'ａ' && r <= 'ｚ')
}
