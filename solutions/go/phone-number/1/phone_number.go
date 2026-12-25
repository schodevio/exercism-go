package phonenumber

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

func Number(phoneNumber string) (string, error) {
	raw := regexp.MustCompile(`\D`).ReplaceAllString(phoneNumber, "")
	valid := regexp.MustCompile(`^(?:1)?[2-9]\d{2}[2-9]\d{6}$`).MatchString(raw)

	if !valid {
		return "", errors.New("Invalid number")
	}
	
	return strings.TrimPrefix(raw, "1"), nil
}

func AreaCode(phoneNumber string) (string, error) {
	number, err := Number(phoneNumber)

	if err != nil {
		return "", err
	}
	
	return number[:3], nil
}

func Format(phoneNumber string) (string, error) {
	number, err := Number(phoneNumber)

	if err != nil {
		return "", err
	}

	return fmt.Sprintf("(%s) %s-%s", number[:3], number[3:6], number[6:]), nil
}
