package logx

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"sort"
)

// Mask returns a value for logging a struct, map, slice, or JSON text
// ([]byte, string, json.RawMessage) as structured fields with sensitive
// values masked. Log it as a field, not as the message:
//
//	slog.Info("incoming request", "body", logx.Mask(req))
//
// Struct fields follow their `json` tags, so `json:"-"` fields are not logged.
func Mask(v any, extraKeys ...string) slog.LogValuer {
	return masked{v: v, set: sensitiveSet(extraKeys)}
}

// MaskLimit is Mask with every string value cut to maxValueBytes (useful for
// bodies that carry large base64 blobs). 0 means no limit.
func MaskLimit(v any, maxValueBytes int, extraKeys ...string) slog.LogValuer {
	return masked{v: v, set: sensitiveSet(extraKeys), max: maxValueBytes}
}

type masked struct {
	v   any
	set map[string]struct{}
	max int
}

func (m masked) LogValue() slog.Value {
	tree, text, err := decodeAny(m.v)
	if err != nil {
		return slog.StringValue("[unloggable: " + err.Error() + "]")
	}
	if tree == nil && text != "" { // not JSON: log as plain (truncated) text
		return slog.StringValue(cut(text, m.max))
	}
	maskValue(tree, m.set)
	return toValue(tree, m.max)
}

// decodeAny turns v into a generic JSON tree. Text that is not JSON is
// returned as text instead.
func decodeAny(v any) (tree any, text string, err error) {
	var raw []byte
	switch t := v.(type) {
	case nil:
		return nil, "null", nil
	case []byte:
		raw = t
	case json.RawMessage:
		raw = t
	case string:
		raw = []byte(t)
	default:
		if raw, err = json.Marshal(v); err != nil {
			return nil, "", err
		}
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&tree); err != nil {
		return nil, string(raw), nil
	}
	return tree, "", nil
}

// toValue converts a masked JSON tree into slog values: objects become
// groups (keys sorted for stable output), everything else stays as is.
func toValue(n any, max int) slog.Value {
	switch t := n.(type) {
	case map[string]any:
		if len(t) == 0 {
			return slog.AnyValue(t)
		}
		keys := make([]string, 0, len(t))
		for k := range t {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		attrs := make([]slog.Attr, 0, len(keys))
		for _, k := range keys {
			attrs = append(attrs, slog.Attr{Key: k, Value: toValue(t[k], max)})
		}
		return slog.GroupValue(attrs...)
	case string:
		return slog.StringValue(cut(t, max))
	default: // numbers (json.Number keeps exact digits), bools, null, arrays
		return slog.AnyValue(t)
	}
}

func cut(s string, max int) string {
	if max <= 0 || len(s) <= max {
		return s
	}
	n := max
	for n > 0 && !isRuneStart(s[n]) {
		n--
	}
	return fmt.Sprintf("%s…(%d more bytes)", s[:n], len(s)-n)
}

func isRuneStart(b byte) bool { return b&0xC0 != 0x80 }
