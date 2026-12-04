package handlers

import (
	"context"
	b64 "encoding/base64"
	"sync"
)

// Bound native decryption requests per read. No decrypted credential survives
// this request, and the result map is written by only the collecting goroutine.
func decryptRecords(ctx context.Context, records map[string]string, decrypt func([]byte) ([]byte, error)) (map[string]interface{}, []error) {
	type item struct{ id, encoded string }
	type result struct {
		id   string
		data []byte
		err  error
	}
	jobs := make(chan item)
	results := make(chan result, 8)
	var workers sync.WaitGroup
	count := min(8, len(records))
	workers.Add(count)
	for i := 0; i < count; i++ {
		go func() {
			defer workers.Done()
			for job := range jobs {
				if ctx.Err() != nil {
					continue
				}
				raw, err := b64.RawStdEncoding.DecodeString(job.encoded)
				var data []byte
				if err == nil {
					data, err = decrypt(raw)
				}
				results <- result{job.id, data, err}
			}
		}()
	}
	go func() {
		defer close(jobs)
		for id, encoded := range records {
			select {
			case jobs <- item{id, encoded}:
			case <-ctx.Done():
				return
			}
		}
	}()
	go func() { workers.Wait(); close(results) }()
	output := make(map[string]interface{}, len(records))
	var failures []error
	for value := range results {
		if value.err != nil {
			failures = append(failures, value.err)
			continue
		}
		output[value.id] = string(value.data)
	}
	return output, failures
}
