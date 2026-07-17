package logger

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"time"

	"github.com/cloudwego/eino/callbacks"
)

func New() *log.Logger {
	return log.New(os.Stdout, "", log.LstdFlags)
}

type traceIDKey struct{}
type callbackStartKey struct{}

type Logger struct {
	traceID string
}

func WithTraceID(ctx context.Context, traceID string) context.Context {
	if traceID == "" {
		return ctx
	}
	return context.WithValue(ctx, traceIDKey{}, traceID)
}

func TraceID(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if traceID, ok := ctx.Value(traceIDKey{}).(string); ok {
		return traceID
	}
	return ""
}

func FromContext(ctx context.Context) *Logger {
	return &Logger{traceID: TraceID(ctx)}
}

func (l *Logger) Info(message string, fields map[string]any) {
	l.write("info", message, fields)
}

func (l *Logger) Warn(message string, fields map[string]any) {
	l.write("warn", message, fields)
}

func (l *Logger) Error(message string, fields map[string]any) {
	l.write("error", message, fields)
}

func (l *Logger) write(level string, message string, fields map[string]any) {
	record := map[string]any{
		"ts":      time.Now().Format(time.RFC3339Nano),
		"level":   level,
		"message": message,
	}
	if l.traceID != "" {
		record["trace_id"] = l.traceID
	}
	for key, value := range fields {
		record[key] = value
	}
	raw, err := json.Marshal(record)
	if err != nil {
		log.Printf("level=%s trace_id=%s message=%q fields=%v", level, l.traceID, message, fields)
		return
	}
	log.Println(string(raw))
}

func NewEinoCallback(defaultTraceID string) callbacks.Handler {
	return callbacks.NewHandlerBuilder().
		OnStartFn(func(ctx context.Context, info *callbacks.RunInfo, input callbacks.CallbackInput) context.Context {
			traceID := defaultTraceID
			if fromInput := traceIDFromInput(input); fromInput != "" {
				traceID = fromInput
			}
			ctx = WithTraceID(ctx, traceID)
			ctx = context.WithValue(ctx, callbackStartKey{}, time.Now())
			FromContext(ctx).Info("eino component start", runInfoFields(info, nil))
			return ctx
		}).
		OnEndFn(func(ctx context.Context, info *callbacks.RunInfo, output callbacks.CallbackOutput) context.Context {
			fields := runInfoFields(info, nil)
			if started, ok := ctx.Value(callbackStartKey{}).(time.Time); ok {
				fields["elapsed_ms"] = time.Since(started).Milliseconds()
			}
			FromContext(ctx).Info("eino component end", fields)
			return ctx
		}).
		OnErrorFn(func(ctx context.Context, info *callbacks.RunInfo, err error) context.Context {
			fields := runInfoFields(info, map[string]any{"error": err.Error()})
			if started, ok := ctx.Value(callbackStartKey{}).(time.Time); ok {
				fields["elapsed_ms"] = time.Since(started).Milliseconds()
			}
			FromContext(ctx).Error("eino component error", fields)
			return ctx
		}).
		Build()
}

func runInfoFields(info *callbacks.RunInfo, fields map[string]any) map[string]any {
	if fields == nil {
		fields = make(map[string]any)
	}
	if info == nil {
		return fields
	}
	fields["component"] = info.Component
	fields["name"] = info.Name
	fields["type"] = info.Type
	return fields
}

type traceCarrier interface {
	GetTraceID() string
}

func traceIDFromInput(input any) string {
	if carrier, ok := input.(traceCarrier); ok {
		return carrier.GetTraceID()
	}
	return ""
}
