package storage

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLocalFileStorage(t *testing.T) {
	t.Parallel()

	// テスト用の一時ディレクトリを作成
	tmpDir, err := os.MkdirTemp("", "storage_test")
	require.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	storage := NewLocalFileStorage(tmpDir)
	ctx := context.Background()

	t.Run("Put and Get", func(t *testing.T) {
		key := "test.json"
		data := []byte(`{"key": "value"}`)

		// Put
		err := storage.Put(ctx, key, data)
		require.NoError(t, err)

		// Get
		result, err := storage.Get(ctx, key)
		require.NoError(t, err)
		assert.Equal(t, data, result)
	})

	t.Run("Put and GetReader", func(t *testing.T) {
		key := "test2.json"
		data := []byte(`{"key": "value2"}`)

		// Put
		err := storage.Put(ctx, key, data)
		require.NoError(t, err)

		// GetReader
		reader, err := storage.GetReader(ctx, key)
		require.NoError(t, err)
		defer reader.Close()

		buf := new(bytes.Buffer)
		_, err = buf.ReadFrom(reader)
		require.NoError(t, err)
		assert.Equal(t, data, buf.Bytes())
	})

	t.Run("PutReader", func(t *testing.T) {
		key := "test3.json"
		data := []byte(`{"key": "value3"}`)

		// PutReader
		err := storage.PutReader(ctx, key, bytes.NewReader(data))
		require.NoError(t, err)

		// Get
		result, err := storage.Get(ctx, key)
		require.NoError(t, err)
		assert.Equal(t, data, result)
	})

	t.Run("Exists", func(t *testing.T) {
		key := "exists_test.json"

		// 存在しない
		exists, err := storage.Exists(ctx, key)
		require.NoError(t, err)
		assert.False(t, exists)

		// Put
		err = storage.Put(ctx, key, []byte("test"))
		require.NoError(t, err)

		// 存在する
		exists, err = storage.Exists(ctx, key)
		require.NoError(t, err)
		assert.True(t, exists)
	})

	t.Run("Delete", func(t *testing.T) {
		key := "delete_test.json"

		// Put
		err := storage.Put(ctx, key, []byte("test"))
		require.NoError(t, err)

		// Delete
		err = storage.Delete(ctx, key)
		require.NoError(t, err)

		// 存在しない
		exists, err := storage.Exists(ctx, key)
		require.NoError(t, err)
		assert.False(t, exists)
	})

	t.Run("Delete non-existent file", func(t *testing.T) {
		// 存在しないファイルの削除はエラーにならない
		err := storage.Delete(ctx, "non_existent.json")
		assert.NoError(t, err)
	})

	t.Run("Get non-existent file", func(t *testing.T) {
		_, err := storage.Get(ctx, "non_existent.json")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "file not found")
	})

	t.Run("Nested directory", func(t *testing.T) {
		key := "subdir/nested/test.json"
		data := []byte(`{"nested": true}`)

		// Put（ディレクトリが自動作成される）
		err := storage.Put(ctx, key, data)
		require.NoError(t, err)

		// Get
		result, err := storage.Get(ctx, key)
		require.NoError(t, err)
		assert.Equal(t, data, result)

		// ファイルが正しいパスに作成されている
		_, err = os.Stat(filepath.Join(tmpDir, "subdir", "nested", "test.json"))
		assert.NoError(t, err)
	})
}
