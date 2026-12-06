package model

import (
	messaging "github.com/eclipse-xfsc/nats-message-library"
	"github.com/eclipse-xfsc/oid4-vci-vp-library/model/presentation"
)

type GetCredentialModel struct {
	HolderBindings map[string]messaging.HolderBinding `json:"holderBindings,omitempty"`
	Credentials    map[string]interface{}             `json:"credentials,omitempty"`
	Receipt        string                             `json:"receipt,omitempty"`
	Groups         []presentation.FilterResult        `json:"groups,omitempty"`
}
