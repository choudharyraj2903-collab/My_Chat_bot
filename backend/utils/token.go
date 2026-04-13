package utils 

import (
	"crypto/rand"
	"encoding/base64"
)

func GenerateToken(length int) (string, error) {
	bytes := make([]byte, length)
	_, err := rand.Read(bytes)

	if err != nil {
		return "", err
	}

	token := base64.URLEncoding.EncodeToString(bytes)
	return token, nil
}