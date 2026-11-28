package reconciler

import (
	"net"
	"net/url"
	"strings"
)

// appAddress is raw, an app's base URL, in the form ownership records it:
// scheme and host in lower case, without the scheme's default port or a
// trailing slash.
func appAddress(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return raw
	}
	scheme := strings.ToLower(u.Scheme)
	host := strings.ToLower(u.Hostname())
	port := u.Port()
	if (scheme == "http" && port == "80") || (scheme == "https" && port == "443") {
		port = ""
	}
	if port != "" {
		host = net.JoinHostPort(host, port)
	} else if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	return (&url.URL{Scheme: scheme, Host: host, Path: strings.TrimRight(u.Path, "/")}).String()
}

// moved reports whether ownership recorded at recorded belongs to another app
// than the one at reached. Ownership recorded at no address, as by 0.10, is
// taken as the reached app's.
func moved(recorded, reached string) bool {
	return recorded != "" && reached != "" && recorded != reached
}

// count is how many items managed lists.
func count(managed map[string][]string) int {
	n := 0
	for _, names := range managed {
		n += len(names)
	}
	return n
}
