package remote

import (
	"net"
	"net/url"
	"sort"
	"strconv"
	"strings"

	"github.com/CurtisNewbie/ticketbox/internal/config"
	"github.com/curtisnewbie/miso/miso"
)

func NormalizeBaseUrl(raw string) (string, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" || strings.ContainsAny(raw, "?#") {
		return "", false
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", false
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", false
	}
	if u.Opaque != "" || u.User != nil || u.Host == "" || u.Hostname() == "" {
		return "", false
	}
	if u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return "", false
	}
	if u.Path != "" && u.Path != "/" {
		return "", false
	}
	if u.RawPath != "" && u.RawPath != "/" {
		return "", false
	}
	return u.Scheme + "://" + u.Host, true
}

func ConfiguredBaseUrl() string {
	raw := strings.TrimSpace(miso.GetPropStr(config.PropRemoteBaseUrl))
	if raw == "" {
		return ""
	}
	normalized, ok := NormalizeBaseUrl(raw)
	if !ok {
		return ""
	}
	return normalized
}

func IsLoopbackHost(host string) bool {
	host = strings.TrimSpace(host)
	host = strings.TrimPrefix(strings.TrimSuffix(host, "]"), "[")
	if ip := net.ParseIP(host); ip != nil {
		return ip.IsLoopback()
	}
	return strings.EqualFold(host, "localhost")
}

func RemoteListening() bool {
	return !IsLoopbackHost(miso.GetPropStr(miso.PropServerHost))
}

func ActualPort() int {
	if port := miso.GetPropInt(miso.PropServerActualPort); port > 0 {
		return port
	}
	return miso.GetPropInt(miso.PropServerPort)
}

func LanOrigins(rail miso.Rail, port int) []string {
	ifaces, err := net.Interfaces()
	if err != nil {
		rail.Warnf("Failed to list network interfaces for Remote link origins: %v", err)
		return []string{}
	}
	sort.Slice(ifaces, func(i, j int) bool { return ifaces[i].Index < ifaces[j].Index })
	origins := make([]string, 0)
	seen := map[string]bool{}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			rail.Warnf("Failed to list addresses for network interface %s: %v", iface.Name, err)
			continue
		}
		for _, addr := range addrs {
			var ip net.IP
			switch a := addr.(type) {
			case *net.IPNet:
				ip = a.IP
			case *net.IPAddr:
				ip = a.IP
			}
			v4 := ip.To4()
			if v4 == nil || v4.IsLoopback() || v4.IsUnspecified() || v4.IsLinkLocalUnicast() {
				continue
			}
			text := v4.String()
			if seen[text] {
				continue
			}
			seen[text] = true
			if port > 0 {
				origins = append(origins, "http://"+net.JoinHostPort(text, strconv.Itoa(port)))
			} else {
				origins = append(origins, "http://"+text)
			}
		}
	}
	return origins
}

func Candidates(rail miso.Rail) []string {
	if base := ConfiguredBaseUrl(); base != "" {
		return []string{base}
	}
	return LanOrigins(rail, ActualPort())
}
