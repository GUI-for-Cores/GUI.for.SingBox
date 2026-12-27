package network

import (
	"context"
	"encoding/base64"
	"io"
	"net/http"
	"strings"
	"time"
)

type Response struct {
	Status  int         `json:"status"`
	Headers http.Header `json:"headers"`
	Body    string      `json:"body"`
	URL     string      `json:"url"`
}

func response(resp *http.Response, body string) Response {
	return Response{Status: resp.StatusCode, Headers: resp.Header, Body: body, URL: resp.Request.URL.String()}
}

func (c *Client) Request(ctx context.Context, method string, url string, headers map[string]string, body string, options RequestOptions) (Response, error) {
	client := NewHTTPClient(c, options.ClientOptions)
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var headerTimeout *time.Timer
	if options.Stream != "" {
		client.Timeout = 0
		headerTimeout = time.AfterFunc(Timeout(options.Timeout), cancel)
		defer headerTimeout.Stop()
	}

	req, err := http.NewRequestWithContext(ctx, method, url, strings.NewReader(body))
	if err != nil {
		return Response{}, err
	}

	req.Header = requestHeaders(headers)
	if options.Stream != "" && req.Header.Get("Accept") == "" {
		req.Header.Set("Accept", "text/event-stream")
	}

	resp, err := client.Do(req)
	if headerTimeout != nil {
		headerTimeout.Stop()
	}
	if err != nil {
		return Response{}, err
	}
	defer resp.Body.Close()

	if options.Stream != "" && strings.Contains(strings.ToLower(resp.Header.Get("Content-Type")), "text/event-stream") {
		return c.readEventStream(resp, options.Stream)
	}

	if options.Stream != "" {
		bodyTimeout := time.AfterFunc(Timeout(options.Timeout), cancel)
		defer bodyTimeout.Stop()
	}

	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return Response{}, err
	}

	if options.Mode == "Binary" {
		return response(resp, base64.StdEncoding.EncodeToString(b)), nil
	}

	return response(resp, string(b)), nil
}
