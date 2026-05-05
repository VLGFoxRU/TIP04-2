package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	HttpRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "app_http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "path"},
	)

	HttpErrorsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "app_http_errors_total",
			Help: "Total number of HTTP error responses",
		},
		[]string{"method", "path", "status_code"},
	)

	HttpRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "app_http_request_duration_seconds",
			Help:    "HTTP request duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "path"},
	)

	 // Средняя длительность запросов (Gauge)
    AvgRequestDuration = promauto.NewGauge(
        prometheus.GaugeOpts{
            Name: "app_avg_request_duration_seconds",
            Help: "Average request duration in seconds (exponential moving average)",
        },
    )

	StudentRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "app_student_requests_total",
			Help: "Total number of requests per student ID",
		},
		[]string{"student_id"},
	)
)
