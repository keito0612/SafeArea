//go:generate mockgen -source=$GOFILE -destination=../../mock/mock_file_storage.go -package=mock

package storage

import (
	"context"
	"io"
)

// FileStorage はファイルストレージへのアクセスを抽象化するインターフェース
// ローカルファイルシステムとS3の両方に対応
type FileStorage interface {
	// Get はキーに対応するデータを取得する
	Get(ctx context.Context, key string) ([]byte, error)

	// GetReader はキーに対応するReaderを取得する（大きなファイル向け）
	GetReader(ctx context.Context, key string) (io.ReadCloser, error)

	// Put はキーに対応するデータを保存する
	Put(ctx context.Context, key string, data []byte) error

	// PutReader はReaderからデータを読み取り保存する（大きなファイル向け）
	PutReader(ctx context.Context, key string, reader io.Reader) error

	// Delete はキーに対応するデータを削除する
	Delete(ctx context.Context, key string) error

	// Exists はキーに対応するデータが存在するか確認する
	Exists(ctx context.Context, key string) (bool, error)
}
