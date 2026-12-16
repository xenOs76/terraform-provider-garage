package garage_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/xenos76/terraform-provider-garage/internal/garage"
)

func TestAllClientMethodsPropagateAPIErrors(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte("bad"))
	}))
	defer srv.Close()

	client, err := garage.NewClient(srv.URL, "token", garage.WithMaxRetries(0))
	if err != nil {
		t.Fatal(err)
	}

	alias := "a"
	calls := []struct {
		name string
		call func() error
	}{
		{
			name: "CreateBucket",
			call: func() error {
				_, err := client.CreateBucket(ctx, garage.CreateBucketRequest{GlobalAlias: &alias})
				return err
			},
		},
		{
			name: "GetBucketInfo",
			call: func() error {
				_, err := client.GetBucketInfo(ctx, "id")
				return err
			},
		},
		{
			name: "UpdateBucket",
			call: func() error {
				_, err := client.UpdateBucket(ctx, "id", garage.UpdateBucketRequest{})
				return err
			},
		},
		{name: "DeleteBucket", call: func() error { return client.DeleteBucket(ctx, "id") }},
		{
			name: "ListBuckets",
			call: func() error {
				_, err := client.ListBuckets(ctx)
				return err
			},
		},
		{
			name: "CreateKey",
			call: func() error {
				_, err := client.CreateKey(ctx, garage.UpdateKeyRequest{})
				return err
			},
		},
		{
			name: "GetKeyInfo",
			call: func() error {
				_, err := client.GetKeyInfo(ctx, "id")
				return err
			},
		},
		{
			name: "UpdateKey",
			call: func() error {
				_, err := client.UpdateKey(ctx, "id", garage.UpdateKeyRequest{})
				return err
			},
		},
		{name: "DeleteKey", call: func() error { return client.DeleteKey(ctx, "id") }},
		{
			name: "ListKeys",
			call: func() error {
				_, err := client.ListKeys(ctx)
				return err
			},
		},
		{
			name: "AddGlobalBucketAlias",
			call: func() error {
				_, err := client.AddGlobalBucketAlias(ctx, garage.AddGlobalBucketAliasRequest{})
				return err
			},
		},
		{
			name: "AddLocalBucketAlias",
			call: func() error {
				_, err := client.AddLocalBucketAlias(ctx, garage.AddLocalBucketAliasRequest{})
				return err
			},
		},
		{
			name: "RemoveGlobalBucketAlias",
			call: func() error {
				_, err := client.RemoveGlobalBucketAlias(ctx, garage.AddGlobalBucketAliasRequest{})
				return err
			},
		},
		{
			name: "RemoveLocalBucketAlias",
			call: func() error {
				_, err := client.RemoveLocalBucketAlias(ctx, garage.AddLocalBucketAliasRequest{})
				return err
			},
		},
		{
			name: "AllowBucketKey",
			call: func() error {
				_, err := client.AllowBucketKey(ctx, garage.BucketKeyPermChangeRequest{})
				return err
			},
		},
		{
			name: "DenyBucketKey",
			call: func() error {
				_, err := client.DenyBucketKey(ctx, garage.BucketKeyPermChangeRequest{})
				return err
			},
		},
	}
	for _, tc := range calls {
		if err := tc.call(); err == nil {
			t.Fatalf("%s: expected error", tc.name)
		}
	}
}
