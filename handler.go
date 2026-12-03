package metrics

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// HTTPHandlerOpts configures HTTP instrumentation metrics.
type HTTPHandlerOpts struct {
	DurationBuckets     []float64
	RequestSizeBuckets  []float64
	ResponseSizeBuckets []float64
}

// HTTPMetric describes a metric used to instrument an HTTP handler.
//
// HTTPMetric values must be created using the HTTP metric methods on
// [Namespace], such as [Namespace.NewDefaultHttpMetrics] or
// [Namespace.NewHttpMetricsWithOpts].
type HTTPMetric struct {
	collector prometheus.Collector
	wrap      func(http.Handler) http.Handler
}

var _ prometheus.Collector = (*HTTPMetric)(nil)

// Describe implements [prometheus.Collector].
func (m *HTTPMetric) Describe(ch chan<- *prometheus.Desc) {
	m.collector.Describe(ch)
}

// Collect implements [prometheus.Collector].
func (m *HTTPMetric) Collect(ch chan<- prometheus.Metric) {
	m.collector.Collect(ch)
}

var (
	// defaultDurationBuckets spreads 17 logarithmic buckets from 5ms to 30min.
	// The previous default stopped at 60s; multi-GB layer pulls/pushes in
	// production regularly take minutes, so without the extra upper buckets
	// the slow tail all collapses into +Inf and histogram_quantile() cannot
	// report a P99 above 60s.
	defaultDurationBuckets = prometheus.ExponentialBucketsRange(0.005, 1800, 17)
	// defaultRequestSizeBuckets extends the previous 1KB..2GB exponential
	// buckets up to 16GB (25 buckets, factor 2) so multi-GB blob transfers
	// are no longer capped at the 2GB bucket and fall into +Inf.
	defaultRequestSizeBuckets  = prometheus.ExponentialBuckets(1024, 2, 25) // 1K to 16G
	defaultResponseSizeBuckets = defaultRequestSizeBuckets
)

// Handler is a convenience wrapper around [promhttp.Handler] that returns an
// HTTP handler serving metrics from the default Prometheus gatherer.
func Handler() http.Handler {
	return promhttp.Handler()
}

// InstrumentHandler returns an HTTP handler function that instruments handler
// with the provided HTTP metrics.
func InstrumentHandler(metrics []*HTTPMetric, handler http.Handler) http.HandlerFunc {
	return instrumentHandler(metrics, handler)
}

// InstrumentHandlerFunc returns an HTTP handler function that instruments
// handlerFunc with the provided HTTP metrics.
func InstrumentHandlerFunc(metrics []*HTTPMetric, handlerFunc http.HandlerFunc) http.HandlerFunc {
	return instrumentHandler(metrics, handlerFunc)
}

func instrumentHandler(metrics []*HTTPMetric, handler http.Handler) http.HandlerFunc {
	for _, metric := range metrics {
		handler = metric.wrap(handler)
	}
	return handler.ServeHTTP
}
