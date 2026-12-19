package main

import (
	"errors"
	"net/http"

	"github.com/gatogato999/logx"
	"github.com/gatogato999/logx/httplog"
)

func main() {
	// All defaults: JSON to <exe dir>/log/yyyy-mm-dd.log, console off.
	log, err := logx.Init(logx.WithService("demo"))
	if err != nil {
		println("logging degraded:", err.Error()) // logger still works (stderr)
	}
	defer log.Close()

	log.Info("starting", "password", "hunter2") // -> hunt[REDACTED]
	log.Warn("retries exhausted", "retries", "123")
	log.Error("db failed", "error", logx.WithAttrs(errors.New("timeout"), "name", "dev_db"))

	mux := http.NewServeMux()
	mux.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("hi"))
	})
	_ = http.ListenAndServe(":8080",
		httplog.Middleware(log.Logger)(mux),
	)
}
