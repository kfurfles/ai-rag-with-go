package minio

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/kfurfles/hfa/package/fs"
	"github.com/kfurfles/hfa/package/log"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type ClientParams struct {
	Endpoint  string
	AccessKey string
	SecretKey string
	Recreate  bool
	SSL       bool
	Name      string
	Ctx       context.Context
}

type Client struct {
	Name  string
	Ctx   context.Context
	Minio *minio.Client
}

func NewMinioClient(params ClientParams) *Client {
	client, err := minio.New(params.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(params.AccessKey, params.SecretKey, ""),
		Secure: params.SSL,
	})

	if err != nil {
		log.Fatal("minio client: Failed to create minio client", err)
	}

	minioClient := Client{
		Ctx:   params.Ctx,
		Name:  params.Name,
		Minio: client,
	}

	if params.Recreate {
		if err := minioClient.deleteBucket(); err != nil {
			log.Fatal("minio client: failed to clean bucket", err)
		}
	}

	if err := minioClient.createBucket(); err != nil {
		log.Fatal("minio client: failed to instantiate: %w", err)
	}

	return &minioClient
}

func (c *Client) deleteBucket() error {
	exists, err := c.existBucket()
	if err != nil {
		return fmt.Errorf("minio client: failed to check bucket %s: %w", c.Name, err)
	}
	if !exists {
		return nil
	}

	ctx := c.Ctx
	opts := minio.ListObjectsOptions{
		Recursive: true,
	}

	for object := range c.Minio.ListObjects(ctx, c.Name, opts) {
		if object.Err != nil {
			return fmt.Errorf("minio client: failed to list object %s: %w", object.Key, object.Err)
		}

		if err := c.Minio.RemoveObject(ctx, c.Name, object.Key, minio.RemoveObjectOptions{}); err != nil {
			return fmt.Errorf("minio client: failed to remove object %s: %w", object.Key, err)
		}
	}

	if err := c.Minio.RemoveBucket(ctx, c.Name); err != nil {
		return fmt.Errorf("minio client: failed to remove bucket %s: %w", c.Name, err)
	}

	return nil
}

func (c *Client) existBucket() (bool, error) {
	exists, err := c.Minio.BucketExists(c.Ctx, c.Name)
	if err != nil {
		return false, fmt.Errorf("minio client: failed to verify if bucket %s exist: %w", c.Name, err)
	}
	return exists, err
}

func (c *Client) createBucket() error {
	err := c.Minio.MakeBucket(c.Ctx, c.Name, minio.MakeBucketOptions{Region: "us-east-1"})
	if err != nil {
		exists, errBucketExists := c.existBucket()
		if errBucketExists == nil && exists {
			log.Info(fmt.Sprintf("minio client: the bucket %s already exist", c.Name), nil)
		} else {
			return fmt.Errorf("minio client: failed to create bucket %s: %w", c.Name, err)
		}
	} else {
		log.Info(fmt.Sprintf("minio client: bucket %s created", c.Name), nil)
	}
	return nil
}

func (c *Client) Save(path string, data io.Reader) (string, error) {
	tmpDir := os.TempDir()
	tmpFile, err := os.CreateTemp(tmpDir, "upload-*")
	if err != nil {
		return "", fmt.Errorf("minio client: failed to create temp file before save file %s: %w", c.Name, err)
	}
	defer os.Remove(tmpFile.Name())
	defer tmpFile.Close()

	_, err = io.Copy(tmpFile, data)
	if err != nil {
		return "", fmt.Errorf(
			"minio client: failed to copy contento to temp file before save file %s: %w", path, err)
	}

	tmpFile.Close()

	objectName := path
	filePath := tmpFile.Name()

	_, err = c.Minio.FPutObject(c.Ctx, c.Name, objectName, filePath, minio.PutObjectOptions{
		ContentType: "application/octet-stream",
	})
	if err != nil {
		return "", fmt.Errorf("minio client: failed to save file on bucket %s: %w", c.Name, err)
	}

	return path, nil
}

func (c *Client) Exist(path string) (bool, error) {
	_, err := c.Minio.StatObject(c.Ctx, c.Name, path, minio.StatObjectOptions{})
	if err != nil {
		var resp minio.ErrorResponse
		if errors.As(err, &resp) {
			if resp.Code == "NoSuchKey" || resp.Code == "NotFound" {
				return false, nil
			}
		}
		return false, fmt.Errorf("minio client: failed to determine if file %s exist: %w", path, err)
	}
	return true, nil
}

func (c *Client) Get(path string) (io.ReadCloser, error) {
	object, err := c.Minio.GetObject(c.Ctx, c.Name, path, minio.GetObjectOptions{})
	if err != nil {
		return nil, fmt.Errorf("minio client: failed to get file: %w", err)
	}

	return object, nil
}

func (c *Client) Remove(path string) (bool, error) {
	exist, err := c.Exist(path)

	if err != nil {
		return false, fmt.Errorf("minio client: failed to remove file %s: %w", path, err)
	}
	if exist == true {
		if err := c.Minio.RemoveObject(c.Ctx, c.Name, path, minio.RemoveObjectOptions{}); err != nil {
			return false, fmt.Errorf("minio client: failed to remove object %s: %w", path, err)
		}
		return true, nil
	}
	return true, nil
}

var _ fs.BaseFileSystem = (*Client)(nil)
