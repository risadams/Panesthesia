package panes

import (
	"errors"
	"net"
	"net/url"
	"strings"
)

var errAddress = errors.New("that isn't a web address")

// address turns what someone types into a full address. A site on this computer rarely has a
// certificate, so those get http, and all others https.
func address(typed string) (string, error) {
	typed = strings.TrimSpace(typed)
	if !strings.Contains(typed, "://") {
		typed = "//" + typed
	}
	u, err := url.Parse(typed)
	if err != nil || u.Hostname() == "" || strings.ContainsAny(u.Host, " \t") {
		return "", errAddress
	}
	switch u.Scheme {
	case "":
		u.Scheme = "https"
		if local(u.Hostname()) {
			u.Scheme = "http"
		}
	case "http", "https":
	default:
		return "", errAddress
	}
	if u.Path == "" {
		u.Path = "/" // As the browser has it, so that both write it the same way.
	}
	return u.String(), nil
}

func local(host string) bool {
	if host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && (ip.IsLoopback() || ip.IsPrivate())
}
