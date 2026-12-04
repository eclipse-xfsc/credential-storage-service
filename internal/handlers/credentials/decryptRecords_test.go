package handlers

import (
	"context"
	b64 "encoding/base64"
	"errors"
	"fmt"
	"sync/atomic"
	"testing"
	"time"
)

func TestDecryptRecordsBoundedAndExact(t *testing.T) {
	records := map[string]string{}
	for i := 0; i < 100; i++ {
		records[fmt.Sprint(i)] = b64.RawStdEncoding.EncodeToString([]byte(fmt.Sprint(i)))
	}
	var active, peak atomic.Int32
	output, failures := decryptRecords(context.Background(), records, func(raw []byte) ([]byte, error) {
		n := active.Add(1)
		defer active.Add(-1)
		for p := peak.Load(); n > p; p = peak.Load() {
			if peak.CompareAndSwap(p, n) {
				break
			}
		}
		time.Sleep(time.Millisecond)
		return raw, nil
	})
	if len(failures) != 0 || len(output) != len(records) {
		t.Fatal("lost records")
	}
	for id, value := range output {
		if value != id {
			t.Fatal("mixed credential payloads")
		}
	}
	if peak.Load() < 2 || peak.Load() > 8 {
		t.Fatalf("incorrect concurrency: %d", peak.Load())
	}
}

func TestDecryptRecordsIsolatesFailuresAndHonorsCancellation(t *testing.T) {
	records := map[string]string{"bad": "!", "failed": b64.RawStdEncoding.EncodeToString([]byte("failed")), "good": b64.RawStdEncoding.EncodeToString([]byte("good"))}
	output, failures := decryptRecords(context.Background(), records, func(raw []byte) ([]byte, error) {
		if string(raw) == "failed" {
			return nil, errors.New("fixture")
		}
		return raw, nil
	})
	if len(failures) != 2 || len(output) != 1 || output["good"] != "good" {
		t.Fatal("wrong failure isolation")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	output, _ = decryptRecords(ctx, records, func([]byte) ([]byte, error) { t.Error("decrypt after cancellation"); return nil, nil })
	if len(output) != 0 {
		t.Fatal("cancelled request returned records")
	}
}
