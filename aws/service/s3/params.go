package s3

import (
	"bytes"
	"path/filepath"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

func CreateGetObjectParams(bucket string, objectKey string) *s3.GetObjectInput {
	return &s3.GetObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(objectKey),
	}
}

func CreateCopyObjectParams(destBucket, sourceBucket, objectKey string) *s3.CopyObjectInput {
	return &s3.CopyObjectInput{
		Bucket:     aws.String(destBucket),
		CopySource: aws.String(filepath.Join(sourceBucket, objectKey)),
		Key:        aws.String(objectKey),
	}
}

func CreateHeadObjectParams(bucket, objectKey string) *s3.HeadObjectInput {
	return &s3.HeadObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(objectKey),
	}
}

func CreatePutObjectParams(buffer []byte, bucket, filePath string) *s3.PutObjectInput {
	return &s3.PutObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(filePath),
		Body:   bytes.NewReader(buffer),
	}
}

func CreateSelectObjectContectParams(bucket, key, expression string) *s3.SelectObjectContentInput {
	return &s3.SelectObjectContentInput{
		Bucket:         aws.String(bucket),
		Key:            aws.String(key),
		Expression:     aws.String(expression),
		ExpressionType: types.ExpressionTypeSql,
	}
}

func CreateS3InputSerializationCSV(compressionType string) *types.InputSerialization {
	return &types.InputSerialization{
		CSV: &types.CSVInput{
			FileHeaderInfo: types.FileHeaderInfoUse,
			FieldDelimiter: aws.String(" "),
		},
	}
}
