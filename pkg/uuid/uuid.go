package uuid

import (
	"github.com/google/uuid"
)

func New() (string, error) {
	uid, err := uuid.NewUUID()
	if err != nil {
		return "", err
	}
	return uid.String(), err
}
