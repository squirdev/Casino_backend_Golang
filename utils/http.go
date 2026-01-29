package utils

import (
	"crypto/tls"
	"fmt"
	"github.com/levi380/contrib/helper"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/valyala/fasthttp/fasthttpproxy"

	"github.com/valyala/fasthttp"
)

var (
	fc *fasthttp.Client
)

const (
	apiTimeOut = time.Second * 20
)

func MqttPublish(topic, payload string) error {

	//subject := fmt.Sprintf("%s/%s", Prefix, topic)
	//
	//fmt.Println("MqttPublish subject = ", subject, "topic = ", topic)
	//id := helper.GenId()
	//obj := a.NewObject()
	//
	//obj.Set("qos", a.NewNumberInt(1))
	//obj.Set("retain", a.NewFalse())
	//obj.Set("topic", a.NewStringBytes([]byte(subject)))
	//obj.Set("payload", a.NewStringBytes([]byte(payload)))
	//obj.Set("clientid", a.NewStringBytes([]byte(id)))
	//
	//str := obj.MarshalTo(nil)
	//mctx := context.Background()
	//mctx, cancel := context.WithTimeout(mctx, 5*time.Second)
	//defer cancel()
	//
	//return Qmt.Publish(mctx, subject, str, mqtt.AtLeastOnce)
	return nil
}

func pushLog(headers map[string]string, requestBody []byte, username, name, requestURI string, code int, body []byte, cost time.Duration, err error) {

	ts := time.Now()
	data := map[string]interface{}{
		"requestURI":  requestURI,
		"requestBody": string(requestBody),
		"statusCode":  fmt.Sprintf("%d", code),
		"time_cost":   fmt.Sprintf("%v", cost),
		"body":        string(body),
		"level":       "info",
		"err":         "",
		"platform":    name,
		"username":    username,
	}

	if username == "pull" {
		data["_index"] = fmt.Sprintf("%s_pull_%04d%02d", Prefix, ts.Year(), ts.Month())
	}

	if headers != nil {
		params := url.Values{}
		for k, v := range headers {
			params.Set(k, v)
		}
		data["headers"] = params.Encode()
	}

	if err != nil {
		data["err"] = err.Error()
		data["level"] = "warm"
	}
	if code != fasthttp.StatusCreated && code != fasthttp.StatusOK {
		data["level"] = "warm"
	}

	topic := "game_plat_http"
	_ = Flog.Post(topic, data)
}

func HttpDoTimeout(requestBody []byte, method string, requestURI string, headers map[string]string, timeout time.Duration) ([]byte, int, error) {

	req := fasthttp.AcquireRequest()
	resp := fasthttp.AcquireResponse()

	defer func() {
		fasthttp.ReleaseResponse(resp)
		fasthttp.ReleaseRequest(req)
	}()

	req.SetRequestURI(requestURI)
	req.Header.SetMethod(method)

	switch method {
	case "POST", "PUT":
		req.SetBody(requestBody)
	case "GET":
		if requestBody != nil {
			req.SetBody(requestBody)
		}
	}

	if headers != nil {
		for k, v := range headers {
			req.Header.Set(k, v)
		}
	}

	// time.Second * 30
	err := fc.DoTimeout(req, resp, timeout)
	return resp.SwapBody(nil), resp.StatusCode(), err
}

type RetryConfig struct {
	Retries    int
	RetryDelay time.Duration
}

func HttpDoTimeoutWithRetry(requestBody []byte, method string, requestURI string, headers map[string]string, timeout time.Duration, cfg ...RetryConfig) (int, []byte, error) {
	// 默认配置
	retries := 3
	retryDelay := 2 * time.Second

	if len(cfg) > 0 {
		if cfg[0].Retries > 0 {
			retries = cfg[0].Retries
		}
		if cfg[0].RetryDelay > 0 {
			retryDelay = cfg[0].RetryDelay
		}
	}

	var (
		statusCode int
		body       []byte
		err        error
	)

	for i := 0; i < retries; i++ {
		body, statusCode, err = helper.HttpDoTimeout(requestBody, method, requestURI, headers, timeout)
		if err == nil && statusCode >= 200 && statusCode < 300 {
			return statusCode, body, nil
		}

		if i < retries-1 {
			time.Sleep(retryDelay)
		}
	}

	return statusCode, body, err
}

func HttpPostWithPushLog(requestBody []byte, username, name, requestURI string, headers map[string]string) (int, []byte, error) {

	st := time.Now()
	body, statusCode, err := HttpDoTimeout(requestBody, "POST", requestURI, headers, apiTimeOut)
	pushLog(headers, requestBody, username, name, requestURI, statusCode, body, time.Since(st), err)

	return statusCode, body, err
}

func HttpGetWithPushLog(username, name, requestURI string) (int, []byte, error) {

	st := time.Now()
	headers := map[string]string{}
	body, statusCode, err := HttpDoTimeout(nil, "GET", requestURI, headers, apiTimeOut)
	pushLog(nil, nil, username, name, requestURI, statusCode, body, time.Since(st), err)

	return statusCode, body, err
}

func HttpGetHeaderWithPushLog(username, name, requestURI string, headers map[string]string) (int, []byte, error) {

	st := time.Now()
	body, statusCode, err := HttpDoTimeout(nil, "GET", requestURI, headers, apiTimeOut)
	pushLog(headers, nil, username, name, requestURI, statusCode, body, time.Since(st), err)

	return statusCode, body, err
}

func New(socks5 string) {

	fc = &fasthttp.Client{
		MaxConnsPerHost: 60000,
		TLSConfig:       &tls.Config{InsecureSkipVerify: true},
		ReadTimeout:     apiTimeOut,
		WriteTimeout:    apiTimeOut,
	}

	if socks5 != "0.0.0.0" {
		fmt.Printf("socks5=%v\n", socks5)
		proxyDialer := fasthttpproxy.FasthttpHTTPDialerTimeout(socks5, apiTimeOut)
		fc.Dial = proxyDialer
	}
}

func StdHttp1Request(mode, urlStr string, headers map[string]string, body io.Reader) ([]byte, int, error) {
	// 强制使用 HTTP/1.1
	transport := &http.Transport{
		TLSNextProto: make(map[string]func(authority string, c *tls.Conn) http.RoundTripper),
		TLSClientConfig: &tls.Config{
			Renegotiation: tls.RenegotiateOnceAsClient,
		},
	}

	client := &http.Client{
		Timeout:   30 * time.Second,
		Transport: transport,
	}

	req, err := http.NewRequest(mode, urlStr, body)
	if err != nil {
		return nil, 0, fmt.Errorf("创建请求失败: %v", err)
	}

	for key, value := range headers {
		req.Header.Set(key, value)
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("请求失败: %v", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, 0, fmt.Errorf("读取响应失败: %v", err)
	}

	return respBody, resp.StatusCode, nil
}
