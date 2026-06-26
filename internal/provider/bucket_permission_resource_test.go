package provider

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/xenos76/terraform-provider-garage/internal/garage"
)

func TestBucketPermissionResource_CRUD(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	bucket := garage.BucketInfo{
		ID: "b1",
		Keys: []garage.BucketInfoKey{{
			AccessKeyID: "k1",
			Permissions: garage.BucketKeyPerm{Read: true, Write: true},
		}},
	}

	client := testGarageClient(t, bucketPermissionHandler(&bucket))

	r := NewBucketPermissionResource()
	s := testResourceSchema(t, r)
	configureResource(t, r, client)

	plan := bucketPermissionResourceModel{
		BucketID:    types.StringValue("b1"),
		AccessKeyID: types.StringValue("k1"),
		Read:        types.BoolValue(true),
		Write:       types.BoolValue(true),
	}
	createResp := &resource.CreateResponse{State: emptyResourceState(t, s)}
	r.Create(ctx, resource.CreateRequest{Plan: testPlan(t, s, &plan)}, createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("create: %v", createResp.Diagnostics)
	}

	var state bucketPermissionResourceModel
	createResp.State.Get(ctx, &state)
	readState := testState(t, s, &state)
	readResp := &resource.ReadResponse{State: readState}
	r.Read(ctx, resource.ReadRequest{State: readState}, readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("read: %v", readResp.Diagnostics)
	}

	updatePlan := state
	updatePlan.Owner = types.BoolValue(true)
	updateResp := &resource.UpdateResponse{State: readState}
	r.Update(ctx, resource.UpdateRequest{Plan: testPlan(t, s, &updatePlan), State: readState}, updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("update: %v", updateResp.Diagnostics)
	}

	delResp := &resource.DeleteResponse{}
	r.Delete(ctx, resource.DeleteRequest{State: readState}, delResp)
	if delResp.Diagnostics.HasError() {
		t.Fatalf("delete: %v", delResp.Diagnostics)
	}

	importResp := importResourceState(t, r, s, "b1/k1")
	if importResp.Diagnostics.HasError() {
		t.Fatalf("import: %v", importResp.Diagnostics)
	}
}

func TestBucketPermissionResource_ReadRemovesWhenKeyMissing(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	bucket := garage.BucketInfo{ID: "b1", Keys: []garage.BucketInfoKey{}}
	client := testGarageClient(t, testJSONHandler(bucket))

	r := NewBucketPermissionResource()
	s := testResourceSchema(t, r)
	configureResource(t, r, client)

	state := testState(t, s, &bucketPermissionResourceModel{
		ID:          types.StringValue("b1/k1"),
		BucketID:    types.StringValue("b1"),
		AccessKeyID: types.StringValue("k1"),
	})
	resp := &resource.ReadResponse{State: state}
	r.Read(ctx, resource.ReadRequest{State: state}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("read: %v", resp.Diagnostics)
	}
	if !resp.State.Raw.IsNull() {
		t.Fatal("expected resource removed")
	}
}

func TestBucketPermissionResource_ReadBackfillsFromAPI(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	bucket := garage.BucketInfo{
		ID: "b1",
		Keys: []garage.BucketInfoKey{{
			AccessKeyID: "k1",
			Permissions: garage.BucketKeyPerm{Read: true, Write: true, Owner: false},
		}},
	}
	client := testGarageClient(t, bucketPermissionHandler(&bucket))

	r := NewBucketPermissionResource()
	s := testResourceSchema(t, r)
	configureResource(t, r, client)

	state := testState(t, s, &bucketPermissionResourceModel{
		ID:          types.StringValue("b1/k1"),
		BucketID:    types.StringValue("b1"),
		AccessKeyID: types.StringValue("k1"),
	})
	resp := &resource.ReadResponse{State: state}
	r.Read(ctx, resource.ReadRequest{State: state}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("read: %v", resp.Diagnostics)
	}

	var got bucketPermissionResourceModel
	resp.State.Get(ctx, &got)
	if got.Read.IsNull() || !got.Read.ValueBool() {
		t.Fatalf("expected read=true, got %v", got.Read)
	}
	if got.Write.IsNull() || !got.Write.ValueBool() {
		t.Fatalf("expected write=true, got %v", got.Write)
	}
	if got.Owner.IsNull() || got.Owner.ValueBool() {
		t.Fatalf("expected owner=false, got %v", got.Owner)
	}
}

