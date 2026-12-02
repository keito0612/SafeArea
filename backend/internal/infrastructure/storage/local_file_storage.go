package storage

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// localFileStorage はローカルファイルシステムを使用したFileStorage実装
type localFileStorage struct {
	basePath string
}

// NewLocalFileStorage はローカルファイルストレージの新しいインスタンスを作成する
func NewLocalFileStorage(basePath string) FileStorage {
	return &localFileStorage{
		basePath: basePath,
	}
}

// Get はキーに対応するファイルの内容を取得する
func (s *localFileStorage) Get(ctx context.Context, key string) ([]byte, error) {
	path := s.resolvePath(key)
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("file not found: %s", key)
		}
		return nil, fmt.Errorf("failed to read file: %w", err)
	}
	return data, nil
}

// GetReader はキーに対応するファイルのReaderを取得する
func (s *localFileStorage) GetReader(ctx context.Context, key string) (io.ReadCloser, error) {
	path := s.resolvePath(key)
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("file not found: %s", key)
		}
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	return file, nil
}

// Put はキーに対応するファイルにデータを保存する
func (s *localFileStorage) Put(ctx context.Context, key string, data []byte) (err error) {
	path := s.resolvePath(key)

	// ディレクトリが存在しない場合は作成
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	// 一時ファイルに書き込み後、リネーム（アトミックな書き込み）
	tmpFile, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return fmt.Errorf("failed to create temp file: %w", err)
	}
	defer func() {
		if err != nil {
			os.Remove(tmpFile.Name())
		}
	}()

	if _, err := tmpFile.Write(data); err != nil {
		tmpFile.Close()
		return fmt.Errorf("failed to write data: %w", err)
	}

	if err := tmpFile.Close(); err != nil {
		return fmt.Errorf("failed to close temp file: %w", err)
	}

	if err := os.Rename(tmpFile.Name(), path); err != nil {
		return fmt.Errorf("failed to rename temp file: %w", err)
	}

	return nil
}

// PutReader はReaderからデータを読み取りファイルに保存する
func (s *localFileStorage) PutReader(ctx context.Context, key string, reader io.Reader) (err error) {
	path := s.resolvePath(key)

	// ディレクトリが存在しない場合は作成
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	// 一時ファイルに書き込み後、リネーム（アトミックな書き込み）
	tmpFile, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return fmt.Errorf("failed to create temp file: %w", err)
	}
	defer func() {
		if err != nil {
			os.Remove(tmpFile.Name())
		}
	}()

	if _, err := io.Copy(tmpFile, reader); err != nil {
		tmpFile.Close()
		return fmt.Errorf("failed to copy data: %w", err)
	}

	if err := tmpFile.Close(); err != nil {
		return fmt.Errorf("failed to close temp file: %w", err)
	}

	if err := os.Rename(tmpFile.Name(), path); err != nil {
		return fmt.Errorf("failed to rename temp file: %w", err)
	}

	return nil
}

// Delete はキーに対応するファイルを削除する
func (s *localFileStorage) Delete(ctx context.Context, key string) error {
	path := s.resolvePath(key)
	err := os.Remove(path)
	if err != nil {
		if os.IsNotExist(err) {
			// 存在しないファイルの削除は成功とみなす
			return nil
		}
		return fmt.Errorf("failed to delete file: %w", err)
	}
	return nil
}

// Exists はキーに対応するファイルが存在するか確認する
func (s *localFileStorage) Exists(ctx context.Context, key string) (bool, error) {
	path := s.resolvePath(key)
	_, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, fmt.Errorf("failed to stat file: %w", err)
	}
	return true, nil
}

// resolvePath はキーからファイルパスを解決する
func (s *localFileStorage) resolvePath(key string) string {
	return filepath.Join(s.basePath, key)
}
