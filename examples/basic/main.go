package main

import (
	"errors"
	"net/http"

	"github.com/gatogato999/logx"
	"github.com/gatogato999/logx/httplog"
)

func main() {
	// Settings normally come from your config reader, for example
	// codeutils.GetConfigValue("config.ini", "logx_"+key). A map stands in here.
	settings := map[string]string{"level": "debug", "console": "true"}
	get := func(key string) string { return settings[key] }

	// Defaults: JSON to <exe dir>/log/yyyy-mm-dd.log, console off, level info.
	// WithLookup goes last so the settings above win over values set in code.
	log, err := logx.Init(logx.WithService("demo"), logx.WithLookup(get))
	if err != nil {
		println("logging degraded:", err.Error()) // logger still works
	}
	defer log.Close()

	log.Debug("visible because the level is debug")
	log.Info("starting", "password", "hunter2") // -> hunt[REDACTED]
	log.Warn("retries exhausted", "retries", "123")
	log.Error("db failed", "error", logx.WithAttrs(errors.New("timeout"), "name", "dev_db"))

	// Change the level of the running app. Keep this listener internal.
	//   curl http://127.0.0.1:9000/loglevel
	//   curl -X PUT -d info http://127.0.0.1:9000/loglevel
	go func() {
		admin := http.NewServeMux()
		admin.Handle("/loglevel", httplog.LevelHandler(log))
		_ = http.ListenAndServe("127.0.0.1:9000", admin)
	}()

	mux := http.NewServeMux()
	mux.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("hi"))
	})
	_ = http.ListenAndServe(":8080",
		httplog.Middleware(log.Logger)(mux),
	)
}
