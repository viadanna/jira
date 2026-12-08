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
	originPort := func(u *url.URL) string {
		if port := u.Port(); port != "" {
			return port
		}
		switch strings.ToLower(u.Scheme) {
		case "http":
			return "80"
		case "https":
			return "443"
		}
		return ""
	}
	if strings.EqualFold(req.URL.Scheme, t.endpoint.Scheme) &&
		strings.EqualFold(req.URL.Hostname(), t.endpoint.Hostname()) &&
		originPort(req.URL) == originPort(t.endpoint) {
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
