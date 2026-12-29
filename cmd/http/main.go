package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
	oteltrace "go.opentelemetry.io/otel/trace"

	"vectorako-svc-faqs/internal/application"
	"vectorako-svc-faqs/internal/domain/contracts"
	"vectorako-svc-faqs/internal/domain/models"
	"vectorako-svc-faqs/internal/infrastructure/persistence"
	"vectorako-svc-faqs/internal/infrastructure/telemetry"
)

const serviceName = "vectorako-svc-faqs"

func main() {
	serverAddress := os.Getenv("SERVER_ADDRESS")
	if serverAddress == "" {
		log.Fatal("SERVER_ADDRESS is required")
	}

	if os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT") == "" {
		log.Fatal("OTEL_EXPORTER_OTLP_ENDPOINT is required")
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	repo, shutdownRepo := initializeRepository(ctx)
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := shutdownRepo(shutdownCtx); err != nil {
			log.Printf("shutdown mongo persistence: %v", err)
		}
	}()

	logger, shutdownLogs := initializeLogger(ctx)
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := shutdownLogs(shutdownCtx); err != nil {
			log.Printf("shutdown logs provider: %v", err)
		}
	}()

	metrics, shutdownMetrics := initializeMetrics(ctx)
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := shutdownMetrics(shutdownCtx); err != nil {
			logger.ErrorContext(shutdownCtx, "shutdown metrics failed", "error", err)
		}
	}()

	tracer, shutdownTracer := initializeTracer(ctx)
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := shutdownTracer(shutdownCtx); err != nil {
			logger.ErrorContext(shutdownCtx, "shutdown tracer failed", "error", err)
		}
	}()

	createSvc := application.NewCreateService(repo, logger)
	updateSvc := application.NewUpdateService(repo, logger)
	deleteSvc := application.NewDeleteService(repo, logger)
	getSvc := application.NewGetService(repo, logger)
	listSvc := application.NewListService(repo, logger)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/faqs/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("POST /api/v1/faqs", handleCreate(createSvc))
	mux.HandleFunc("GET /api/v1/faqs", handleList(listSvc))
	mux.HandleFunc("GET /api/v1/faqs/{id}", handleGet(getSvc))
	mux.HandleFunc("PUT /api/v1/faqs/{id}", handleUpdate(updateSvc, getSvc))
	mux.HandleFunc("DELETE /api/v1/faqs/{id}", handleDelete(deleteSvc))

	handler := traceHTTP(recordHTTPMetrics(mux, metrics), tracer)

	srv := &http.Server{
		Addr:              serverAddress,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Printf("http server listening on %s", serverAddress)
		logger.InfoContext(ctx, "starting http server", "addr", serverAddress, "service", serviceName)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case <-ctx.Done():
		log.Printf("shutting down http server...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Printf("shutdown http server: %v", err)
		}
	case err := <-errCh:
		if err != nil {
			log.Fatalf("http server error: %v", err)
		}
	}
}

func initializeTracer(ctx context.Context) (*telemetry.Tracer, func(context.Context) error) {
	tracer, err := telemetry.InitTracer(ctx, serviceName)
	if err != nil {
		log.Fatalf("init telemetry tracer: %v", err)
	}

	return tracer, tracer.Shutdown
}

func traceHTTP(next http.Handler, tracer contracts.Tracer) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := otel.GetTextMapPropagator().Extract(r.Context(), propagation.HeaderCarrier(r.Header))
		route := r.Pattern
		if route == "" {
			route = r.Method + " " + r.URL.Path
		}
		ctx, span := tracer.Start(ctx, route)
		defer span.End()

		rw := &statusResponseWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rw, r.WithContext(ctx))

		if rw.status >= http.StatusInternalServerError {
			if otelSpan := oteltrace.SpanFromContext(ctx); otelSpan.SpanContext().IsValid() {
				otelSpan.SetStatus(codes.Error, http.StatusText(rw.status))
			}
		}
	})
}

func initializeMetrics(ctx context.Context) (contracts.Metrics, func(context.Context) error) {
	metrics, err := telemetry.InitMetrics(ctx, serviceName)
	if err != nil {
		log.Fatalf("init telemetry metrics: %v", err)
	}

	return metrics, metrics.Shutdown
}

type statusResponseWriter struct {
	http.ResponseWriter
	status int
}

func (rw *statusResponseWriter) WriteHeader(code int) {
	rw.status = code
	rw.ResponseWriter.WriteHeader(code)
}

func recordHTTPMetrics(next http.Handler, metrics contracts.Metrics) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := &statusResponseWriter{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(rw, r)

		route := r.Pattern
		if route == "" {
			route = "unmatched"
		}

		statusLabel := "ok"
		if rw.status >= http.StatusInternalServerError {
			statusLabel = "error"
		} else if rw.status >= http.StatusBadRequest {
			statusLabel = "client_error"
		}

		durationMs := float64(time.Since(start)) / float64(time.Millisecond)
		metrics.RecordRequest(r.Context(), "http", r.Method+" "+route, statusLabel, durationMs)
	})
}

