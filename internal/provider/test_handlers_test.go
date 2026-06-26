package provider

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/xenos76/terraform-provider-garage/internal/garage"
)

func applyKeyUpdate(key *garage.KeyInfo, body garage.UpdateKeyRequest) {
	if body.Name != nil {
		key.Name = *body.Name
	}
	if body.Allow != nil && body.Allow.CreateBucket {
		key.Permissions.CreateBucket = true
	}
	if body.Deny != nil && body.Deny.CreateBucket {
		key.Permissions.CreateBucket = false
	}
}

func applyBucketKeyPermissions(perms *garage.BucketKeyPerm, granted garage.BucketKeyPerm) {
	if granted.Read {
		perms.Read = true
	}
	if granted.Write {
		perms.Write = true
	}
	if granted.Owner {
		perms.Owner = true
	}
}

func keyResourceCRUDHandler(key *garage.KeyInfo, secret string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v2/CreateKey":
			key.SecretAccessKey = &secret
			_ = json.NewEncoder(w).Encode(key)
		case r.Method == http.MethodGet && r.URL.Path == "/v2/GetKeyInfo":
			_ = json.NewEncoder(w).Encode(key)
		case r.Method == http.MethodPost && r.URL.Path == "/v2/UpdateKey":
			var body garage.UpdateKeyRequest
			if err := json.NewDecoder(r.Body).Decode(&body); err == nil {
				applyKeyUpdate(key, body)
			}
			_ = json.NewEncoder(w).Encode(key)
		case r.Method == http.MethodPost && r.URL.Path == "/v2/DeleteKey":
			w.WriteHeader(http.StatusOK)
		default:
			http.NotFound(w, r)
		}
	}
}

func bucketPermissionAllowDenyHandler(bucket *garage.BucketInfo, allowCalls, denyCalls *int) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v2/GetBucketInfo":
			_ = json.NewEncoder(w).Encode(bucket)
		case "/v2/AllowBucketKey":
			*allowCalls++
			var req garage.BucketKeyPermChangeRequest
			_ = json.NewDecoder(r.Body).Decode(&req)
			applyBucketKeyPermissions(&bucket.Keys[0].Permissions, req.Permissions)
			_ = json.NewEncoder(w).Encode(bucket)
		case "/v2/DenyBucketKey":
			*denyCalls++
			_ = json.NewEncoder(w).Encode(bucket)
		default:
			http.NotFound(w, r)
		}
	}
}

func bucketPermissionHandler(bucket *garage.BucketInfo) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v2/GetBucketInfo", "/v2/AllowBucketKey", "/v2/DenyBucketKey":
			_ = json.NewEncoder(w).Encode(bucket)
		default:
			http.NotFound(w, r)
		}
	}
}

func bucketAliasHandler(info garage.BucketInfo) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v2/GetBucketInfo", "/v2/AddBucketAlias", "/v2/RemoveBucketAlias":
			_ = json.NewEncoder(w).Encode(info)
		case "/v2/ListBuckets":
			_ = json.NewEncoder(w).Encode([]garage.BucketSummary{{
				ID: "b1",
				LocalAliases: []garage.BucketLocalAlias{
					{AccessKeyID: "k1", Alias: "local-a"},
				},
			}})
		default:
			http.NotFound(w, r)
		}
	}
}

func bucketCreatePolicyHandler(t *testing.T, bucket garage.BucketInfo, updateCalled *bool) http.HandlerFunc {
	t.Helper()
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v2/CreateBucket":
			_ = json.NewEncoder(w).Encode(bucket)
		case "/v2/UpdateBucket":
			*updateCalled = true
			_ = json.NewEncoder(w).Encode(bucket)
		default:
			http.NotFound(w, r)
		}
	}
}

func bucketCreateUpdateFailHandler(bucket garage.BucketInfo) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v2/CreateBucket":
			_ = json.NewEncoder(w).Encode(bucket)
		default:
			w.WriteHeader(http.StatusInternalServerError)
		}
	}
}

func bucketCRUDHandler(bucket garage.BucketInfo) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v2/CreateBucket":
			_ = json.NewEncoder(w).Encode(bucket)
		case r.Method == http.MethodGet && r.URL.Path == "/v2/GetBucketInfo":
			if r.URL.Query().Get("id") == "missing" {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			_ = json.NewEncoder(w).Encode(bucket)
		case r.Method == http.MethodPost && r.URL.Path == "/v2/UpdateBucket":
			_ = json.NewEncoder(w).Encode(bucket)
		case r.Method == http.MethodPost && r.URL.Path == "/v2/DeleteBucket":
			w.WriteHeader(http.StatusOK)
		default:
			http.NotFound(w, r)
		}
	}
}
