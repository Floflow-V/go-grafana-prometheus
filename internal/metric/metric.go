package metric

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	BookRequestValidationErrors = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "book_request_validation_errors_total",
			Help: "Total des erreurs de validation sur les requêtes book",
		},
		[]string{"field"},
	)

	BookCreateRejected = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "book_create_rejected_total",
			Help: "Total des créations de book",
		},
		[]string{"reason"},
	)
)
