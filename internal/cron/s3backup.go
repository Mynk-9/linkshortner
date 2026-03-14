package cron

import (
	"bytes"
	"context"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/robfig/cron/v3"
)

func StartS3Backup(bucket, keyPrefix, dbPath, cronExpr string) (func(), error) {
	if bucket == "" {
		return func() {}, nil
	}
	cfg, err := config.LoadDefaultConfig(context.Background())
	if err != nil {
		return nil, err
	}
	client := s3.NewFromConfig(cfg)
	c := cron.New()
	_, err = c.AddFunc(cronExpr, func() {
		data, err := os.ReadFile(dbPath)
		if err != nil {
			return
		}
		key := keyPrefix + "links.db"
		_, _ = client.PutObject(context.Background(), &s3.PutObjectInput{
			Bucket:      aws.String(bucket),
			Key:         aws.String(key),
			Body:        bytes.NewReader(data),
			ContentType: aws.String("application/octet-stream"),
		})
	})
	if err != nil {
		return nil, err
	}
	c.Start()
	return func() { c.Stop() }, nil
}
