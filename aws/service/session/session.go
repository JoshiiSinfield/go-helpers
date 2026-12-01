// Package session builds aws.Config values. SDK v2 has no session type;
// aws.Config is passed to each service client's NewFromConfig instead.
package session

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
)

// CreateSessionFromProfile loads config using the named shared-config profile
// and region.
func CreateSessionFromProfile(ctx context.Context, profileName, region string) (aws.Config, error) {
	cfg, err := config.LoadDefaultConfig(ctx,
		config.WithSharedConfigProfile(profileName),
		config.WithRegion(region),
	)
	if err != nil {
		return aws.Config{}, fmt.Errorf("load AWS config for profile %q: %w", profileName, err)
	}
	return cfg, nil
}

// CreateSimpleSession loads the default credential chain with the given region.
func CreateSimpleSession(ctx context.Context, region string) (aws.Config, error) {
	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(region))
	if err != nil {
		return aws.Config{}, fmt.Errorf("load AWS config: %w", err)
	}
	return cfg, nil
}
