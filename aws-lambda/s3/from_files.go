package s3

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/aws/aws-lambda-go/events"
)

// ReadS3EventFromFile reads a JSON S3 event from disk. Intended for tests.
func ReadS3EventFromFile(fileToLoad string) (events.S3Event, error) {
	var inputEvent events.S3Event

	file, err := os.ReadFile(fileToLoad)
	if err != nil {
		return inputEvent, fmt.Errorf("read %s: %w", fileToLoad, err)
	}
	if err := json.Unmarshal(file, &inputEvent); err != nil {
		return inputEvent, fmt.Errorf("unmarshal S3 event from %s: %w", fileToLoad, err)
	}
	return inputEvent, nil
}
