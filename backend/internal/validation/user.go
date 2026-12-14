package validation

import (
	"fmt"
	"net/mail"
	"strings"
	"unicode/utf8"
)

const (
	UsernameMin = 3
	UsernameMax = 32
	PasswordMin = 12
	PasswordMax = 128
)

func Username(value string) error {
	if len(value) < UsernameMin || len(value) > UsernameMax {
		return fmt.Errorf("username must be between %d and %d characters", UsernameMin, UsernameMax)
	}
	for _, char := range value {
		if !(char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z' || char >= '0' && char <= '9' || char == '_') {
			return fmt.Errorf("username may contain only letters, numbers, and underscore")
		}
	}
	return nil
}

func Email(value string) (string, error) {
	normalized := strings.ToLower(value)
	if len(normalized) == 0 || len(normalized) > 254 || strings.TrimSpace(value) != value || !utf8.ValidString(value) {
		return "", fmt.Errorf("email must be a valid email address")
	}
	parsed, err := mail.ParseAddress(value)
	if err != nil || parsed.Address != value || !strings.Contains(value, "@") {
		return "", fmt.Errorf("email must be a valid email address")
	}
	return normalized, nil
}

func Password(value string) error {
	if !utf8.ValidString(value) || len(value) < PasswordMin || len(value) > PasswordMax {
		return fmt.Errorf("password must be between %d and %d bytes", PasswordMin, PasswordMax)
	}
	return nil
}
