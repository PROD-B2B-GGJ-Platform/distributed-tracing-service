package handler

import (
	"encoding/json"
	"net/http"

	"github.com/PROD-B2B-GGJ-Platform/distributed-tracing-service/internal/service"
	"github.com/gorilla/mux"
)

type TracingHandler struct {
	service *service.TracingService
}

func NewTracingHandler(svc *service.TracingService) *TracingHandler {
	return &TracingHandler{service: svc}
}

func (h *TracingHandler) GetTrace(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	traceID := vars["traceId"]

	trace, err := h.service.GetTrace(r.Context(), traceID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(trace)
}

func (h *TracingHandler) SearchTraces(w http.ResponseWriter, r *http.Request) {
	service := r.URL.Query().Get("service")
	operation := r.URL.Query().Get("operation")

	traces, err := h.service.SearchTraces(r.Context(), service, operation, nil, 100)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"traces": traces,
		"count":  len(traces),
	})
}

func (h *TracingHandler) GetServices(w http.ResponseWriter, r *http.Request) {
	services, err := h.service.GetServices(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"services": services,
	})
}

func (h *TracingHandler) GetDependencies(w http.ResponseWriter, r *http.Request) {
	deps, err := h.service.GetDependencies(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"dependencies": deps,
	})
}

