// Package pasgen provides functionality for generating cryptographically secure random passwords.
package pasgen

import (
	"crypto/rand"
	"errors"
	"math/big"
	"strings"
)

const (
	// capitalLetters contains all uppercase ASCII letters
	capitalLetters = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	// letters contains all lowercase ASCII letters
	letters = "abcdefghijklmnopqrstuvwxyz"
	// digits contains all numeric digits
	digits = "0123456789"
	// symbols contains special characters commonly allowed in passwords
	symbols = "!@#$%^&*()-_=+[]{}|;:,.<>/?`~"
	// all combines all character sets for maximum entropy
	all = capitalLetters + letters + digits + symbols
)

var (
	// ErrInvalidLength is returned when password length is invalid
	ErrInvalidLength = errors.New("password length must be greater than 0")
	// ErrEmptyCharset is returned when character set is empty
	ErrEmptyCharset = errors.New("character set cannot be empty")
)

// randomSymbol returns a cryptographically secure random character from the provided string.
// It uses crypto/rand for secure random number generation.
func randomSymbol(symbols string) (byte, error) {
	if len(symbols) == 0 {
		return 0, ErrEmptyCharset
	}

	max, err := rand.Int(rand.Reader, big.NewInt(int64(len(symbols))))
	if err != nil {
		return 0, err
	}
	return symbols[max.Int64()], nil
}

// GeneratePassword creates a cryptographically secure random password of the specified length.
// The password contains a mix of uppercase letters, lowercase letters, digits, and special characters.
// Returns an error if length is invalid or random generation fails.
func GeneratePassword(length int) ([]byte, error) {
	if length <= 0 {
		return nil, ErrInvalidLength
	}

	password := make([]byte, length)
	for i := range password {
		char, err := randomSymbol(all)
		if err != nil {
			return nil, err
		}
		password[i] = char
	}
	return password, nil
}

// GeneratePasswordWithCharset creates a password using a custom character set.
// This allows fine-grained control over which characters can appear in the password.
func GeneratePasswordWithCharset(length int, charset string) ([]byte, error) {
	if length <= 0 {
		return nil, ErrInvalidLength
	}
	if len(charset) == 0 {
		return nil, ErrEmptyCharset
	}

	password := make([]byte, length)
	for i := range password {
		char, err := randomSymbol(charset)
		if err != nil {
			return nil, err
		}
		password[i] = char
	}
	return password, nil
}

// PasswordOptions defines configuration for password generation
type PasswordOptions struct {
	Length       int
	UseCapital   bool
	UseLowercase bool
	UseDigits    bool
	UseSymbols   bool
}

// GeneratePasswordWithOptions creates a password based on the provided options.
// At least one character type must be enabled.
func GeneratePasswordWithOptions(opts PasswordOptions) ([]byte, error) {
	if opts.Length <= 0 {
		return nil, ErrInvalidLength
	}

	charset := ""
	if opts.UseCapital {
		charset += capitalLetters
	}
	if opts.UseLowercase {
		charset += letters
	}
	if opts.UseDigits {
		charset += digits
	}
	if opts.UseSymbols {
		charset += symbols
	}

	if len(charset) == 0 {
		return nil, ErrEmptyCharset
	}

	return GeneratePasswordWithCharset(opts.Length, charset)
}

// buildCharset constructs a character set string based on password options.
// This is an internal helper function used by GenerateCharsetWithOptions.
func buildCharset(opts PasswordOptions) string {
	var builder strings.Builder

	if opts.UseCapital {
		builder.WriteString(capitalLetters)
	}
	if opts.UseLowercase {
		builder.WriteString(letters)
	}
	if opts.UseDigits {
		builder.WriteString(digits)
	}
	if opts.UseSymbols {
		builder.WriteString(symbols)
	}

	return builder.String()
}

// GenerateCharsetWithOptions creates a character set based on the provided options
// and excludes specified characters. This allows fine-grained control over which
// characters can appear in the password generation process.
//
// The exclude parameter is a string containing all characters that should be removed
// from the resulting charset. This is useful for avoiding ambiguous characters like
// '0', 'O', 'l', '1', or for excluding characters that might cause issues in certain
// contexts (e.g., shell special characters).
//
// Returns an error if the resulting charset would be empty after exclusions.
func GenerateCharsetWithOptions(opts PasswordOptions, exclude string) (string, error) {
	// Build the initial charset based on options
	charset := buildCharset(opts)

	if len(charset) == 0 {
		return "", ErrEmptyCharset
	}

	// If no characters to exclude, return charset as-is
	if exclude == "" {
		return charset, nil
	}

	// Use strings.Map for efficient character filtering
	filtered := strings.Map(func(r rune) rune {
		if strings.ContainsRune(exclude, r) {
			return -1 // Remove this character
		}
		return r // Keep this character
	}, charset)

	// Validate that we still have characters left
	if len(filtered) == 0 {
		return "", ErrEmptyCharset
	}

	return filtered, nil
}
