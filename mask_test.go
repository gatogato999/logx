package logx

import (
	"bytes"
	"fmt"
	"log"
	"log/slog"
	"strings"
	"testing"
)

func TestMask(t *testing.T) {
	type payment struct {
		Mdn      string
		Password string
		IBAN     string
		Amount   float64
		Secret   string `json:"-"`
		Items    []string
		Nested   struct{ Token string }
	}
	p := payment{
		Mdn: "2234234", Password: "hunter2hunter2", IBAN: "SD1234567890", Amount: 12.5,
		Secret: "never-logged", Items: []string{"a", "b"},
	}
	p.Nested.Token = "tok-123456"

	inputs := map[string]any{
		"struct": p,
		"map": map[string]any{
			"Mdn":      "2234234",
			"Password": "hunter2hunter2",
			"IBAN":     "SD1234567890",
		},
		"bytes":  []byte(`{"Mdn":"2234234","Password":"hunter2hunter2","IBAN":"SD1234567890"}`),
		"string": `{"Mdn":"2234234","Password":"hunter2hunter2","IBAN":"SD1234567890"}`,
	}

	for name, in := range inputs {
		t.Run(name, func(t *testing.T) {
			var jsonBuf, textBuf bytes.Buffer
			l, _ := New(WithFile(false), WithHostname(false),
				WithWriter(&jsonBuf, FormatJSON), WithWriter(&textBuf, FormatText))
			l.Info("incoming request", "body", Mask(in, "iban"))
			j, tx := jsonBuf.String(), textBuf.String()

			// the body is a nested object / separate fields, not an escaped string
			if !strings.Contains(j, `"body":{`) || strings.Contains(j, `\"`) {
				t.Errorf("body should be a nested object: %s", j)
			}
			if !strings.Contains(tx, "body.Mdn=2234234") {
				t.Errorf("console output should be readable: %s", tx)
			}
			// non-sensitive values stay visible
			if !strings.Contains(j, `"Mdn":"2234234"`) {
				t.Errorf("Mdn should not be masked: %s", j)
			}
			// a key passed to Mask keeps its first 4 characters
			if !strings.Contains(j, `"IBAN":"SD12[REDACTED]"`) {
				t.Errorf("IBAN should show first 4 chars only: %s", j)
			}
			// built-in sensitive keys are redacted by the logger as well
			if strings.Contains(j+tx, "hunter2") {
				t.Errorf("password leaked: %s", j)
			}
		})
	}

	// struct-only details: json tags, nesting, numbers, slices
	var buf bytes.Buffer
	l, _ := New(WithFile(false), WithWriter(&buf, FormatJSON))
	l.Info("x", "body", Mask(p))
	out := buf.String()
	for _, want := range []string{`"Amount":12.5`, `"Items":["a","b"]`, `"Nested":{"Token":"tok-[REDACTED]"}`} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %s in %s", want, out)
		}
	}
	if strings.Contains(out, "never-logged") || strings.Contains(out, "tok-123456") {
		t.Errorf("hidden or secret field leaked: %s", out)
	}
}

func TestMaskIsSafeWithFmtAndStdLog(t *testing.T) {
	in := struct {
		Mdn      string
		Password string
	}{"2234234", "hunter2hunter2"}

	// fmt verbs must print the masked JSON, never the raw struct or the key list
	for _, got := range []string{
		fmt.Sprint(Mask(in)), fmt.Sprintf("%v", Mask(in)), fmt.Sprintf("%+v", Mask(in)),
		fmt.Sprintf("%#v", Mask(in)), fmt.Sprintf("%s", Mask(in)),
	} {
		// t.Logf("\n\n\n output is %s \n\n\n", got)
		if strings.Contains(got, "hunter2") || strings.Contains(got, "accesstoken") {
			t.Errorf("fmt leaked: %s", got)
		}
		if !strings.Contains(got, `"Mdn":"2234234"`) {
			t.Errorf("fmt output should be the masked JSON: %s", got)
		}
	}

	// the standard log package, routed through slog (as Init does)
	prev := slog.Default()
	defer slog.SetDefault(prev)
	var buf bytes.Buffer
	l, _ := New(WithFile(false), WithHostname(false), WithWriter(&buf, FormatText))
	slog.SetDefault(l.Logger)
	log.Println(Mask(in))
	if out := buf.String(); strings.Contains(out, "hunter2") || !strings.Contains(out, "Mdn") {
		t.Errorf("log.Println leaked or lost data: %s", out)
	}
}
