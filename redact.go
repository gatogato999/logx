package logx

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"unicode/utf8"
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
		// for masking
		if _, hit := set[normKey(a.Key)]; hit {
			return slog.String(a.Key, maskString(a.Value.String()))
		}
		switch a.Value.Kind() {
		// for error attributes
		case slog.KindAny:
			if err, ok := a.Value.Any().(error); ok && err != nil {
				return slog.Attr{Key: a.Key, Value: slog.GroupValue(errorAttrs(err)...)}
			}
		}
		return a
	}
}

func maskString(s string) string {
	return firstN(s, 4) + redacted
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

// MaskBody prepares a request/response body for logging: JSON values under
// sensitive keys are replaced by [REDACTED] and the result is cut to maxBytes
// (0 = no limit). Non-JSON bodies are only truncated, so do not log form or
// XML bodies that may hold secrets. Key order of JSON objects is not preserved.
func MaskBody(body []byte, maxBytes int, extraKeys ...string) string {
	set := sensitiveSet(extraKeys)
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	var v any
	out := string(body)
	if err := dec.Decode(&v); err == nil {
		maskValue(v, set)
		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		enc.SetEscapeHTML(false)
		if enc.Encode(v) == nil {
			out = strings.TrimRight(buf.String(), "\n")
		}
	}
	if maxBytes > 0 && len(out) > maxBytes {
		n := maxBytes
		for n > 0 && !utf8.RuneStart(out[n]) {
			n--
		}
		out = fmt.Sprintf("%s…(%d more bytes)", out[:n], len(out)-n)
	}
	return out
}

func maskValue(v any, set map[string]struct{}) {
	switch t := v.(type) {
	case map[string]any:
		for k, val := range t {
			if _, hit := set[normKey(k)]; hit {
				if s, ok := val.(string); ok {
					t[k] = maskString(s)
				} else {
					t[k] = redacted
				}
				continue
			}
			maskValue(val, set)
		}
	case []any:
		for _, val := range t {
			maskValue(val, set)
		}
	}
}
