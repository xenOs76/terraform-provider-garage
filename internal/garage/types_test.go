package garage_test

import (
	"encoding/json"
	"testing"

	"github.com/xenos76/terraform-provider-garage/internal/garage"
)

func TestUpdateBucketQuotasMarshal(t *testing.T) {
	t.Parallel()

	t.Run("max_objects only", func(t *testing.T) {
		t.Parallel()
		v := int64(1000)
		raw, err := json.Marshal(garage.UpdateBucketQuotas{MaxObjects: &v})
		if err != nil {
			t.Fatal(err)
		}
		got := string(raw)
		if got != `{"maxObjects":1000,"maxSize":null}` && got != `{"maxSize":null,"maxObjects":1000}` {
			t.Fatalf("expected both keys with maxSize null, got %s", got)
		}
	})

	t.Run("clear both", func(t *testing.T) {
		t.Parallel()
		raw, err := json.Marshal(garage.UpdateBucketQuotas{})
		if err != nil {
			t.Fatal(err)
		}
		got := string(raw)
		if got != `{"maxObjects":null,"maxSize":null}` && got != `{"maxSize":null,"maxObjects":null}` {
			t.Fatalf("expected both null, got %s", got)
		}
	})
}
