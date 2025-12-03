package jsonfilecache

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestCache(t *testing.T) {
	data := []string{"foo", "bar"}

	calls := 0
	fn := func(ctx context.Context) ([]string, error) {
		calls++
		return data, nil
	}

	const ttl = 1 * time.Second

	dir := t.TempDir()
	file := filepath.Join(dir, "foo.json")
	cache, err := NewCache(file, ttl, fn, 0755)
	require.NoError(t, err)

	require.NoFileExists(t, file)

	result, err := cache.Get(context.Background())
	require.NoError(t, err)
	require.FileExists(t, file)
	require.Equal(t, 1, calls)

	require.Equal(t, result, []string{"foo", "bar"})
	data = []string{"bar", "foo"}

	result, err = cache.Get(context.Background())
	require.Equal(t, 1, calls)
	require.Equal(t, result, []string{"foo", "bar"})

	time.Sleep(2 * ttl)
	result, err = cache.Get(context.Background())
	require.Equal(t, 2, calls)
	require.Equal(t, result, []string{"bar", "foo"})
}
