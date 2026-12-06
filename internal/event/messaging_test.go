package event

import (
	"encoding/json"
	messaging "github.com/eclipse-xfsc/nats-message-library"
	"testing"
)

func TestStorageMessageBinding(t *testing.T) {
	for _, raw := range []string{`{"id":"credential-1"}`, `{"id":"credential-1","holderBinding":{"namespace":"tenant","group":"account","keyId":"key-3"}}`} {
		var msg messaging.StorageServiceStoreMessage
		if err := json.Unmarshal([]byte(raw), &msg); err != nil {
			t.Fatal(err)
		}
		if raw == `{"id":"credential-1"}` {
			if msg.HolderBinding != nil {
				t.Fatal("legacy message has binding")
			}
			continue
		}
		if msg.HolderBinding == nil || msg.HolderBinding.KeyId != "key-3" {
			t.Fatal("binding lost")
		}
	}
}
