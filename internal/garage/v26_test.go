package garage_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/xenos76/terraform-provider-garage/internal/garage"
)

func TestBucketLookupV26(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	var seenPath, seenQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenPath = r.URL.Path
		seenQuery = r.URL.RawQuery
		_ = json.NewEncoder(w).Encode(garage.BucketInfo{
			ID:            "b1",
			GlobalAliases: []string{"my-alias"},
			Keys: []garage.BucketInfoKey{{
				AccessKeyID:        "GK01",
				Name:               "k1",
				BucketLocalAliases: []string{"local-a"},
			}},
		})
	}))
	defer srv.Close()

	client, err := garage.NewClient(srv.URL, "token", garage.WithMaxRetries(0))
	if err != nil {
		t.Fatal(err)
	}

	info, err := client.GetBucketInfoByGlobalAlias(ctx, "my-alias")
	if err != nil {
		t.Fatalf("GetBucketInfoByGlobalAlias: %v", err)
	}
	if seenPath != "/v2/GetBucketInfo" || seenQuery != "globalAlias=my-alias" {
		t.Fatalf("unexpected request: %s?%s", seenPath, seenQuery)
	}
	if len(info.Keys) != 1 || len(info.Keys[0].BucketLocalAliases) != 1 {
		t.Fatalf("unexpected BucketLocalAliases: %+v", info.Keys)
	}

	if _, err = client.SearchBucketInfo(ctx, "my-"); err != nil {
		t.Fatalf("SearchBucketInfo: %v", err)
	}
	if seenPath != "/v2/GetBucketInfo" || seenQuery != "search=my-" {
		t.Fatalf("unexpected search request: %s?%s", seenPath, seenQuery)
	}
}

func TestBucketListV26(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	var seenPath, seenQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenPath = r.URL.Path
		seenQuery = r.URL.RawQuery
		switch r.URL.Path {
		case "/v2/ListBuckets":
			_ = json.NewEncoder(w).Encode([]garage.BucketSummary{{ID: "b1"}})
		case "/v2/ListBucketsInfo":
			_ = json.NewEncoder(w).Encode([]garage.BucketInfo{{ID: "b1", Objects: 42, WebsiteAccess: true}})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client, err := garage.NewClient(srv.URL, "token", garage.WithMaxRetries(0))
	if err != nil {
		t.Fatal(err)
	}

	offset, limit := "b0", int64(5)
	opts := &garage.ListOptions{Offset: &offset, Limit: &limit}
	if _, err = client.ListBucketsWithOptions(ctx, opts); err != nil {
		t.Fatalf("ListBucketsWithOptions: %v", err)
	}
	if seenPath != "/v2/ListBuckets" || seenQuery != "limit=5&offset=b0" {
		t.Fatalf("unexpected paginated list request: %s?%s", seenPath, seenQuery)
	}

	infos, err := client.ListBucketsInfo(ctx, opts)
	if err != nil {
		t.Fatalf("ListBucketsInfo: %v", err)
	}
	if seenPath != "/v2/ListBucketsInfo" || seenQuery != "limit=5&offset=b0" {
		t.Fatalf("unexpected ListBucketsInfo request: %s?%s", seenPath, seenQuery)
	}
	if len(infos) != 1 || infos[0].Objects != 42 || !infos[0].WebsiteAccess {
		t.Fatalf("unexpected ListBucketsInfo result: %+v", infos)
	}
}

func TestKeyImportAndLookupV26(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	var seenPath, seenQuery string
	secret := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenPath = r.URL.Path
		seenQuery = r.URL.RawQuery
		resp := garage.KeyInfo{
			AccessKeyID: "GK0123456789abcdef01234567",
			Name:        "imported",
			Buckets:     []garage.KeyInfoBucket{{ID: "b1", LocalAliases: []string{"local-b"}}},
		}
		if r.URL.Path == "/v2/ImportKey" || r.URL.Query().Get("showSecretKey") == "true" {
			resp.SecretAccessKey = &secret
		}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()

	client, err := garage.NewClient(srv.URL, "token", garage.WithMaxRetries(0))
	if err != nil {
		t.Fatal(err)
	}

	name := "imported"
	imported, err := client.ImportKey(ctx, garage.ImportKeyRequest{
		AccessKeyID:     "GK0123456789abcdef01234567",
		SecretAccessKey: secret,
		Name:            &name,
	})
	if err != nil || seenPath != "/v2/ImportKey" || imported.Name != "imported" {
		t.Fatalf("ImportKey failed: err=%v path=%s resp=%+v", err, seenPath, imported)
	}

	info, err := client.GetKeyInfoWithOptions(ctx, "GK01", true)
	if err != nil || seenQuery != "id=GK01&showSecretKey=true" {
		t.Fatalf("GetKeyInfoWithOptions failed: err=%v query=%s", err, seenQuery)
	}
	if info.SecretAccessKey == nil || *info.SecretAccessKey != secret {
		t.Fatalf("expected secret access key, got %v", info.SecretAccessKey)
	}

	if _, err = client.SearchKeyInfo(ctx, "k1", true); err != nil || seenQuery != "search=k1&showSecretKey=true" {
		t.Fatalf("SearchKeyInfo failed: err=%v query=%s", err, seenQuery)
	}
}

func TestKeyListV26(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	var seenPath, seenQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenPath = r.URL.Path
		seenQuery = r.URL.RawQuery
		switch r.URL.Path {
		case "/v2/ListKeys":
			_ = json.NewEncoder(w).Encode([]garage.KeySummary{{ID: "GK01", Name: "k1"}})
		case "/v2/ListKeysInfo":
			_ = json.NewEncoder(w).Encode([]garage.KeyInfo{{AccessKeyID: "GK01", Permissions: garage.KeyPerm{CreateBucket: true}}})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client, err := garage.NewClient(srv.URL, "token", garage.WithMaxRetries(0))
	if err != nil {
		t.Fatal(err)
	}

	offset, limit := "GK00", int64(3)
	opts := &garage.ListOptions{Offset: &offset, Limit: &limit}
	if _, err = client.ListKeysWithOptions(ctx, opts); err != nil || seenPath != "/v2/ListKeys" || seenQuery != "limit=3&offset=GK00" {
		t.Fatalf("ListKeysWithOptions failed: err=%v path=%s query=%s", err, seenPath, seenQuery)
	}

	infos, err := client.ListKeysInfo(ctx, opts)
	if err != nil || seenPath != "/v2/ListKeysInfo" || seenQuery != "limit=3&offset=GK00" {
		t.Fatalf("ListKeysInfo failed: err=%v path=%s query=%s", err, seenPath, seenQuery)
	}
	if len(infos) != 1 || !infos[0].Permissions.CreateBucket {
		t.Fatalf("unexpected ListKeysInfo result: %+v", infos)
	}
}
