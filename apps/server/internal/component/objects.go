package component

import (
	"bytes"
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/aliyun/alibabacloud-oss-go-sdk-v2/oss"
	"github.com/aliyun/alibabacloud-oss-go-sdk-v2/oss/credentials"
	"skillhub/internal/bundle"
)

type Objects interface {
	Put(context.Context, string, []byte) error
	Get(context.Context, string) ([]byte, error)
}
type LocalObjects struct{ Root string }

func (l *LocalObjects) Put(ctx context.Context, key string, b []byte) error {
	if !fs.ValidPath(key) {
		return errors.New("invalid object key")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	p := filepath.Join(l.Root, filepath.FromSlash(key))
	if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(p), ".upload-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if _, err = f.Write(b); err != nil {
		_ = f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}
func (l *LocalObjects) Get(ctx context.Context, key string) ([]byte, error) {
	if !fs.ValidPath(key) {
		return nil, errors.New("invalid object key")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return os.ReadFile(filepath.Join(l.Root, filepath.FromSlash(key)))
}

type OSSObjects struct {
	client *oss.Client
	bucket string
}

func NewOSS(region, endpoint, bucket string) (*OSSObjects, error) {
	if strings.TrimSpace(region) == "" || bucket == "" {
		return nil, errors.New("OSS_REGION 和 OSS_BUCKET 必填")
	}
	cfg := oss.LoadDefaultConfig().WithRegion(region).WithCredentialsProvider(credentials.NewEnvironmentVariableCredentialsProvider())
	if endpoint != "" {
		cfg.WithEndpoint(endpoint)
	}
	return &OSSObjects{oss.NewClient(cfg), bucket}, nil
}
func (o *OSSObjects) Put(ctx context.Context, key string, b []byte) error {
	_, err := o.client.PutObject(ctx, &oss.PutObjectRequest{Bucket: oss.Ptr(o.bucket), Key: oss.Ptr(key), Body: bytes.NewReader(b), ContentType: oss.Ptr("application/json")})
	return err
}
func (o *OSSObjects) Get(ctx context.Context, key string) ([]byte, error) {
	r, err := o.client.GetObject(ctx, &oss.GetObjectRequest{Bucket: oss.Ptr(o.bucket), Key: oss.Ptr(key)})
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()
	b, err := io.ReadAll(io.LimitReader(r.Body, bundle.MaxBytes*2+1))
	if len(b) > bundle.MaxBytes*2 {
		return nil, errors.New("object too large")
	}
	return b, err
}
