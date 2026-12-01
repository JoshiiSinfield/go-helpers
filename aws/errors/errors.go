package errors

import (
	stderrors "errors"
	"log"

	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"
)

// ErrorCode returns the AWS API error code for err (e.g. "NoSuchKey"),
// unwrapping as needed. ok is false when err is not an AWS API error.
func ErrorCode(err error) (code string, ok bool) {
	var apiErr smithy.APIError
	if stderrors.As(err, &apiErr) {
		return apiErr.ErrorCode(), true
	}
	return "", false
}

// CastAWSError logs err, prefixing well-known S3 error codes.
func CastAWSError(err error) {
	if err == nil {
		return
	}

	var noSuchKey *types.NoSuchKey
	var notInActiveTier *types.ObjectNotInActiveTierError

	switch {
	case stderrors.As(err, &notInActiveTier):
		log.Println(notInActiveTier.ErrorCode(), err.Error())
	case stderrors.As(err, &noSuchKey):
		log.Println(noSuchKey.ErrorCode(), err.Error())
	default:
		log.Println(err.Error())
	}
}
