package garage_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/xenos76/terraform-provider-garage/internal/garage"
)

func TestUpdateDeleteBucketAndFindByAlias(t *testing.T) {
	t.Parallel()

	bucket := garage.BucketInfo{ID: "b1", GlobalAliases: []string{"my-bucket"}}
	summaries := []garage.BucketSummary{{
		ID:            "b1",
		GlobalAliases: []string{"my-bucket"},
	}}

	srv := httptest.NewServer(bucketUpdateListHandler(bucket, summaries))
	defer srv.Close()

	client, err := garage.NewClient(srv.URL, "token", garage.WithMaxRetries(0))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	enabled := true
	idx := "index.html"
	updated, err := client.UpdateBucket(ctx, "b1", garage.UpdateBucketRequest{
		WebsiteAccess: &garage.UpdateBucketWebsiteAccess{Enabled: enabled, IndexDocument: &idx},
	})
	if err != nil {
		t.Fatal(err)
	}
	if updated.ID != "b1" {
		t.Fatalf("expected b1, got %s", updated.ID)
	}

	found, err := client.FindBucketByGlobalAlias(ctx, "my-bucket")
	if err != nil {
		t.Fatal(err)
	}
	if found.ID != "b1" {
		t.Fatalf("expected b1, got %s", found.ID)
	}

	if err := client.DeleteBucket(ctx, "b1"); err != nil {
		t.Fatal(err)
	}
}

func TestFindBucketByGlobalAliasNotFound(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode([]garage.BucketSummary{})
	}))
	defer srv.Close()

	client, err := garage.NewClient(srv.URL, "token", garage.WithMaxRetries(0))
	if err != nil {
		t.Fatal(err)
	}

	_, err = client.FindBucketByGlobalAlias(ctx, "missing")
	if err == nil {
		t.Fatal("expected error for missing alias")
	}
	apiErr, ok := err.(*garage.APIError)
	if !ok || apiErr.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 APIError, got %v", err)
	}
}
