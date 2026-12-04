package handlers

import (
	"errors"
	"fmt"
	"testing"

	"github.com/eclipse-xfsc/credential-storage-service/internal/common"
	"github.com/eclipse-xfsc/credential-storage-service/internal/connection"
	"github.com/eclipse-xfsc/credential-storage-service/internal/model"
	"github.com/gocql/gocql"
)

type missingRecordSession struct {
	connection.SessionInterface
	err error
}

func (s missingRecordSession) Query(string, ...interface{}) connection.QueryInterface {
	return missingRecordQuery{err: s.err}
}

type missingRecordQuery struct {
	connection.QueryInterface
	err error
}

func (q missingRecordQuery) Consistency(gocql.Consistency) connection.QueryInterface { return q }
func (q missingRecordQuery) Scan(...interface{}) error                               { return q.err }

func TestLoadCredentialsRecognizesWrappedNotFound(t *testing.T) {
	for _, presentation := range []bool{false, true} {
		for _, cause := range []error{gocql.ErrNotFound, fmt.Errorf("query failed: %w", gocql.ErrNotFound)} {
			records, err := loadCredentials(model.AuthModel{}, common.Environment{}, missingRecordSession{err: cause}, presentation)
			if err != nil || records == nil || len(records) != 0 {
				t.Fatalf("missing records must be an empty result: records=%v err=%v", records, err)
			}
		}
	}
	errUnavailable := errors.New("database unavailable")
	_, err := loadCredentials(model.AuthModel{}, common.Environment{}, missingRecordSession{err: fmt.Errorf("query failed: %w", errUnavailable)}, false)
	if !errors.Is(err, errUnavailable) {
		t.Fatalf("database failure must propagate: %v", err)
	}
}
