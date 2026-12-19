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

## Extras

- `logx.WithAttrs(err, "payment_ref", ref)`: attach fields to an error; they appear in the `error` group when logged. Joined errors and `StackTrace()` errors are expanded.
- `logx.MaskBody(body, maxBytes)`: mask sensitive JSON keys and truncate before logging a request/response body.
- `logx.Mask( any, extraKeys ...string)`: Mask returns a value for logging a struct, map, slice, or JSON text (\[]byte, string, json.RawMessage) as structured fields with sensitive values masked. Log it as a field, not as the message:
- `httplog.Middleware(log.Logger)`: one line per request: `method, path, status, duration_ms, req_id`. 5xx = Error, 4xx = Warn. No IP, no sizes, no query string.

See `examples/basic`.
