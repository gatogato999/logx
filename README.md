# logx

A small opinionated layer over Go's `log/slog`. Standard library only (Go 1.21+).

```go
log, err := logx.Init(logx.WithService("myapp"), logx.WithConsole(true))
defer log.Close()
log.Info("started")
```

```
go get github.com/gatogato999/logx
```

## Defaults

| Setting                | Default                                                                                                     | Change with                                  |
| ---------------------- | ----------------------------------------------------------------------------------------------------------- | -------------------------------------------- |
| File output            | on, JSON, `<exe dir>/log/yyyy-mm-dd.log`                                                                    | `WithFile`, `WithDir`, `WithFileFormat`      |
| Console (stderr, text) | **off**                                                                                                     | `WithConsole(true)`                          |
| Level                  | Info                                                                                                        | `WithLevel`                                  |
| Permissions            | dir `0750`, files `0640`                                                                                    |                                              |
| Fields on every line   | `service` (if set), `version` (or VCS revision), `host`                                                     | `WithService`, `WithVersion`, `WithHostname` |
| Redaction              | password, secret, token, apikey, authorization, cookie, pin, ... (case/`_`/`-` insensitive) + URL passwords | `WithRedactKeys`                             |
| File cannot be opened  | logger keeps working on stderr, `New` returns the error                                                     |                                              |

## Changing defaults without a rebuild

logx has no config file of its own. Give it a lookup function and it asks for each setting once, when the logger is built. An empty value keeps the default.

```go
// config.ini sits next to the executable; logx_ keeps its keys apart from the app's own.
get := func(key string) string { return codeutils.GetConfigValue("config.ini", "logx_"+key) }

// WithLookup goes last, so the config file wins over values set in code.
log, err := logx.Init(logx.WithService("myapp"), logx.WithLookup(get))
```

```ini
# config.ini
logx_level=debug
logx_console=true
logx_dir=/var/log/myapp
```

| Key           | Values                                  |
| ------------- | --------------------------------------- |
| `level`       | debug, info, warn, error                |
| `console`     | true/false, yes/no, on/off, 1/0         |
| `file`        | same as `console`                       |
| `add_source`  | same as `console`                       |
| `hostname`    | same as `console`                       |
| `dir`         | log directory (use an absolute path)    |
| `format`      | json or text (the file encoding)        |
| `redact_keys` | comma separated extra keys, `iban, nid` |

A bad value is skipped and `Init` returns an error, but the logger still works with the default for that setting. The function can read anything: a `config.ini` helper, `os.Getenv`, a map in a test.

### Change the level of a running app

```go
admin := http.NewServeMux()
admin.Handle("/loglevel", httplog.LevelHandler(log))
go http.ListenAndServe("127.0.0.1:9000", admin) // internal only, never the public mux
```

```bash
curl http://127.0.0.1:9000/loglevel                  # INFO
curl -X PUT -d debug http://127.0.0.1:9000/loglevel  # DEBUG
curl -X PUT -d info  http://127.0.0.1:9000/loglevel  # back to INFO
```

The change lives in memory only; a restart goes back to the configured level.

## Extras

- `logx.WithAttrs(err, "refrence", ref)`: attach fields to an error; they appear in the `error` group when logged. Joined errors and `StackTrace()` errors are expanded.
- `logx.Mask( any, extraKeys ...string)`: Mask returns a value for logging a struct, map, slice, or JSON text (\[]byte, string, json.RawMessage) as structured fields with sensitive values masked. Log it as a field, not as the message:
- `httplog.Middleware(log.Logger)`: one line per request: `method, path, status, duration_ms, req_id`. 5xx = Error, 4xx = Warn. No IP, no sizes, no query string.
- `logx.MaskBody(body, maxBytes)`: mask sensitive JSON keys and truncate before logging a request/response body.

[See examples](examples/basic/main.go).
