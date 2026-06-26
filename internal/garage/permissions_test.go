package garage_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/xenos76/terraform-provider-garage/internal/garage"
)

func TestRevokeBucketKeyPermissions(t *testing.T) {
	t.Parallel()

	var denyCalls int
	bucket := garage.BucketInfo{ID: "b1"}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v2/DenyBucketKey" {
			denyCalls++
			_ = json.NewEncoder(w).Encode(bucket)
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()

	client, err := garage.NewClient(srv.URL, "token", garage.WithMaxRetries(0))
	if err != nil {
		t.Fatal(err)
	}

	err = client.RevokeBucketKeyPermissions(context.Background(), "b1", "k1", garage.BucketKeyPerm{
		Read: true, Write: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if denyCalls != 1 {
		t.Fatalf("expected 1 deny call, got %d", denyCalls)
	}

	denyCalls = 0
	if err := client.RevokeBucketKeyPermissions(context.Background(), "b1", "k1", garage.BucketKeyPerm{}); err != nil {
		t.Fatal(err)
	}
	if denyCalls != 0 {
		t.Fatalf("expected no deny call for empty perms, got %d", denyCalls)
	}
}
