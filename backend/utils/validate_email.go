package utils 

import (
	"errors"
	"strings"
	"net/mail"
)

func ValidateIITKEmail(email string) (string, error) {

	email = strings.TrimSpace(email)
	_,err := mail.ParseAddress(email)
	if err != nil {
		return "", errors.New("Invalid email format")
	}

	email = strings.ToLower(email)

	if !strings.HasSuffix(email, "@iitk.ac.in") {
		return "", errors.New("Email must be an IITK email")
	}

	return email,nil

}
