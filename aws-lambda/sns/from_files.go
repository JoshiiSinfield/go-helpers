package sns

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/aws/aws-lambda-go/events"
)

// ReadSNSEventFromFile reads a JSON SNS event from disk. Intended for tests.
func ReadSNSEventFromFile(fileToLoad string) (events.SNSEvent, error) {
	var inputEvent events.SNSEvent

	file, err := os.ReadFile(fileToLoad)
	if err != nil {
		return inputEvent, fmt.Errorf("read %s: %w", fileToLoad, err)
	}
	if err := json.Unmarshal(file, &inputEvent); err != nil {
		return inputEvent, fmt.Errorf("unmarshal SNS event from %s: %w", fileToLoad, err)
	}
	return inputEvent, nil
}
