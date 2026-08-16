package llm

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"testing"
	"time"

	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/schema"
)

func TestGenerateWithRetryUsesExponentialBackoffForRateLimit(t *testing.T) {
	var calls int
	var delays []time.Duration

	resp, err := generateWithRetry(context.Background(),
		func(context.Context) (*schema.Message, error) {
			calls++
			if calls <= llmRetryCount {
				return nil, apiStatusErr(http.StatusTooManyRequests)
			}
			return &schema.Message{Content: "ok"}, nil
		},
		func(_ context.Context, delay time.Duration) error {
			delays = append(delays, delay)
			return nil
		},
	)
	if err != nil {
		t.Fatalf("generateWithRetry() error = %v", err)
	}
	if resp.Content != "ok" {
		t.Fatalf("response content = %q", resp.Content)
	}
	if calls != llmRetryCount+1 {
		t.Fatalf("calls = %d, want %d", calls, llmRetryCount+1)
	}
	if !reflect.DeepEqual(delays, llmRetryBackoffs) {
		t.Fatalf("delays = %v, want %v", delays, llmRetryBackoffs)
	}
}

func TestGenerateWithRetryUsesExponentialBackoffForServerError(t *testing.T) {
	var calls int
	var delays []time.Duration

	_, err := generateWithRetry(context.Background(),
		func(context.Context) (*schema.Message, error) {
			calls++
			return nil, apiStatusErr(http.StatusBadGateway)
		},
		func(_ context.Context, delay time.Duration) error {
			delays = append(delays, delay)
			return nil
		},
	)
	if err == nil {
		t.Fatal("generateWithRetry() error = nil, want final server error")
	}
	if calls != llmRetryCount+1 {
		t.Fatalf("calls = %d, want %d", calls, llmRetryCount+1)
	}
	if !reflect.DeepEqual(delays, llmRetryBackoffs) {
		t.Fatalf("delays = %v, want %v", delays, llmRetryBackoffs)
	}
}

func TestGenerateWithRetryDoesNotRetryNonRetryableStatus(t *testing.T) {
	var calls int
	var delays []time.Duration

	_, err := generateWithRetry(context.Background(),
		func(context.Context) (*schema.Message, error) {
			calls++
			return nil, apiStatusErr(http.StatusUnauthorized)
		},
		func(_ context.Context, delay time.Duration) error {
			delays = append(delays, delay)
			return nil
		},
	)
	if err == nil {
		t.Fatal("generateWithRetry() error = nil, want unauthorized error")
	}
	if calls != 1 {
		t.Fatalf("calls = %d, want 1", calls)
	}
	if len(delays) != 0 {
		t.Fatalf("delays = %v, want none", delays)
	}
}

func TestGenerateWithRetryStopsWhenContextSleepFails(t *testing.T) {
	wantErr := context.Canceled

	_, err := generateWithRetry(context.Background(),
		func(context.Context) (*schema.Message, error) {
			return nil, apiStatusErr(http.StatusTooManyRequests)
		},
		func(context.Context, time.Duration) error {
			return wantErr
		},
	)
	if !errors.Is(err, wantErr) {
		t.Fatalf("generateWithRetry() error = %v, want %v", err, wantErr)
	}
}

func TestIsRetryableLLMStatus(t *testing.T) {
	tests := []struct {
		status int
		want   bool
	}{
		{status: http.StatusTooManyRequests, want: true},
		{status: http.StatusInternalServerError, want: true},
		{status: http.StatusServiceUnavailable, want: true},
		{status: http.StatusBadRequest, want: false},
		{status: http.StatusUnauthorized, want: false},
		{status: 600, want: false},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprint(tt.status), func(t *testing.T) {
			if got := isRetryableLLMStatus(apiStatusErr(tt.status)); got != tt.want {
				t.Fatalf("isRetryableLLMStatus(%d) = %v, want %v", tt.status, got, tt.want)
			}
		})
	}
}

func apiStatusErr(status int) error {
	return fmt.Errorf("wrapped API error: %w", &openai.APIError{
		HTTPStatusCode: status,
		HTTPStatus:     http.StatusText(status),
		Message:        "test error",
	})
}
