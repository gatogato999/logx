package logx

import (
	"log/slog"
	"strings"
)

const redacted = "[REDACTED]"

// Keys (normalised: lower case, no '_' '-' or spaces) masked by default.
var defaultSensitive = []string{
	"password", "passwd", "pwd", "secret", "clientsecret", "token", "accesstoken",
	"refreshtoken", "apikey", "key", "authorization", "cookie", "setcookie",
	"pin", "credentials", "creditcardno", "cardnumber", "cvv", "privatekey",
}

// newReplacer builds the slog ReplaceAttr used by every sink.

func newReplacer(extra []string) func([]string, slog.Attr) slog.Attr {
	set := sensitiveSet(extra)
	return func(groups []string, a slog.Attr) slog.Attr {
		if _, hit := set[normKey(a.Key)]; hit {
			return slog.String(a.Key, firstN(a.Value.String(), 4)+redacted)
		}
		return a
	}
}

func firstN(s string, n int) string {
	runes := []rune(s)
	if len(runes) > n {
		return string(runes[:n])
	}
	return s
}

func normKey(k string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(k) {
		if r == '_' || r == '-' || r == ' ' {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func sensitiveSet(extra []string) map[string]struct{} {
	set := make(map[string]struct{}, len(defaultSensitive)+len(extra))
	for _, k := range defaultSensitive {
		set[k] = struct{}{}
	}
	for _, k := range extra {
		set[normKey(k)] = struct{}{}
	}
	return set
}
