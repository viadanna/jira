package jiracli

import (
	"net/http"
	"net/url"
	"strings"
)

type proxyAPIKeyTransport struct {
	base     http.RoundTripper
	endpoint *url.URL
	key      string
}

func (t *proxyAPIKeyTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if strings.EqualFold(req.URL.Scheme, t.endpoint.Scheme) && strings.EqualFold(req.URL.Host, t.endpoint.Host) {
		copy := *req
		copy.Header = make(http.Header, len(req.Header))
		for name, values := range req.Header {
			copy.Header[name] = append([]string(nil), values...)
		}
		copy.Header.Set("X-Api-Key", t.key)
		return t.base.RoundTrip(&copy)
	}
	return t.base.RoundTrip(req)
}
