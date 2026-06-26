package garage_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/xenos76/terraform-provider-garage/internal/garage"
)

func badRequestHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte("bad"))
	}
}

func assertCreateBucketRequest(t *testing.T, r *http.Request) {
	t.Helper()
	var req garage.CreateBucketRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		t.Fatal(err)
	}
	if req.GlobalAlias == nil || *req.GlobalAlias != "my-bucket" {
		t.Fatalf("unexpected global alias: %+v", req)
	}
	if auth := r.Header.Get("Authorization"); auth != "Bearer test-token" {
		t.Fatalf("unexpected auth: %s", auth)
	}
}

func assertGetBucketInfoID(t *testing.T, r *http.Request, wantID string) {
	t.Helper()
	if got := r.URL.Query().Get("id"); got != wantID {
		t.Fatalf("unexpected id: %s", got)
	}
}

func createBucketGetInfoHandler(t *testing.T, bucket garage.BucketInfo) http.HandlerFunc {
	t.Helper()
	return func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v2/CreateBucket":
			assertCreateBucketRequest(t, r)
			_ = json.NewEncoder(w).Encode(bucket)
		case r.Method == http.MethodGet && r.URL.Path == "/v2/GetBucketInfo":
			assertGetBucketInfoID(t, r, "abc123")
			_ = json.NewEncoder(w).Encode(bucket)
		default:
			http.NotFound(w, r)
		}
	}
}

func keyCRUDListHandler(t *testing.T, keyInfo *garage.KeyInfo) http.HandlerFunc {
	t.Helper()
	return func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v2/CreateKey":
			_ = json.NewEncoder(w).Encode(keyInfo)
		case r.Method == http.MethodGet && r.URL.Path == "/v2/GetKeyInfo":
			if r.URL.Query().Get("id") != "key123" {
				t.Fatalf("unexpected id: %s", r.URL.Query().Get("id"))
			}
			_ = json.NewEncoder(w).Encode(keyInfo)
		case r.Method == http.MethodPost && r.URL.Path == "/v2/UpdateKey":
			keyInfo.Name = "updated"
			_ = json.NewEncoder(w).Encode(keyInfo)
		case r.Method == http.MethodPost && r.URL.Path == "/v2/DeleteKey":
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodGet && r.URL.Path == "/v2/ListKeys":
			_ = json.NewEncoder(w).Encode([]garage.KeySummary{{
				AccessKeyID: "key123",
				Name:        "updated",
			}})
		default:
			http.NotFound(w, r)
		}
	}
}

func bucketUpdateListHandler(bucket garage.BucketInfo, summaries []garage.BucketSummary) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v2/UpdateBucket":
			_ = json.NewEncoder(w).Encode(bucket)
		case r.Method == http.MethodPost && r.URL.Path == "/v2/DeleteBucket":
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodGet && r.URL.Path == "/v2/ListBuckets":
			_ = json.NewEncoder(w).Encode(summaries)
		default:
			http.NotFound(w, r)
		}
	}
}
