package storage

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

// s3FileStorage はAWS S3を使用したFileStorage実装
type s3FileStorage struct {
	client *s3.Client
	bucket string
	prefix string
}

// S3FileStorageConfig はS3ファイルストレージの設定
type S3FileStorageConfig struct {
	Bucket string
	Prefix string // オプション: キーのプレフィックス（例: "risk-data/"）
	Region string // オプション: 指定しない場合はデフォルト設定を使用
}

// NewS3FileStorage はS3ファイルストレージの新しいインスタンスを作成する
func NewS3FileStorage(ctx context.Context, cfg S3FileStorageConfig) (FileStorage, error) {
	var opts []func(*config.LoadOptions) error
	if cfg.Region != "" {
		opts = append(opts, config.WithRegion(cfg.Region))
	}

	awsCfg, err := config.LoadDefaultConfig(ctx, opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to load AWS config: %w", err)
	}

	client := s3.NewFromConfig(awsCfg)

	return &s3FileStorage{
		client: client,
		bucket: cfg.Bucket,
		prefix: cfg.Prefix,
	}, nil
}

// NewS3FileStorageWithClient は既存のS3クライアントを使用してインスタンスを作成する（テスト用）
func NewS3FileStorageWithClient(client *s3.Client, bucket, prefix string) FileStorage {
	return &s3FileStorage{
		client: client,
		bucket: bucket,
		prefix: prefix,
	}
}

// Get はキーに対応するオブジェクトの内容を取得する
func (s *s3FileStorage) Get(ctx context.Context, key string) ([]byte, error) {
	reader, err := s.GetReader(ctx, key)
	if err != nil {
		return nil, err
	}
	defer reader.Close()

	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, fmt.Errorf("failed to read object: %w", err)
	}

	return data, nil
}

// GetReader はキーに対応するオブジェクトのReaderを取得する
func (s *s3FileStorage) GetReader(ctx context.Context, key string) (io.ReadCloser, error) {
	fullKey := s.resolveKey(key)

	output, err := s.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: &s.bucket,
		Key:    &fullKey,
	})
	if err != nil {
		var noSuchKey *types.NoSuchKey
		if errors.As(err, &noSuchKey) {
			return nil, fmt.Errorf("object not found: %s", key)
		}
		return nil, fmt.Errorf("failed to get object: %w", err)
	}

	return output.Body, nil
}

// Put はキーに対応するオブジェクトにデータを保存する
func (s *s3FileStorage) Put(ctx context.Context, key string, data []byte) error {
	return s.PutReader(ctx, key, bytes.NewReader(data))
}

// PutReader はReaderからデータを読み取りオブジェクトに保存する
func (s *s3FileStorage) PutReader(ctx context.Context, key string, reader io.Reader) error {
	fullKey := s.resolveKey(key)

	// io.Readerをio.ReadSeekerに変換する必要がある場合
	var body io.Reader = reader
	if rs, ok := reader.(io.ReadSeeker); ok {
		body = rs
	} else {
		// ReadSeekerでない場合は、一度全て読み込む
		data, err := io.ReadAll(reader)
		if err != nil {
			return fmt.Errorf("failed to read data: %w", err)
		}
		body = bytes.NewReader(data)
	}

	_, err := s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket: &s.bucket,
		Key:    &fullKey,
		Body:   body,
	})
	if err != nil {
		return fmt.Errorf("failed to put object: %w", err)
	}

	return nil
}

// Delete はキーに対応するオブジェクトを削除する
func (s *s3FileStorage) Delete(ctx context.Context, key string) error {
	fullKey := s.resolveKey(key)

	_, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: &s.bucket,
		Key:    &fullKey,
	})
	if err != nil {
		return fmt.Errorf("failed to delete object: %w", err)
	}

	return nil
}

// Exists はキーに対応するオブジェクトが存在するか確認する
func (s *s3FileStorage) Exists(ctx context.Context, key string) (bool, error) {
	fullKey := s.resolveKey(key)

	_, err := s.client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: &s.bucket,
		Key:    &fullKey,
	})
	if err != nil {
		var notFound *types.NotFound
		if errors.As(err, &notFound) {
			return false, nil
		}
		return false, fmt.Errorf("failed to check object existence: %w", err)
	}

	return true, nil
}

// resolveKey はキーにプレフィックスを付与する
func (s *s3FileStorage) resolveKey(key string) string {
	if s.prefix == "" {
		return key
	}
	return s.prefix + key
}
