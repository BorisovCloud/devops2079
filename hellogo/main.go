package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Три метрики: сколько запросов (counter), как долго (histogram), сколько сейчас в работе (gauge).
var (
	httpRequestsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "http_requests_total",
		Help: "Number of HTTP requests, by method, path and status code.",
	}, []string{"method", "path", "status"})
	httpRequestDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "http_request_duration_seconds",
		Help:    "HTTP request duration in seconds, by path.",
		Buckets: prometheus.DefBuckets,
	}, []string{"path"})
	httpRequestsInFlight = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "http_requests_in_flight",
		Help: "HTTP requests currently being served.",
	})
)

// Логи — JSON в stdout: одна строка на запрос, поля вместо текста.
var logger = slog.New(slog.NewJSONHandler(os.Stdout, nil))

// statusRecorder запоминает код ответа, чтобы положить его в метку status и в лог.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func instrument(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		httpRequestsInFlight.Inc()
		defer httpRequestsInFlight.Dec()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next(rec, r)
		// Значения метки path должны быть из ограниченного набора: произвольный URL в метке — взрыв кардинальности.
		path := r.URL.Path
		if path != "/" {
			path = "other"
		}
		duration := time.Since(start)
		httpRequestsTotal.WithLabelValues(r.Method, path, strconv.Itoa(rec.status)).Inc()
		httpRequestDuration.WithLabelValues(path).Observe(duration.Seconds())
		logger.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"duration_ms", duration.Milliseconds(),
			"remote_addr", r.RemoteAddr,
			"user_agent", r.UserAgent(),
		)
	}
}

func handler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	greeting := os.Getenv("GREETING")
	if greeting == "" {
		greeting = "world"
	}
	fmt.Fprintf(w, "shalom, %s!!!\n%s\n", greeting, time.Now().Format("2006-01-02 15:04:05"))
}

func main() {
	greeting := os.Getenv("GREETING")
	if greeting == "" {
		greeting = "world"
	}
	logger.Info("starting hellogo", "addr", ":8080", "greeting", greeting)
	logger.Info("metrics enabled", "path", "/metrics")
	http.HandleFunc("/", instrument(handler))
	http.Handle("/metrics", promhttp.Handler())
	http.ListenAndServe(":8080", nil)
}
