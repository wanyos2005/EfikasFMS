package auth

import (
	"errors"
	"regexp"
	"unicode"

	"golang.org/x/crypto/bcrypt"
)

// HashPassword hashes a plaintext password with bcrypt at the given cost.
func HashPassword(password string, cost int) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), cost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// CheckPassword reports whether plaintext matches the bcrypt hash.
func CheckPassword(hash, plaintext string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plaintext)) == nil
}

// HashPIN hashes a numeric PIN using bcrypt.
func HashPIN(pin string, cost int) (string, error) {
	return HashPassword(pin, cost)
}

// CheckPIN reports whether the plaintext PIN matches the bcrypt hash.
func CheckPIN(hash, pin string) bool {
	return CheckPassword(hash, pin)
}

// ValidatePassword enforces the strong password policy for manager-level accounts.
// Rules: minimum 8 characters, at least one uppercase letter, one lowercase
// letter, one digit, and one special character.
func ValidatePassword(password string) error {
	if len(password) < 8 {
		return errors.New("password must be at least 8 characters")
	}
	var hasUpper, hasLower, hasDigit, hasSpecial bool
	for _, c := range password {
		switch {
		case unicode.IsUpper(c):
			hasUpper = true
		case unicode.IsLower(c):
			hasLower = true
		case unicode.IsDigit(c):
			hasDigit = true
		case unicode.IsPunct(c) || unicode.IsSymbol(c):
			hasSpecial = true
		}
	}
	if !hasUpper {
		return errors.New("password must contain at least one uppercase letter")
	}
	if !hasLower {
		return errors.New("password must contain at least one lowercase letter")
	}
	if !hasDigit {
		return errors.New("password must contain at least one digit")
	}
	if !hasSpecial {
		return errors.New("password must contain at least one special character")
	}
	return nil
}

// ValidatePIN ensures the PIN is 4–6 digits only.
func ValidatePIN(pin string) error {
	if len(pin) < 4 || len(pin) > 6 {
		return errors.New("PIN must be 4–6 digits")
	}
	matched, _ := regexp.MatchString(`^\d+$`, pin)
	if !matched {
		return errors.New("PIN must contain digits only")
	}
	return nil
}