func initializeLogger(ctx context.Context) (contracts.Logger, func(context.Context) error) {
	telemetryLogger, shutdownLogs, err := telemetry.InitLogger(ctx, serviceName)
	if err != nil {
		log.Fatalf("init telemetry logs: %v", err)
	}

	return telemetryLogger, shutdownLogs
}

func initializeRepository(ctx context.Context) (contracts.Persistence, func(context.Context) error) {
	databaseDSN := os.Getenv("DATABASE_DSN")
	if databaseDSN == "" {
		log.Fatal("DATABASE_DSN is required")
	}

	databaseName := os.Getenv("DATABASE_NAME")
	if databaseName == "" {
		log.Fatal("DATABASE_NAME is required")
	}

	databaseCollection := os.Getenv("DATABASE_COLLECTION")
	if databaseCollection == "" {
		log.Fatal("DATABASE_COLLECTION is required")
	}

	repo, err := persistence.NewMongoRepository(ctx, persistence.Config{
		URI:        databaseDSN,
		Database:   databaseName,
		Collection: databaseCollection,
		Timeout:    5 * time.Second,
	})
	if err != nil {
		log.Fatalf("init mongo persistence: %v", err)
	}

	return repo, repo.Close
}

type faqPayload struct {
	Id          string    `json:"id,omitempty"`
	Slug        string    `json:"slug"`
	Description string    `json:"description"`
	Tags        string    `json:"tags"`
	CreatedAt   time.Time `json:"created_at,omitempty"`
	UpdatedAt   time.Time `json:"updated_at,omitempty"`
}

func fromModel(m models.Faq) faqPayload {
	return faqPayload{
		Id:          m.Id,
		Slug:        m.Slug,
		Description: m.Description,
		Tags:        m.Tags,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, err error) {
	if errors.Is(err, persistence.ErrNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
}

func recordSpanErrorIfInternal(span oteltrace.Span, err error) {
	if !errors.Is(err, persistence.ErrNotFound) {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
	}
}

func handleCreate(svc application.CreateService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, span := otel.Tracer(serviceName).Start(r.Context(), "faq.create")
		defer span.End()

		var req faqPayload
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json body"})
			return
		}
		if req.Id != "" {
			span.SetAttributes(attribute.String("faq.id", req.Id))
		}

		if err := svc.Do(req.Id, req.Slug, req.Description, req.Tags); err != nil {
			recordSpanErrorIfInternal(span, err)
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, map[string]string{"id": req.Id})
	}
}

func handleGet(svc application.GetService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, span := otel.Tracer(serviceName).Start(r.Context(), "faq.get")
		defer span.End()

		id := r.PathValue("id")
		if id == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id is required"})
			return
		}
		span.SetAttributes(attribute.String("faq.id", id))

		faq, err := svc.Do(id)
		if err != nil {
			recordSpanErrorIfInternal(span, err)
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, fromModel(faq))
	}
}

func handleList(svc application.ListService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, span := otel.Tracer(serviceName).Start(r.Context(), "faq.list")
		defer span.End()

		items, err := svc.Do()
		if err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		out := make([]faqPayload, 0, len(items))
		for _, item := range items {
			out = append(out, fromModel(item))
		}
		writeJSON(w, http.StatusOK, out)
	}
}

func handleUpdate(updateSvc application.UpdateService, getSvc application.GetService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, span := otel.Tracer(serviceName).Start(r.Context(), "faq.update")
		defer span.End()

		id := r.PathValue("id")
		if id == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id is required"})
			return
		}
		span.SetAttributes(attribute.String("faq.id", id))

		var req faqPayload
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json body"})
			return
		}
		if err := updateSvc.Do(id, req.Slug, req.Description, req.Tags); err != nil {
			recordSpanErrorIfInternal(span, err)
			writeErr(w, err)
			return
		}
		faq, err := getSvc.Do(id)
		if err != nil {
			recordSpanErrorIfInternal(span, err)
			writeJSON(w, http.StatusOK, map[string]string{"id": id})
			return
		}
		writeJSON(w, http.StatusOK, fromModel(faq))
	}
}

func handleDelete(svc application.DeleteService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, span := otel.Tracer(serviceName).Start(r.Context(), "faq.delete")
		defer span.End()

		id := r.PathValue("id")
		if id == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id is required"})
			return
		}
		span.SetAttributes(attribute.String("faq.id", id))

		if err := svc.Do(id); err != nil {
			recordSpanErrorIfInternal(span, err)
			writeErr(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
