package notify

import (
	"fmt"
	"net/http"
	"net/url"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
)

// HTTPPanics reports a handler panic while preserving net/http's recovery and logging.
func HTTPPanics(next http.Handler) http.Handler {
	if telegram.Load() == nil {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if failure := recover(); failure != nil {
				if failure != http.ErrAbortHandler {
					operation := "HTTP handler panic"
					if r.Pattern != "" {
						operation += " on " + r.Pattern
					}
					telegram.Load().queueError(operation, httpPanicSummary(operation, r, failure))
				}
				panic(failure)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func httpPanicSummary(operation string, r *http.Request, failure any) string {
	detail := fmt.Sprintf("Panic type %T", failure)
	if cause, ok := failure.(runtime.Error); ok {
		causeType := reflect.TypeOf(cause)
		if causeType.Kind() == reflect.Pointer {
			causeType = causeType.Elem()
		}
		// Include built-in runtime messages only. Other panic values may contain sensitive data.
		if causeType.PkgPath() == "runtime" {
			detail = cause.Error()
		}
	}
	summary := fmt.Sprintf("%s\nRequest %s %s\n%s", operation, r.Method, panicRequestTarget(r.URL), detail)

	var pcs [32]uintptr
	n := runtime.Callers(2, pcs[:])
	frames := runtime.CallersFrames(pcs[:n])
	for {
		frame, more := frames.Next()
		if function, ok := strings.CutPrefix(frame.Function, "startromagnaapi/"); ok &&
			!strings.HasSuffix(filepath.ToSlash(frame.File), "/internal/notify/http.go") {
			return fmt.Sprintf("%s\nAt %s (%s:%d)", summary, function, filepath.Base(frame.File), frame.Line)
		}
		if !more {
			return summary
		}
	}
}

func panicRequestTarget(target *url.URL) string {
	path := target.EscapedPath()
	query, err := url.ParseQuery(target.RawQuery)
	if err != nil {
		path += "?[Invalid query]"
	} else if len(query) > 0 {
		rawQuery := target.RawQuery
		redacted := false
		for key := range query {
			if isSensitiveQueryKey(key) {
				query.Set(key, "REDACTED")
				redacted = true
			}
		}
		if redacted {
			rawQuery = query.Encode()
		}
		path += "?" + rawQuery
	}
	const maxLength = 512
	if len(path) > maxLength {
		return path[:maxLength] + "…"
	}
	return path
}

func isSensitiveQueryKey(key string) bool {
	key = strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, strings.ToLower(key))
	switch key {
	case "auth", "code", "key", "pass", "pwd", "sig", "sid", "state", "user", "username":
		return true
	}
	for _, part := range []string{"apikey", "authorization", "cookie", "credential", "passwd", "password", "secret", "session", "signature", "token"} {
		if strings.Contains(key, part) {
			return true
		}
	}
	return false
}
