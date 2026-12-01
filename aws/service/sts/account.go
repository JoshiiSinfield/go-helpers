package sts

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sts"
)

// GetAccountNumberFromSession returns the AWS account ID for the credentials in cfg.
func GetAccountNumberFromSession(ctx context.Context, cfg aws.Config) (string, error) {
	result, err := CreateSTSClient(cfg).GetCallerIdentity(ctx, &sts.GetCallerIdentityInput{})
	if err != nil {
		return "", fmt.Errorf("get caller identity: %w", err)
	}
	return aws.ToString(result.Account), nil
}
