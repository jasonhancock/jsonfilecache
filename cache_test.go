package jsonfilecache

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestCache(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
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

		result, modTime, err := cache.Get(context.Background())
		require.NoError(t, err)
		require.FileExists(t, file)
		require.Equal(t, 1, calls)
		require.False(t, modTime.IsZero())

		require.Equal(t, result, []string{"foo", "bar"})
		data = []string{"bar", "foo"}

		result, _, err = cache.Get(context.Background())
		require.Equal(t, 1, calls)
		require.Equal(t, result, []string{"foo", "bar"})

		time.Sleep(2 * ttl)
		result, _, err = cache.Get(context.Background())
		require.Equal(t, 2, calls)
		require.Equal(t, result, []string{"bar", "foo"})
	})

	t.Run("override TTL", func(t *testing.T) {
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

		result, _, err := cache.Get(context.Background())
		require.NoError(t, err)
		require.FileExists(t, file)
		require.Equal(t, 1, calls)

		require.Equal(t, result, []string{"foo", "bar"})
		data = []string{"bar", "foo"}

		result, _, err = cache.Get(context.Background(), WithTTL(1*time.Nanosecond))
		require.Equal(t, 2, calls)
		require.Equal(t, result, []string{"bar", "foo"})
	})

	t.Run("forceFetch", func(t *testing.T) {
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

		result, _, err := cache.Get(context.Background())
		require.NoError(t, err)
		require.FileExists(t, file)
		require.Equal(t, 1, calls)

		data = []string{"bar", "foo"}

		result, _, err = cache.Get(context.Background())
		require.Equal(t, 1, calls)
		require.Equal(t, result, []string{"foo", "bar"})

		result, _, err = cache.Get(context.Background(), WithForceFetch(true))
		require.Equal(t, 2, calls)
		require.Equal(t, result, []string{"bar", "foo"})
	})
}
