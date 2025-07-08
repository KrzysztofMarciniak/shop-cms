// prometheus.go
package prometheus

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var RequestCounter = prometheus.NewCounterVec(
    prometheus.CounterOpts{
        Name: "http_requests_total",
        Help: "Total number of HTTP requests",
    },
    []string{"path", "method", "status"},
)


// InitPrometheus initializes Prometheus metrics and starts the /metrics endpoint on internal port 9091 only for prometheus server
func InitPrometheus() {
	prometheus.MustRegister(RequestCounter)
	prometheusMux := http.NewServeMux()
	prometheusMux.Handle("/metrics", promhttp.Handler())

	go func() {
		http.ListenAndServe("0.0.0.0:9091", prometheusMux)
	}()
}

func TrackRequest(path string) {
	RequestCounter.WithLabelValues(path).Inc()
}
