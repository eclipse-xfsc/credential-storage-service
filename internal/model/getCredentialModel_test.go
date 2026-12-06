package model

import (
	"encoding/json"
	messaging "github.com/eclipse-xfsc/nats-message-library"
	"testing"
)

func TestOptionalHolderBindings(t *testing.T) {
	for _, bound := range []bool{false, true} {
		m := GetCredentialModel{Credentials: map[string]interface{}{"c1": "unchanged"}}
		if bound {
			m.HolderBindings = map[string]messaging.HolderBinding{"c1": {Namespace: "tenant", Group: "account", KeyId: "key-1"}}
		}
		raw, err := json.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		var result map[string]json.RawMessage
		if err = json.Unmarshal(raw, &result); err != nil {
			t.Fatal(err)
		}
		if _, ok := result["holderBindings"]; ok != bound {
			t.Fatal("unexpected holderBindings field")
		}
		if string(result["credentials"]) != `{"c1":"unchanged"}` {
			t.Fatal("credential changed")
		}
	}
}
