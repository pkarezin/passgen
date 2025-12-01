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
	// ErrLengthTooShort is returned when password length is too short for required character types
	ErrLengthTooShort = errors.New("password length is too short for required character types")
)

// randomInt returns a cryptographically secure random integer in the range [0, max).
func randomInt(max int) (int, error) {
	if max <= 0 {
		return 0, errors.New("max must be greater than 0")
	}

	n, err := rand.Int(rand.Reader, big.NewInt(int64(max)))
	if err != nil {
		return 0, err
	}
	return int(n.Int64()), nil
}

// randomSymbol returns a cryptographically secure random character from the provided string.
// It uses crypto/rand for secure random number generation.
func randomSymbol(symbols string) (byte, error) {
	if len(symbols) == 0 {
		return 0, ErrEmptyCharset
	}

	index, err := randomInt(len(symbols))
	if err != nil {
		return 0, err
	}
	return symbols[index], nil
}

// shuffleBytes performs a Fisher-Yates shuffle on a byte slice using crypto/rand.
// This ensures the password characters are randomly distributed.
func shuffleBytes(data []byte) error {
	for i := len(data) - 1; i > 0; i-- {
		j, err := randomInt(i + 1)
		if err != nil {
			return err
		}
		data[i], data[j] = data[j], data[i]
	}
	return nil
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

// countRequiredTypes returns the number of character types that are required.
func (opts PasswordOptions) countRequiredTypes() int {
	count := 0
	if opts.UseCapital {
		count++
	}
	if opts.UseLowercase {
		count++
	}
	if opts.UseDigits {
		count++
	}
	if opts.UseSymbols {
		count++
	}
	return count
}

// GeneratePasswordWithOptions creates a password based on the provided options.
// At least one character type must be enabled.
// This function GUARANTEES that at least one character from each enabled type
// will be present in the generated password [web:44][web:45][web:48].
func GeneratePasswordWithOptions(opts PasswordOptions) ([]byte, error) {
	if opts.Length <= 0 {
		return nil, ErrInvalidLength
	}

	// Count how many character types are required
	requiredTypes := opts.countRequiredTypes()
	if requiredTypes == 0 {
		return nil, ErrEmptyCharset
	}

	// Validate that password length is sufficient for all required types
	if opts.Length < requiredTypes {
		return nil, ErrLengthTooShort
	}

	// Build the full charset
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

	// Create password slice
	password := make([]byte, opts.Length)
	position := 0

	// Step 1: Guarantee at least one character from each required type
	if opts.UseCapital {
		char, err := randomSymbol(capitalLetters)
		if err != nil {
			return nil, err
		}
		password[position] = char
		position++
	}

	if opts.UseLowercase {
		char, err := randomSymbol(letters)
		if err != nil {
			return nil, err
		}
		password[position] = char
		position++
	}

	if opts.UseDigits {
		char, err := randomSymbol(digits)
		if err != nil {
			return nil, err
		}
		password[position] = char
		position++
	}

	if opts.UseSymbols {
		char, err := randomSymbol(symbols)
		if err != nil {
			return nil, err
		}
		password[position] = char
		position++
	}

	// Step 2: Fill remaining positions with random characters from full charset
	for i := position; i < opts.Length; i++ {
		char, err := randomSymbol(charset)
		if err != nil {
			return nil, err
		}
		password[i] = char
	}

	// Step 3: Shuffle the password to randomize position of guaranteed characters
	if err := shuffleBytes(password); err != nil {
		return nil, err
	}

	return password, nil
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

// GeneratePasswordWithOptionsAndExclude creates a password with guaranteed character types
// and excluded characters. This combines the functionality of GeneratePasswordWithOptions
// and character exclusion in a single function [web:45][web:47].
func GeneratePasswordWithOptionsAndExclude(opts PasswordOptions, exclude string) ([]byte, error) {
	if opts.Length <= 0 {
		return nil, ErrInvalidLength
	}

	// Count required types
	requiredTypes := opts.countRequiredTypes()
	if requiredTypes == 0 {
		return nil, ErrEmptyCharset
	}

	// Validate password length
	if opts.Length < requiredTypes {
		return nil, ErrLengthTooShort
	}

	// Build individual charsets with exclusions
	buildFiltered := func(charset string) string {
		if exclude == "" {
			return charset
		}
		return strings.Map(func(r rune) rune {
			if strings.ContainsRune(exclude, r) {
				return -1
			}
			return r
		}, charset)
	}

	var capitalFiltered, lettersFiltered, digitsFiltered, symbolsFiltered string
	var fullCharset strings.Builder

	if opts.UseCapital {
		capitalFiltered = buildFiltered(capitalLetters)
		if len(capitalFiltered) == 0 {
			return nil, errors.New("all capital letters are excluded")
		}
		fullCharset.WriteString(capitalFiltered)
	}

	if opts.UseLowercase {
		lettersFiltered = buildFiltered(letters)
		if len(lettersFiltered) == 0 {
			return nil, errors.New("all lowercase letters are excluded")
		}
		fullCharset.WriteString(lettersFiltered)
	}

	if opts.UseDigits {
		digitsFiltered = buildFiltered(digits)
		if len(digitsFiltered) == 0 {
			return nil, errors.New("all digits are excluded")
		}
		fullCharset.WriteString(digitsFiltered)
	}

	if opts.UseSymbols {
		symbolsFiltered = buildFiltered(symbols)
		if len(symbolsFiltered) == 0 {
			return nil, errors.New("all symbols are excluded")
		}
		fullCharset.WriteString(symbolsFiltered)
	}

	charset := fullCharset.String()
	if len(charset) == 0 {
		return nil, ErrEmptyCharset
	}

	// Create password
	password := make([]byte, opts.Length)
	position := 0

	// Guarantee one character from each type
	if opts.UseCapital {
		char, err := randomSymbol(capitalFiltered)
		if err != nil {
			return nil, err
		}
		password[position] = char
		position++
	}

	if opts.UseLowercase {
		char, err := randomSymbol(lettersFiltered)
		if err != nil {
			return nil, err
		}
		password[position] = char
		position++
	}

	if opts.UseDigits {
		char, err := randomSymbol(digitsFiltered)
		if err != nil {
			return nil, err
		}
		password[position] = char
		position++
	}

	if opts.UseSymbols {
		char, err := randomSymbol(symbolsFiltered)
		if err != nil {
			return nil, err
		}
		password[position] = char
		position++
	}

	// Fill remaining positions
	for i := position; i < opts.Length; i++ {
		char, err := randomSymbol(charset)
		if err != nil {
			return nil, err
		}
		password[i] = char
	}

	// Shuffle to randomize positions
	if err := shuffleBytes(password); err != nil {
		return nil, err
	}

	return password, nil
}
