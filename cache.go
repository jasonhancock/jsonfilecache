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

func (c *Cache[T]) Get(ctx context.Context, opts ...GetOption) (T, time.Time, error) {
	o := getOptions{
		ttl: c.ttl,
	}
	for _, opt := range opts {
		opt(&o)
	}

	c.lock.Lock()
	defer c.lock.Unlock()

	var zero T

	fetch := o.forceFetch

	fi, err := os.Stat(c.file)
	if err != nil {
		if os.IsNotExist(err) {
			fetch = true
		} else {
			return zero, time.Time{}, err
		}
	}

	if !fetch && time.Since(fi.ModTime()) > o.ttl {
		fetch = true
	}

	var result T
	if fetch {
		result, err = c.fetchFn(ctx)
		if err != nil {
			return zero, time.Time{}, fmt.Errorf("fetch: %w", err)
		}

		// write the result to the file
		fh, err := os.Create(c.file)
		if err != nil {
			return zero, time.Time{}, fmt.Errorf("creating file: %w", err)
		}
		defer fh.Close()

		enc := json.NewEncoder(fh)
		enc.SetIndent("", "\t")
		if err := enc.Encode(result); err != nil {
			return zero, time.Time{}, fmt.Errorf("encoding result: %w", err)
		}
		if err := fh.Close(); err != nil {
			return zero, time.Time{}, fmt.Errorf("closing file: %w", err)
		}
	} else {
		fh, err := os.Open(c.file)
		if err != nil {
			return zero, time.Time{}, fmt.Errorf("opening file: %w", err)
		}
		defer fh.Close()
		if err := json.NewDecoder(fh).Decode(&result); err != nil {
			return zero, time.Time{}, fmt.Errorf("decoding file: %w", err)
		}
	}

	fi, err = os.Stat(c.file)
	if err != nil {
		return result, time.Time{}, fmt.Errorf("stat'ing file: %w", err)
	}

	return result, fi.ModTime(), nil
}

type getOptions struct {
	ttl        time.Duration
	forceFetch bool
}

// GetOption is used to customize the Get operation.
type GetOption func(*getOptions)

// WithForceFetch will set whether or not to force a fetch.
func WithForceFetch(forceFetch bool) GetOption {
	return func(o *getOptions) {
		o.forceFetch = forceFetch
	}
}

// WithTTL changes the TTL used on this Get.
func WithTTL(ttl time.Duration) GetOption {
	return func(o *getOptions) {
		o.ttl = ttl
	}
}
