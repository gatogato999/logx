package httplog

import (
	"fmt"
	"io"
	"net/http"

	"github.com/gatogato999/logx"
)

// LevelHandler lets you read and change the log level of a running program.
//
//	GET  returns the current level, for example INFO
//	PUT  sets it from the body, for example: curl -X PUT -d debug host/loglevel
//
// The change lives in memory only: a restart goes back to the configured
// level. Mount it on an internal listener (127.0.0.1 or a private network),
// never on the public mux.
func LevelHandler(l *logx.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			fmt.Fprintln(w, l.Level())
		case http.MethodPut:
			body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 64))
			if err != nil {
				http.Error(w, "bad body", http.StatusBadRequest)
				return
			}
			lvl, err := logx.ParseLevel(string(body))
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			l.SetLevel(lvl)
			fmt.Fprintln(w, lvl)
		default:
			w.Header().Set("Allow", "GET, PUT")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})
}
