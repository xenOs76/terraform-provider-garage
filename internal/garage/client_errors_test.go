package garage

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

var (
	errTestConnectionReset = errors.New("connection reset by peer")
	errTestRandom          = errors.New("some random error")
)

func TestNewClientValidation(t *testing.T) {
	t.Parallel()

	if _, err := NewClient("", "token"); !errors.Is(err, ErrEmptyEndpoint) {
		t.Fatalf("expected ErrEmptyEndpoint, got %v", err)
	}
	if _, err := NewClient("http://localhost", ""); !errors.Is(err, ErrEmptyToken) {
		t.Fatalf("expected ErrEmptyToken, got %v", err)
	}
}

func TestAPIErrorString(t *testing.T) {
	t.Parallel()

	e := &APIError{StatusCode: 404, Method: "GET", Path: "/v2/GetBucketInfo", Body: "not found"}
	got := e.Error()
	if got != "garage API GET /v2/GetBucketInfo: status 404: not found" {
		t.Fatalf("unexpected error: %q", got)
	}
	e.Body = ""
	if got := e.Error(); got != "garage API GET /v2/GetBucketInfo: status 404" {
		t.Fatalf("unexpected error: %s", got)
	}
}

func TestIsRetryableStatus(t *testing.T) {
	t.Parallel()

	cases := map[int]bool{
		http.StatusTooManyRequests:     true,
		http.StatusInternalServerError: true,
		http.StatusBadGateway:          true,
		http.StatusServiceUnavailable:  true,
		http.StatusGatewayTimeout:      true,
		http.StatusNotFound:            false,
		http.StatusBadRequest:          false,
	}
	for status, want := range cases {
		if got := isRetryableStatus(status); got != want {
			t.Fatalf("status %d: want %v, got %v", status, want, got)
		}
	}
}

func TestIsRetryableError(t *testing.T) {
	t.Parallel()

	if isRetryableError(nil) {
		t.Fatal("nil should not be retryable")
	}
	if !isRetryableError(context.DeadlineExceeded) {
		t.Fatal("DeadlineExceeded should be retryable")
	}
	if !isRetryableError(errTestConnectionReset) {
		t.Fatal("connection reset should be retryable")
	}
	if isRetryableError(errTestRandom) {
		t.Fatal("unknown errors should not be retryable")
	}
	if isRetryableError(context.Canceled) {
		t.Fatal("Canceled should not be retryable")
	}
}

func TestClientOptionsAndNoRetryOn4xx(t *testing.T) {
	t.Parallel()

	attempts := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		attempts++
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte("bad request"))
	}))
	defer srv.Close()

	client, err := NewClient(srv.URL, "token",
		WithTimeout(5),
		WithMaxRetries(3),
		WithRetryWait(1, 2),
	)
	if err != nil {
		t.Fatal(err)
	}
	if client.httpClient.Timeout != 5*time.Second {
		t.Fatalf("expected 5s timeout, got %v", client.httpClient.Timeout)
	}

	_, err = client.ListBuckets(context.Background())
	if err == nil {
		t.Fatal("expected error")
	}
	if attempts != 1 {
		t.Fatalf("4xx should not retry, attempts=%d", attempts)
	}
}

func TestDecodeErrorNotRetried(t *testing.T) {
	t.Parallel()

	attempts := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		attempts++
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("not-json"))
	}))
	defer srv.Close()

	client, err := NewClient(srv.URL, "token", WithMaxRetries(2))
	if err != nil {
		t.Fatal(err)
	}

	var out []BucketSummary
	err = client.do(context.Background(), http.MethodGet, "/v2/ListBuckets", nil, nil, &out)
	if err == nil {
		t.Fatal("expected decode error")
	}
	if attempts != 1 {
		t.Fatalf("decode error should not retry, attempts=%d", attempts)
	}
}

func TestDecodeErrorOnPostNotRetried(t *testing.T) {
	t.Parallel()

	attempts := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		attempts++
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("not-json"))
	}))
	defer srv.Close()

	client, err := NewClient(srv.URL, "token", WithMaxRetries(2))
	if err != nil {
		t.Fatal(err)
	}

	name := "test-key"
	_, err = client.CreateKey(context.Background(), UpdateKeyRequest{Name: &name})
	if err == nil {
		t.Fatal("expected decode error")
	}
	if attempts != 1 {
		t.Fatalf("POST decode error should not retry, attempts=%d", attempts)
	}
}

func TestContextCanceledNotRetried(t *testing.T) {
	t.Parallel()

	attempts := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		attempts++
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	client, err := NewClient(srv.URL, "token", WithMaxRetries(2))
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err = client.ListBuckets(ctx)
	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
	if attempts != 0 {
		t.Fatalf("canceled context should not retry, attempts=%d", attempts)
	}
}

func TestBackoffCap(t *testing.T) {
	t.Parallel()

	client, err := NewClient("http://localhost", "token", WithRetryWait(1, 2))
	if err != nil {
		t.Fatal(err)
	}
	for attempt := 0; attempt < 10; attempt++ {
		d := client.backoff(attempt)
		if d < 0 || d > client.maxWait {
			t.Fatalf("backoff %d out of range: %v", attempt, d)
		}
	}
}

func TestEmptyResponseBody(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	client, err := NewClient(srv.URL, "token", WithMaxRetries(0))
	if err != nil {
		t.Fatal(err)
	}
	if err := client.DeleteBucket(context.Background(), "b1"); err != nil {
		t.Fatal(err)
	}
}

func TestInvalidJSONResponse(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode("unexpected")
	}))
	defer srv.Close()

	client, err := NewClient(srv.URL, "token", WithMaxRetries(0))
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.GetBucketInfo(context.Background(), "x")
	if err == nil {
		t.Fatal("expected decode error")
	}
}
