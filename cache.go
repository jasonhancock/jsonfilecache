package jsonfilecache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Cache[T any] struct {
	file    string
	ttl     time.Duration
	fetchFn FetchFunc[T]

	lock sync.Mutex
}

type FetchFunc[T any] func(ctx context.Context) (T, error)

func NewCache[T any](file string, ttl time.Duration, fn FetchFunc[T], perms fs.FileMode) (*Cache[T], error) {
	dir := filepath.Dir(file)
	if err := os.MkdirAll(dir, perms); err != nil {
		return nil, err
	}

	if fn == nil {
		return nil, errors.New("no fetch function defined")
	}

	return &Cache[T]{
		file:    file,
		ttl:     ttl,
		fetchFn: fn,
	}, nil
}

func (c *Cache[T]) Get(ctx context.Context) (T, error) {
	c.lock.Lock()
	defer c.lock.Unlock()

	var zero T

	fetch := false

	fi, err := os.Stat(c.file)
	if err != nil {
		if os.IsNotExist(err) {
			fetch = true
		} else {
			return zero, err
		}
	}

	if !fetch && time.Since(fi.ModTime()) > c.ttl {
		fetch = true
	}

	var result T
	if fetch {
		result, err = c.fetchFn(ctx)
		if err != nil {
			return zero, fmt.Errorf("fetch: %w", err)
		}

		// write the result to the file
		fh, err := os.Create(c.file)
		if err != nil {
			return zero, fmt.Errorf("creating file: %w", err)
		}
		defer fh.Close()

		enc := json.NewEncoder(fh)
		enc.SetIndent("", "\t")
		if err := enc.Encode(result); err != nil {
			return zero, fmt.Errorf("encoding result: %w", err)
		}
		if err := fh.Close(); err != nil {
			return zero, fmt.Errorf("closing file: %w", err)
		}
	} else {
		fh, err := os.Open(c.file)
		if err != nil {
			return zero, fmt.Errorf("opening file: %w", err)
		}
		defer fh.Close()
		if err := json.NewDecoder(fh).Decode(&result); err != nil {
			return zero, fmt.Errorf("decoding file: %w", err)
		}
	}

	return result, nil
}
