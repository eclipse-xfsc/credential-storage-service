package handlers

import (
	"errors"
	"net/http"
	"strings"

	messaging "github.com/eclipse-xfsc/nats-message-library"
)

// readHolderBinding reads optional storage metadata, not authorization claims.
func readHolderBinding(headers http.Header) (*messaging.HolderBinding, error) {
	names := []string{"X-Holder-Namespace", "X-Holder-Group", "X-Holder-Key", "X-Holder-JWK-Thumbprint"}
	values := make([]string, len(names))
	present := false
	for i, name := range names {
		entries := headers.Values(name)
		if len(entries) == 0 {
			continue
		}
		present = true
		if len(entries) != 1 || strings.TrimSpace(entries[0]) == "" {
			return nil, errors.New("invalid holder binding header: " + name)
		}
		values[i] = strings.TrimSpace(entries[0])
	}
	if !present {
		return nil, nil
	}
	if values[0] == "" || values[1] == "" || values[2] == "" {
		return nil, errors.New("holder binding requires namespace, group and key")
	}
	return &messaging.HolderBinding{Namespace: values[0], Group: values[1], KeyId: values[2], JWKThumbprint: values[3]}, nil
}
