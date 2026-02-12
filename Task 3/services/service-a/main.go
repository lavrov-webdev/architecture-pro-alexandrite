package main

import (
	"context"
	"fmt"
	"math/rand"
	"net/http"
	"os"
	"strconv"
	"strings"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
)

const (
	PORT = ":8080"
)

func initTracer() (*sdktrace.TracerProvider, error) {
	endpoint := os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT")
	if endpoint == "" {
		endpoint = "simplest-collector:4318"
	}

	exporter, err := otlptracehttp.New(
		context.Background(),
		otlptracehttp.WithEndpoint(endpoint),
		otlptracehttp.WithInsecure(),
	)
	if err != nil {
		return nil, err
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(resource.NewWithAttributes(
			semconv.SchemaURL,
			semconv.ServiceNameKey.String("service-a"),
		)),
	)
	otel.SetTracerProvider(tp)
	return tp, nil
}

func main() {
	tp, err := initTracer()
	if err != nil {
		fmt.Printf("Failed to initialize tracer: %v\n", err)
		os.Exit(1)
	}
	defer func() { _ = tp.Shutdown(context.Background()) }()

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		randomInt := rand.Intn(15000)
		requestPath := r.URL.Path
		idStr := strings.TrimPrefix(requestPath, "/")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			// Если преобразование не удалось (например, "/items/abc"),
			// возвращаем ошибку "Bad Request" или "Not Found".
			http.Error(w, "Неверный формат ID", http.StatusBadRequest)
			return
		}
		fmt.Println(id)
		fmt.Fprintf(w, "%d", randomInt)
	})

	// Оборачиваем handler в otelhttp для автоматической инструментации
	wrappedHandler := otelhttp.NewHandler(handler, "service-a")

	http.Handle("/", wrappedHandler)
	fmt.Printf("Сервис запущен на http://localhost%s\n", PORT)
	err = http.ListenAndServe(PORT, nil)
	if err != nil {
		fmt.Println(err)
	}
}
