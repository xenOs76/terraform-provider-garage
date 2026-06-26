package garage_test

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/xenos76/terraform-provider-garage/internal/garage"
)

func TestKeySummaryUnmarshal(t *testing.T) {
	t.Parallel()

	const raw = `[{"id":"GKabc123","name":"my-key","expired":false}]`
	var out []garage.KeySummary
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		t.Fatal(err)
	}
	if len(out) != 1 {
		t.Fatalf("expected 1 key, got %d", len(out))
	}
	if out[0].ID != "GKabc123" {
		t.Fatalf("expected GKabc123, got %q", out[0].ID)
	}
}

func TestKeyCRUDAndList(t *testing.T) {
	t.Parallel()

	keyInfo := garage.KeyInfo{
		AccessKeyID: "key123",
		Name:        "test-key",
		Expired:     false,
	}
	secret := "sekret"
	keyInfo.SecretAccessKey = &secret

	srv := httptest.NewServer(keyCRUDListHandler(t, &keyInfo))
	defer srv.Close()

	client, err := garage.NewClient(srv.URL, "token", garage.WithMaxRetries(0))
	if err != nil {
		t.Fatal(err)
	}

	name := "test-key"
	created, err := client.CreateKey(context.Background(), garage.UpdateKeyRequest{Name: &name})
	if err != nil {
		t.Fatal(err)
	}
	if created.AccessKeyID != "key123" {
		t.Fatalf("expected key123, got %s", created.AccessKeyID)
	}

	got, err := client.GetKeyInfo(context.Background(), "key123")
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "test-key" {
		t.Fatalf("unexpected name: %s", got.Name)
	}

	updatedName := "updated"
	updated, err := client.UpdateKey(context.Background(), "key123", garage.UpdateKeyRequest{Name: &updatedName})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Name != "updated" {
		t.Fatalf("expected updated name, got %s", updated.Name)
	}

	keys, err := client.ListKeys(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(keys) != 1 {
		t.Fatalf("expected 1 key, got %d", len(keys))
	}
	if keys[0].ID != "key123" {
		t.Fatalf("expected key123, got %q", keys[0].ID)
	}

	if err := client.DeleteKey(context.Background(), "key123"); err != nil {
		t.Fatal(err)
	}
}
