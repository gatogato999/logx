package logx

import (
	"fmt"
	"strconv"
	"strings"
)

// WithLookup reads settings from any key/value source, such as a config.ini
// reader. get is called once per key when the logger is built; an empty
// result means "not set" and keeps the default.
//
// Keys: level, console, file, dir, format (file encoding), add_source,
// hostname and redact_keys (comma separated). Booleans accept true/false,
// 1/0, yes/no and on/off.
//
// A bad value is not applied and is reported by New; the logger still works.
// Options run in order, so put WithLookup last to let the config source win
// over values set in code.
func WithLookup(get func(key string) string) Option {
	return func(c *config) {
		if get == nil {
			return
		}
		value := func(key string) (string, bool) {
			v := strings.TrimSpace(get(key))
			return v, v != ""
		}
		bad := func(key, v string, err error) {
			c.fail(fmt.Errorf("logx: setting %q = %q: %w", key, v, err))
		}

		if v, ok := value("level"); ok {
			if l, err := ParseLevel(v); err != nil {
				bad("level", v, err)
			} else {
				c.level = l
			}
		}
		if v, ok := value("format"); ok {
			if f, err := ParseFormat(v); err != nil {
				bad("format", v, err)
			} else {
				c.fileFormat = f
			}
		}
		if v, ok := value("dir"); ok {
			c.dir = v
		}
		for _, b := range []struct {
			key string
			dst *bool
		}{
			{"console", &c.console},
			{"file", &c.file},
			{"add_source", &c.addSource},
			{"hostname", &c.hostname},
		} {
			if v, ok := value(b.key); ok {
				if x, err := parseBool(v); err != nil {
					bad(b.key, v, err)
				} else {
					*b.dst = x
				}
			}
		}
		if v, ok := value("redact_keys"); ok {
			for _, k := range strings.Split(v, ",") {
				if k = strings.TrimSpace(k); k != "" {
					c.redactKeys = append(c.redactKeys, k)
				}
			}
		}
	}
}

// parseBool is strconv.ParseBool plus yes/no and on/off.
func parseBool(s string) (bool, error) {
	switch strings.ToLower(s) {
	case "yes", "y", "on":
		return true, nil
	case "no", "n", "off":
		return false, nil
	}
	return strconv.ParseBool(s)
}
