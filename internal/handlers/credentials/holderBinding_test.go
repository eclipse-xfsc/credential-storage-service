package handlers

import (
	"net/http"
	"testing"
)

func TestReadHolderBinding(t *testing.T) {
	for _, tc := range []struct {
		name           string
		headers        map[string]string
		invalid, bound bool
	}{
		{name: "legacy"},
		{name: "complete", headers: map[string]string{"X-Holder-Namespace": "tenant", "X-Holder-Group": "account", "X-Holder-Key": "key"}, bound: true},
		{name: "thumbprint", headers: map[string]string{"X-Holder-Namespace": "tenant", "X-Holder-Group": "account", "X-Holder-Key": "key", "X-Holder-JWK-Thumbprint": "thumb"}, bound: true},
		{name: "partial", headers: map[string]string{"X-Holder-Key": "key"}, invalid: true},
		{name: "thumbprint only", headers: map[string]string{"X-Holder-JWK-Thumbprint": "thumb"}, invalid: true},
		{name: "empty", headers: map[string]string{"X-Holder-Key": " "}, invalid: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := http.Header{}
			for k, v := range tc.headers {
				h.Set(k, v)
			}
			b, err := readHolderBinding(h)
			if (err != nil) != tc.invalid || (b != nil) != tc.bound {
				t.Fatalf("binding=%+v err=%v", b, err)
			}
			if b != nil && (b.Namespace != "tenant" || b.Group != "account" || b.KeyId != "key" || b.JWKThumbprint != tc.headers["X-Holder-JWK-Thumbprint"]) {
				t.Fatalf("unexpected binding %+v", b)
			}
		})
	}
	h := http.Header{}
	h.Add("X-Holder-Key", "one")
	h.Add("X-Holder-Key", "two")
	if _, err := readHolderBinding(h); err == nil {
		t.Fatal("duplicate accepted")
	}
}
