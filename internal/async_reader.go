package internal

import (
	"context"
	"fmt"
	"github/officialevsty/readst"
	"sync"
	"time"
)

type asyncReader struct{}

// Read асинхронная версия дст ридера
func (ar *asyncReader) Read(paths ...string) ([]readst.DSTFile, error) {
	var results []readst.DSTFile
	var errs []error

	ctx := context.TODO()
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	wg := sync.WaitGroup{}
	resultChan := make(chan readst.DSTFile, len(paths))
	errChan := make(chan error, len(paths))
	for _, path := range paths {
		wg.Add(1)
		go func(path string) {
			defer wg.Done()
			select {
			case <-ctx.Done():
				errChan <- ctx.Err()
				return
			default:
				dst, err := extractKeyFromDST(path)
				if err != nil {
					errChan <- fmt.Errorf("path %s: %w", path, err)
					return
				}
				resultChan <- dst
			}
		}(path)
	}
	// условие закрытие канала
	go func() {
		wg.Wait()
		close(resultChan)
		close(errChan)
	}()

	go func() {
		for dstFile := range resultChan {
			results = append(results, dstFile)
		}
	}()

	hasErrors := false
	for err := range errChan {
		hasErrors = true
		errs = append(errs, err)
	}

	if hasErrors {
		return results, fmt.Errorf("ошибки при обработке %d файлов: %v", len(errs), errs)
	}

	return results, nil
}
