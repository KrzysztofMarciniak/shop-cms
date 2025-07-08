package middleware

import (
	"backend/src/internal/prometheus"
	log "github.com/sirupsen/logrus"
	"net/http"
	"time"
	"strconv"
)

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func WithMetricsAndLogging() Middleware {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            start := time.Now()
            sw := &statusWriter{ResponseWriter: w, status: 200}
            next.ServeHTTP(sw, r)
            duration := time.Since(start).Milliseconds()
			path := "/api" + r.URL.Path
			prometheus.RequestCounter.
				WithLabelValues(path, r.Method, strconv.Itoa(sw.status)).
				Inc()
            log.WithFields(log.Fields{
                "path":     path,
                "method":   r.Method,
                "status":   sw.status,
                "duration": duration,
            }).Info("served request")
        })
    }
}
