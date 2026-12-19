package logx

import (
	"errors"
	"fmt"
	"log/slog"
	"reflect"
)

type attrError struct {
	err   error
	attrs []slog.Attr
}

func (e *attrError) Error() string { return e.err.Error() }
func (e *attrError) Unwrap() error { return e.err }

// WithAttrs wraps err with structured attributes that show up inside the
// "error" group when the error is logged:
//
//	return logx.WithAttrs(err, "refrence_num", ref, "used_code" , code)
//
// It returns nil when err is nil and keeps errors.Is / errors.As working.
func WithAttrs(err error, args ...any) error {
	if err == nil {
		return nil
	}
	var rec slog.Record
	rec.Add(args...)
	attrs := make([]slog.Attr, 0, rec.NumAttrs())
	rec.Attrs(func(a slog.Attr) bool {
		attrs = append(attrs, a)
		return true
	})
	return &attrError{err: err, attrs: attrs}
}

// attrsOf collects attributes from every WithAttrs wrapper in the chain.
func attrsOf(err error) []slog.Attr {
	var out []slog.Attr
	for e := err; e != nil; e = errors.Unwrap(e) {
		if ae, ok := e.(*attrError); ok {
			out = append(out, ae.attrs...)
		}
	}
	return out
}

// errorAttrs expands an error into its message and WithAttrs attributes
// (plus stack trace and joined causes, when present).
func errorAttrs(err error) []slog.Attr {
	out := []slog.Attr{slog.String("message", err.Error())}
	out = append(out, attrsOf(err)...)
	if st, ok := stackOf(err); ok {
		out = append(out, slog.String("stack_trace", st))
	}

	if j, ok := err.(interface{ Unwrap() []error }); ok {
		for i, e := range j.Unwrap() {
			if e == nil {
				continue
			}
			out = append(out, slog.Attr{
				Key:   fmt.Sprintf("error_%d", i+1),
				Value: slog.GroupValue(errorAttrs(e)...),
			})
		}
	}
	return out
}

func stackOf(err error) (string, bool) {
	for e := err; e != nil; e = errors.Unwrap(e) {
		m := reflect.ValueOf(e).MethodByName("StackTrace")
		if m.IsValid() && m.Type().NumIn() == 0 && m.Type().NumOut() == 1 {
			return fmt.Sprintf("%+v", m.Call(nil)[0].Interface()), true
		}
	}
	return "", false
}
