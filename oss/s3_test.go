// Author: Lutong.li
package oss

import (
	"context"
	"fmt"
	"log"
	"testing"

	// AWS SDK v2 的包
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	// MinIO SDK 的包（注意起别名，避免和 AWS 的 credentials 冲突）
	"github.com/minio/minio-go/v7"
	minioCreds "github.com/minio/minio-go/v7/pkg/credentials"
)

// TestOSS 使用 MinIO 原生 SDK 连接
func TestOSS(t *testing.T) {
	// 1. 配置连接参数
	endpoint := "localhost:19000" // 注意：不要带 http:// 前缀
	accessKeyID := "minioadmin"
	secretAccessKey := "minioadmin123"
	useSSL := false // 本地测试通常是 false

	// 2. 初始化客户端
	minioClient, err := minio.New(endpoint, &minio.Options{
		Creds:  minioCreds.NewStaticV4(accessKeyID, secretAccessKey, ""), // 👈 使用别名
		Secure: useSSL,
	})
	if err != nil {
		log.Fatalln("连接失败:", err)
	}

	log.Println("连接成功:", minioClient)

	// 3. 简单验证：检查一个 Bucket 是否存在
	ctx := context.Background()
	bucketName := "webook-static" // 你在控制台创建的 Bucket
	exists, err := minioClient.BucketExists(ctx, bucketName)
	if err != nil {
		log.Fatalln("检查 Bucket 失败:", err)
	}
	log.Printf("Bucket %s 存在: %v\n", bucketName, exists)
}

// TestS3 使用 AWS SDK v2 连接
func TestS3(t *testing.T) {
	// 1. 配置凭证和区域（区域对本地 MinIO 不重要，但 SDK 要求必填）
	cfg := aws.Config{
		Region: "us-east-1",
		Credentials: credentials.NewStaticCredentialsProvider(
			"minioadmin",    // Access Key
			"minioadmin123", // Secret Key
			"",
		),
	}

	// 2. 创建 S3 客户端，关键是指定本地 Endpoint 和 PathStyle
	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String("http://localhost:19000") // 本地地址
		o.UsePathStyle = true                                 // 必须开启
	})

	// 3. 验证连接：列出 Bucket
	ctx := context.Background()
	result, err := client.ListBuckets(ctx, &s3.ListBucketsInput{})
	if err != nil {
		log.Fatalf("连接失败: %v", err)
	}

	fmt.Println("连接成功，当前 Buckets:", result)
	for _, b := range result.Buckets {
		fmt.Println("-", *b.Name)
	}
}
