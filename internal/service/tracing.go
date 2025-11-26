package service

import (
	"context"
	"fmt"
	"net/http"

	"github.com/PROD-B2B-GGJ-Platform/distributed-tracing-service/internal/config"
	"github.com/opentracing/opentracing-go"
)

type Trace struct {
	TraceID   string                 `json:"traceId"`
	Spans     []Span                 `json:"spans"`
	Duration  int64                  `json:"duration"`
	StartTime int64                  `json:"startTime"`
	Services  []string               `json:"services"`
}

type Span struct {
	SpanID       string            `json:"spanId"`
	TraceID      string            `json:"traceId"`
	OperationName string            `json:"operationName"`
	StartTime    int64             `json:"startTime"`
	Duration     int64             `json:"duration"`
	Tags         map[string]string `json:"tags"`
	Logs         []string          `json:"logs"`
}

type TracingService struct {
	config *config.Config
	tracer opentracing.Tracer
}

func NewTracingService(cfg *config.Config) *TracingService {
	return &TracingService{
		config: cfg,
	}
}

func (s *TracingService) GetTrace(ctx context.Context, traceID string) (*Trace, error) {
	// TODO: Fetch from Jaeger
	return &Trace{TraceID: traceID, Spans: []Span{}}, nil
}

func (s *TracingService) SearchTraces(ctx context.Context, service string, operation string, tags map[string]string, limit int) ([]Trace, error) {
	// TODO: Search Jaeger
	return []Trace{}, nil
}

func (s *TracingService) GetServices(ctx context.Context) ([]string, error) {
	// TODO: Get services from Jaeger
	return []string{"api-gateway", "auth-service", "user-service"}, nil
}

func (s *TracingService) GetDependencies(ctx context.Context) (map[string][]string, error) {
	// TODO: Build dependency graph from traces
	return map[string][]string{
		"api-gateway": {"auth-service", "user-service"},
	}, nil
}

func (s *TracingService) InstrumentHTTP(handler http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		span := s.tracer.StartSpan(r.URL.Path)
		defer span.Finish()

		ctx := opentracing.ContextWithSpan(r.Context(), span)
		handler.ServeHTTP(w, r.WithContext(ctx))
	})
}

