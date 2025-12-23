package main

import (
	"log"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

/*
   Metrics
*/
var (
	httpRequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "path"},
	)

	httpRequestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request latency",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"path"},
	)
)

var totalHits = prometheus.NewCounter(
    prometheus.CounterOpts{
        Name: "total_hits",
        Help: "Total number of HTTP hits",
    },
)


func main() {
	// Register metrics
	prometheus.MustRegister(httpRequestsTotal)
	prometheus.MustRegister(httpRequestDuration)
        prometheus.MustRegister(totalHits)
	// Handlers
	http.HandleFunc("/health", instrumentHandler(healthHandler, "/health"))
	http.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
          totalHits.Inc()
          w.WriteHeader(http.StatusOK)
          w.Write([]byte("hello from go app\n"))
        })

	// Prometheus metrics endpoint
	http.Handle("/metrics", promhttp.Handler())

	log.Println("🚀 Server started on :8081")
	log.Fatal(http.ListenAndServe(":8081", nil))
}

/*
   Middleware to collect metrics
*/
func instrumentHandler(next http.HandlerFunc, path string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		next(w, r)

		duration := time.Since(start).Seconds()
		httpRequestsTotal.WithLabelValues(r.Method, path).Inc()
		httpRequestDuration.WithLabelValues(path).Observe(duration)
	}
}

/*
   Handlers
*/
func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	time.Sleep(100 * time.Millisecond) // simulate work
	w.Write([]byte("Hello, Prometheus 👋"))
}
