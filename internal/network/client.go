package network

import (
	"crypto/tls"
	"net/http"
	"net/url"
	"sync"
	"time"
)

// Client shares transports across requests, transfers and server proxy responses.
type Client struct {
	Resolve    func(string) string
	Emit       func(string, ...any) bool
	transports sync.Map // requestTransportKey -> *http.Transport
}

type ClientOptions struct {
	Proxy    string
	Insecure bool
	Redirect bool
	Timeout  int
}

type RequestOptions struct {
	ClientOptions
	FileField string
	SHA256    string `json:"Sha256"`
	Stream    string
	Mode      string // Binary / Text
}

type requestTransportKey struct {
	Proxy    string
	Insecure bool
}

func requestProxy(proxyAddr string) func(*http.Request) (*url.URL, error) {
	proxy := http.ProxyFromEnvironment

	if proxyAddr != "" {
		proxyUrl, err := url.Parse(proxyAddr)
		if err == nil {
			proxy = http.ProxyURL(proxyUrl)
		}
	}

	return proxy
}

func Timeout(timeout int) time.Duration {
	if timeout <= 0 {
		return 15 * time.Second
	}
	return time.Duration(timeout) * time.Second
}

func requestHeaders(headers map[string]string) http.Header {
	header := make(http.Header, len(headers))
	for key, value := range headers {
		header.Set(key, value)
	}
	return header
}

func (c *Client) requestTransport(options ClientOptions) *http.Transport {
	key := requestTransportKey{
		Proxy:    options.Proxy,
		Insecure: options.Insecure,
	}

	if value, ok := c.transports.Load(key); ok {
		return value.(*http.Transport)
	}

	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = requestProxy(options.Proxy)
	if options.Insecure {
		transport.TLSClientConfig = &tls.Config{
			InsecureSkipVerify: true,
		}
	}

	value, loaded := c.transports.LoadOrStore(key, transport)
	if loaded {
		transport.CloseIdleConnections()
	}

	return value.(*http.Transport)
}

func (c *Client) ServiceShutdown() error {
	c.transports.Range(func(key, value any) bool {
		value.(*http.Transport).CloseIdleConnections()
		c.transports.Delete(key)
		return true
	})
	return nil
}

// NewHTTPClient is shared with the local proxy. It is not a bound service method.
func NewHTTPClient(c *Client, options ClientOptions) *http.Client {
	return &http.Client{
		Timeout:   Timeout(options.Timeout),
		Transport: c.requestTransport(options),
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if !options.Redirect {
				return http.ErrUseLastResponse
			}
			return nil
		},
	}
}
