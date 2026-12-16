package secrets

import (
	"net/url"
	"strings"
)

// FieldKey folds casing and punctuation so protocol spellings match Secret references.
func FieldKey(name string) string {
	return strings.Map(func(r rune) rune {
		if 'a' <= r && r <= 'z' || '0' <= r && r <= '9' {
			return r
		}
		return -1
	}, strings.ToLower(name))
}

// IsCredentialField recognizes credential aliases and private field metadata
// used by provider APIs. Unknown fields are not assumed to be credentials.
func IsCredentialField(name string, privacy any) bool {
	if privacy != nil {
		s, ok := privacy.(string)
		if !ok {
			return true
		}
		switch strings.ToLower(s) {
		case "", "normal", "none":
		default:
			return true
		}
	}
	key := FieldKey(name)
	if at := strings.LastIndexByte(name, '.'); at >= 0 && IsCredentialField(name[at+1:], nil) {
		return true
	}
	switch key {
	case "username", "authusername", "login", "email", "pin", "authorization", "proxyauthorization",
		"credentials", "headers", "customheaders", "httpheaders", "privatekey", "clientkey", "auth", "authkey",
		"command", "postprocessingcmd", "scriptargs", "flowplugins", "accesskey", "sshkey", "oauth", "oauth2", "bearer":
		return true
	}
	for _, suffix := range []string{
		"user", "password", "passwd", "pass", "key", "token", "secret", "cookie", "cookies", "webhookurl", "botapi", "authheader",
	} {
		if strings.HasSuffix(key, suffix) {
			return true
		}
	}
	for _, part := range []string{
		"password", "passphrase", "apikey", "token", "secret", "cookie", "webhook", "authorization", "credential",
	} {
		if strings.Contains(key, part) {
			return true
		}
	}
	return false
}

// SensitiveText catches known secret values and common credential-bearing
// string formats as a backstop. It cannot identify an arbitrary unknown secret.
func SensitiveText(text string) bool {
	if IsMasked(text) || Redact(text) != text {
		return true
	}
	lower := strings.ToLower(strings.TrimSpace(text))
	if strings.HasPrefix(lower, "bearer ") || strings.HasPrefix(lower, "basic ") || strings.Contains(lower, "-----begin ") {
		return true
	}
	if strings.Contains(text, "://") {
		u, err := url.Parse(text)
		return err != nil || u.User != nil || u.RawQuery != "" || u.Fragment != ""
	}
	return false
}
