package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/sdk/trace"
)

func instrument(h http.Handler) (http.Handler, func()) {
	stop := func() {}
	if os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT") != "" || os.Getenv("OTEL_EXPORTER_OTLP_TRACES_ENDPOINT") != "" {
		exp, e := otlptracehttp.New(context.Background())
		if e != nil {
			slog.Error("trace exporter", "error", e)
		} else {
			p := trace.NewTracerProvider(trace.WithBatcher(exp))
			otel.SetTracerProvider(p)
			stop = func() { _ = p.Shutdown(context.Background()) }
		}
	}
	return otelhttp.NewHandler(h, "lotnight.api"), stop
}
