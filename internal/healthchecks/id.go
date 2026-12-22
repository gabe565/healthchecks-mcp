package healthchecks

import (
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/google/uuid"
)

const (
	uuidLen      = 36
	uniqueKeyLen = 40
)

var (
	ErrInvalidUUID    = errors.New("check must be a UUID")
	ErrInvalidCheckID = errors.New("check must be a UUID or unique_key")
)

func isUUID(id string) bool {
	return len(id) == uuidLen && uuid.Validate(id) == nil
}

// validateUUID rejects anything that isn't a UUID, since ids are used to build request paths.
func validateUUID(id string) error {
	if !isUUID(id) {
		return fmt.Errorf("%w: %q", ErrInvalidUUID, id)
	}
	return nil
}

// validateCheckID accepts a UUID, or the unique_key that read-only API keys return instead.
func validateCheckID(id string) error {
	if isUUID(id) {
		return nil
	}
	if len(id) == uniqueKeyLen {
		if _, err := hex.DecodeString(id); err == nil {
			return nil
		}
	}
	return fmt.Errorf("%w: %q", ErrInvalidCheckID, id)
}
