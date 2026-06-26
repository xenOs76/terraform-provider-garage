package garage_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/xenos76/terraform-provider-garage/internal/garage"
)

func TestBucketAliasOperations(t *testing.T) {
	t.Parallel()

	bucket := garage.BucketInfo{
		ID:            "b1",
		GlobalAliases: []string{"global-a"},
		LocalAliases: []garage.BucketLocalAlias{
			{AccessKeyID: "k1", Alias: "local-a"},
		},
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		switch r.URL.Path {
		case "/v2/AddBucketAlias", "/v2/RemoveBucketAlias":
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

	ctx := context.Background()

	if _, err := client.AddGlobalBucketAlias(ctx, garage.AddGlobalBucketAliasRequest{
		BucketID: "b1", GlobalAlias: "global-a",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.AddLocalBucketAlias(ctx, garage.AddLocalBucketAliasRequest{
		BucketID: "b1", LocalAlias: "local-a", AccessKeyID: "k1",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.RemoveGlobalBucketAlias(ctx, garage.AddGlobalBucketAliasRequest{
		BucketID: "b1", GlobalAlias: "global-a",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.RemoveLocalBucketAlias(ctx, garage.AddLocalBucketAliasRequest{
		BucketID: "b1", LocalAlias: "local-a", AccessKeyID: "k1",
	}); err != nil {
		t.Fatal(err)
	}
}
