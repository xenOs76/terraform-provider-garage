package garage_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/xenos76/terraform-provider-garage/internal/garage"
)

func TestCreateBucketAndGetInfo(t *testing.T) {
	t.Parallel()

	bucket := garage.BucketInfo{
		ID:            "abc123",
		Created:       "2025-01-01T00:00:00Z",
		GlobalAliases: []string{"my-bucket"},
		WebsiteAccess: false,
		Keys:          []garage.BucketInfoKey{},
		Objects:       0,
		Bytes:         0,
		Quotas:        garage.BucketQuotas{},
	}

	srv := httptest.NewServer(createBucketGetInfoHandler(t, bucket))
	defer srv.Close()

	client, err := garage.NewClient(srv.URL, "test-token", garage.WithMaxRetries(0))
	if err != nil {
		t.Fatal(err)
	}

	alias := "my-bucket"
	created, err := client.CreateBucket(context.Background(), garage.CreateBucketRequest{
		GlobalAlias: &alias,
	})
	if err != nil {
		t.Fatal(err)
	}
	if created.ID != "abc123" {
		t.Fatalf("expected id abc123, got %s", created.ID)
	}

	got, err := client.GetBucketInfo(context.Background(), "abc123")
	if err != nil {
		t.Fatal(err)
	}
	if got.GlobalAliases[0] != "my-bucket" {
		t.Fatalf("unexpected alias: %v", got.GlobalAliases)
	}
}

func TestSyncBucketKeyPermissions(t *testing.T) {
	t.Parallel()

	var allowCalls, denyCalls int
	bucket := garage.BucketInfo{
		ID: "bucket1",
		Keys: []garage.BucketInfoKey{
			{
				AccessKeyID: "key1",
				Permissions: garage.BucketKeyPerm{Read: true, Write: false, Owner: false},
			},
		},
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v2/GetBucketInfo":
			_ = json.NewEncoder(w).Encode(bucket)
		case "/v2/AllowBucketKey":
			allowCalls++
			var req garage.BucketKeyPermChangeRequest
			_ = json.NewDecoder(r.Body).Decode(&req)
			if req.Permissions.Write {
				bucket.Keys[0].Permissions.Write = true
			}
			_ = json.NewEncoder(w).Encode(bucket)
		case "/v2/DenyBucketKey":
			denyCalls++
			var req garage.BucketKeyPermChangeRequest
			_ = json.NewDecoder(r.Body).Decode(&req)
			if req.Permissions.Read {
				bucket.Keys[0].Permissions.Read = false
			}
			_ = json.NewEncoder(w).Encode(bucket)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client, err := garage.NewClient(srv.URL, "token", garage.WithMaxRetries(0))
	if err != nil {
		t.Fatal(err)
	}

	err = client.SyncBucketKeyPermissions(context.Background(), "bucket1", "key1", garage.BucketKeyPerm{
		Read: false, Write: true, Owner: false,
	})
	if err != nil {
		t.Fatal(err)
	}
	if allowCalls != 1 {
		t.Fatalf("expected 1 allow call, got %d", allowCalls)
	}
	if denyCalls != 1 {
		t.Fatalf("expected 1 deny call, got %d", denyCalls)
	}
}

func TestAPIErrorRetry(t *testing.T) {
	t.Parallel()

	attempts := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		attempts++
		if attempts < 2 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_ = json.NewEncoder(w).Encode([]garage.BucketSummary{})
	}))
	defer srv.Close()

	client, err := garage.NewClient(srv.URL, "token", garage.WithMaxRetries(2))
	if err != nil {
		t.Fatal(err)
	}

	_, err = client.ListBuckets(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if attempts < 2 {
		t.Fatalf("expected retry, attempts=%d", attempts)
	}
}
