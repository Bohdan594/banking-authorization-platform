package main

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// створюємо новий лічильник зі значенням 0 використовуючи структуру для налаштування нового лічильника
var datasourceRequests = promauto.NewCounter(prometheus.CounterOpts{
	Name: "datasource_requests_total",
	Help: "Total number of ListUserGroups requests.",
})

var datasourceErrors = promauto.NewCounter(prometheus.CounterOpts{
	Name: "datasource_errors_total",
	Help: "Total number of failed ListUserGroups requests.",
})

var datasourceRequestDuration = promauto.NewHistogram(prometheus.HistogramOpts{
	Name: "datasource_request_duration_seconds",
	Help: "Duration of ListUserGroups requests in seconds.",
})

var datasourceCacheHits = promauto.NewCounter(prometheus.CounterOpts{
	Name: "datasource_cache_hits_total",
	Help: "Total number of user groups cache hits.",
})

var datasourceCacheMisses = promauto.NewCounter(prometheus.CounterOpts{
	Name: "datasource_cache_misses_total",
	Help: "Total number of user groups cache misses.",
})
