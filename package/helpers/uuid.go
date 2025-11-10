package helpers

import "github.com/google/uuid"

func GenerateUUIDbyText(text string) uuid.UUID {
	return uuid.NewSHA1(uuid.NameSpaceURL, []byte(text))
}
