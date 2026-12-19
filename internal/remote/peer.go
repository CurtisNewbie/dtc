package remote

import (
	"net"
	"net/http"
	"strings"
)

func PeerIP(remoteAddr string) string {
	host, _, err := net.SplitHostPort(strings.TrimSpace(remoteAddr))
	if err == nil {
		return host
	}
	return strings.TrimSpace(remoteAddr)
}

func IsLoopbackRequest(r *http.Request) bool {
	ip := net.ParseIP(PeerIP(r.RemoteAddr))
	return ip != nil && ip.IsLoopback()
}