func TestBucketPermissionResource_CreateOnlyRead(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	bucket := garage.BucketInfo{
		ID: "b1",
		Keys: []garage.BucketInfoKey{{
			AccessKeyID: "k1",
			Permissions: garage.BucketKeyPerm{},
		}},
	}
	var allowCalls, denyCalls int
	handler := func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v2/GetBucketInfo":
			_ = json.NewEncoder(w).Encode(bucket)
		case "/v2/AllowBucketKey":
			allowCalls++
			var req garage.BucketKeyPermChangeRequest
			_ = json.NewDecoder(r.Body).Decode(&req)
			if req.Permissions.Read {
				bucket.Keys[0].Permissions.Read = true
			}
			if req.Permissions.Write {
				bucket.Keys[0].Permissions.Write = true
			}
			if req.Permissions.Owner {
				bucket.Keys[0].Permissions.Owner = true
			}
			_ = json.NewEncoder(w).Encode(bucket)
		case "/v2/DenyBucketKey":
			denyCalls++
			_ = json.NewEncoder(w).Encode(bucket)
		default:
			http.NotFound(w, r)
		}
	}
	client := testGarageClient(t, handler)

	r := NewBucketPermissionResource()
	s := testResourceSchema(t, r)
	configureResource(t, r, client)

	plan := bucketPermissionResourceModel{
		BucketID:    types.StringValue("b1"),
		AccessKeyID: types.StringValue("k1"),
		Read:        types.BoolValue(true),
		Write:       types.BoolValue(false),
		Owner:       types.BoolValue(false),
	}
	createResp := &resource.CreateResponse{State: emptyResourceState(t, s)}
	r.Create(ctx, resource.CreateRequest{Plan: testPlan(t, s, &plan)}, createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("create: %v", createResp.Diagnostics)
	}
	if allowCalls != 1 {
		t.Fatalf("expected 1 allow call, got %d", allowCalls)
	}
	if denyCalls != 0 {
		t.Fatalf("expected 0 deny calls, got %d", denyCalls)
	}
	if !bucket.Keys[0].Permissions.Read || bucket.Keys[0].Permissions.Write || bucket.Keys[0].Permissions.Owner {
		t.Fatalf("expected only read granted, got %+v", bucket.Keys[0].Permissions)
	}
}

func TestBucketPermissionResource_UpdateDoesNotRevokeOmittedWrite(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	bucket := garage.BucketInfo{
		ID: "b1",
		Keys: []garage.BucketInfoKey{{
			AccessKeyID: "k1",
			Permissions: garage.BucketKeyPerm{Read: true, Write: true, Owner: false},
		}},
	}
	var denyCalls int
	handler := func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v2/GetBucketInfo":
			_ = json.NewEncoder(w).Encode(bucket)
		case "/v2/AllowBucketKey":
			var req garage.BucketKeyPermChangeRequest
			_ = json.NewDecoder(r.Body).Decode(&req)
			if req.Permissions.Owner {
				bucket.Keys[0].Permissions.Owner = true
			}
			_ = json.NewEncoder(w).Encode(bucket)
		case "/v2/DenyBucketKey":
			denyCalls++
			_ = json.NewEncoder(w).Encode(bucket)
		default:
			http.NotFound(w, r)
		}
	}
	client := testGarageClient(t, handler)

	r := NewBucketPermissionResource()
	s := testResourceSchema(t, r)
	configureResource(t, r, client)

	state := testState(t, s, &bucketPermissionResourceModel{
		ID:          types.StringValue("b1/k1"),
		BucketID:    types.StringValue("b1"),
		AccessKeyID: types.StringValue("k1"),
		Read:        types.BoolValue(true),
		Write:       types.BoolValue(true),
		Owner:       types.BoolValue(false),
	})
	updatePlan := bucketPermissionResourceModel{
		BucketID:    types.StringValue("b1"),
		AccessKeyID: types.StringValue("k1"),
		Read:        types.BoolValue(true),
		Write:       types.BoolValue(true),
		Owner:       types.BoolValue(true),
	}
	updateResp := &resource.UpdateResponse{State: state}
	r.Update(ctx, resource.UpdateRequest{Plan: testPlan(t, s, &updatePlan), State: state}, updateResp)
	if updateResp.Diagnostics.HasError() {
		t.Fatalf("update: %v", updateResp.Diagnostics)
	}
	if denyCalls != 0 {
		t.Fatalf("expected no deny calls when write stays true, got %d", denyCalls)
	}
	if !bucket.Keys[0].Permissions.Write {
		t.Fatal("expected write permission preserved")
	}
}

func TestBucketPermissionResource_DeleteRevokesFromAPI(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	bucket := garage.BucketInfo{
		ID: "b1",
		Keys: []garage.BucketInfoKey{{
			AccessKeyID: "k1",
			Permissions: garage.BucketKeyPerm{Read: true, Write: true},
		}},
	}
	var denyCalls int
	var denied garage.BucketKeyPerm
	handler := func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v2/GetBucketInfo":
			_ = json.NewEncoder(w).Encode(bucket)
		case "/v2/DenyBucketKey":
			denyCalls++
			body, err := io.ReadAll(r.Body)
			if err != nil {
				t.Fatalf("read deny body: %v", err)
			}
			var req garage.BucketKeyPermChangeRequest
			if err := json.Unmarshal(body, &req); err != nil {
				t.Fatalf("decode deny body %q: %v", body, err)
			}
			denied = req.Permissions
			_ = json.NewEncoder(w).Encode(bucket)
		default:
			http.NotFound(w, r)
		}
	}
	client := testGarageClient(t, handler)

	r := NewBucketPermissionResource()
	s := testResourceSchema(t, r)
	configureResource(t, r, client)

	state := testState(t, s, &bucketPermissionResourceModel{
		ID:          types.StringValue("b1/k1"),
		BucketID:    types.StringValue("b1"),
		AccessKeyID: types.StringValue("k1"),
	})
	delResp := &resource.DeleteResponse{}
	r.Delete(ctx, resource.DeleteRequest{State: state}, delResp)
	if delResp.Diagnostics.HasError() {
		t.Fatalf("delete: %v", delResp.Diagnostics)
	}
	if denyCalls != 1 {
		t.Fatalf("expected 1 deny call, got %d", denyCalls)
	}
	if !denied.Read || !denied.Write {
		t.Fatalf("expected read and write revoked, got %+v", denied)
	}
}
