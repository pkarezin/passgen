package pasgen

import (
	"strings"
	"testing"
)

func TestGenerateCharsetWithOptions(t *testing.T) {
	tests := []struct {
		name    string
		opts    PasswordOptions
		exclude string
		want    string
		wantErr bool
	}{
		{
			name: "all options no exclusions",
			opts: PasswordOptions{
				Length:       10,
				UseCapital:   true,
				UseLowercase: true,
				UseDigits:    true,
				UseSymbols:   true,
			},
			exclude: "",
			want:    all,
			wantErr: false,
		},
		{
			name: "exclude ambiguous characters",
			opts: PasswordOptions{
				Length:       10,
				UseCapital:   true,
				UseLowercase: true,
				UseDigits:    true,
				UseSymbols:   false,
			},
			exclude: "0O1lI",
			wantErr: false,
		},
		{
			name: "only lowercase with exclusions",
			opts: PasswordOptions{
				Length:       10,
				UseLowercase: true,
			},
			exclude: "aeiou",
			wantErr: false,
		},
		{
			name: "exclude all characters",
			opts: PasswordOptions{
				Length:    10,
				UseDigits: true,
			},
			exclude: digits,
			wantErr: true,
		},
		{
			name: "no character types enabled",
			opts: PasswordOptions{
				Length: 10,
			},
			exclude: "",
			wantErr: true,
		},
		{
			name: "exclude special shell characters",
			opts: PasswordOptions{
				Length:       10,
				UseCapital:   true,
				UseLowercase: true,
				UseDigits:    true,
				UseSymbols:   true,
			},
			exclude: "$`\\\"'",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := GenerateCharsetWithOptions(tt.opts, tt.exclude)
			if (err != nil) != tt.wantErr {
				t.Errorf("GenerateCharsetWithOptions() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				// Verify no excluded characters are present
				for _, ch := range tt.exclude {
					if strings.ContainsRune(got, ch) {
						t.Errorf("charset contains excluded character: %c", ch)
					}
				}

				// Verify charset is not empty
				if len(got) == 0 {
					t.Error("charset is empty but no error was returned")
				}

				// If we have a specific expected result, check it
				if tt.want != "" && got != tt.want {
					t.Errorf("GenerateCharsetWithOptions() = %v, want %v", got, tt.want)
				}
			}
		})
	}
}

func TestGenerateCharsetWithOptionsVerifyCharacterTypes(t *testing.T) {
	opts := PasswordOptions{
		Length:       10,
		UseCapital:   true,
		UseLowercase: true,
		UseDigits:    true,
		UseSymbols:   false,
	}

	charset, err := GenerateCharsetWithOptions(opts, "")
	if err != nil {
		t.Fatalf("GenerateCharsetWithOptions() error = %v", err)
	}

	// Verify capitals are present
	hasCapital := false
	for _, ch := range capitalLetters {
		if strings.ContainsRune(charset, rune(ch)) {
			hasCapital = true
			break
		}
	}
	if !hasCapital {
		t.Error("charset missing capital letters")
	}

	// Verify lowercase are present
	hasLowercase := false
	for _, ch := range letters {
		if strings.ContainsRune(charset, rune(ch)) {
			hasLowercase = true
			break
		}
	}
	if !hasLowercase {
		t.Error("charset missing lowercase letters")
	}

	// Verify digits are present
	hasDigit := false
	for _, ch := range digits {
		if strings.ContainsRune(charset, rune(ch)) {
			hasDigit = true
			break
		}
	}
	if !hasDigit {
		t.Error("charset missing digits")
	}

	// Verify symbols are NOT present
	for _, ch := range symbols {
		if strings.ContainsRune(charset, rune(ch)) {
			t.Errorf("charset contains symbol %c but UseSymbols is false", ch)
		}
	}
}

func TestGeneratePasswordWithExcludedChars(t *testing.T) {
	// Integration test: generate password with exclusions
	opts := PasswordOptions{
		Length:       20,
		UseCapital:   true,
		UseLowercase: true,
		UseDigits:    true,
		UseSymbols:   false,
	}
	exclude := "0O1lI" // Ambiguous characters

	charset, err := GenerateCharsetWithOptions(opts, exclude)
	if err != nil {
		t.Fatalf("GenerateCharsetWithOptions() error = %v", err)
	}

	// Generate multiple passwords and verify none contain excluded characters
	for i := 0; i < 100; i++ {
		password, err := GeneratePasswordWithCharset(opts.Length, charset)
		if err != nil {
			t.Fatalf("GeneratePasswordWithCharset() error = %v", err)
		}

		for _, ch := range password {
			if strings.ContainsRune(exclude, rune(ch)) {
				t.Errorf("Password contains excluded character: %c in password: %s", ch, string(password))
			}
		}
	}
}

func TestBuildCharset(t *testing.T) {
	tests := []struct {
		name string
		opts PasswordOptions
		want string
	}{
		{
			name: "all types",
			opts: PasswordOptions{
				UseCapital:   true,
				UseLowercase: true,
				UseDigits:    true,
				UseSymbols:   true,
			},
			want: all,
		},
		{
			name: "only capitals",
			opts: PasswordOptions{
				UseCapital: true,
			},
			want: capitalLetters,
		},
		{
			name: "letters and digits",
			opts: PasswordOptions{
				UseCapital:   true,
				UseLowercase: true,
				UseDigits:    true,
			},
			want: capitalLetters + letters + digits,
		},
		{
			name: "nothing",
			opts: PasswordOptions{},
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := buildCharset(tt.opts)
			if got != tt.want {
				t.Errorf("buildCharset() = %v, want %v", got, tt.want)
			}
		})
	}
}

// Benchmark for charset generation
func BenchmarkGenerateCharsetWithOptions(b *testing.B) {
	opts := PasswordOptions{
		Length:       16,
		UseCapital:   true,
		UseLowercase: true,
		UseDigits:    true,
		UseSymbols:   true,
	}
	exclude := "0O1lI"

	for i := 0; i < b.N; i++ {
		_, _ = GenerateCharsetWithOptions(opts, exclude)
	}
}

func TestGeneratePasswordWithOptionsGuarantee(t *testing.T) {
	tests := []struct {
		name string
		opts PasswordOptions
	}{
		{
			name: "all types enabled",
			opts: PasswordOptions{
				Length:       16,
				UseCapital:   true,
				UseLowercase: true,
				UseDigits:    true,
				UseSymbols:   true,
			},
		},
		{
			name: "only capitals and lowercase",
			opts: PasswordOptions{
				Length:       10,
				UseCapital:   true,
				UseLowercase: true,
			},
		},
		{
			name: "only digits and symbols",
			opts: PasswordOptions{
				Length:     8,
				UseDigits:  true,
				UseSymbols: true,
			},
		},
		{
			name: "minimum length for all types",
			opts: PasswordOptions{
				Length:       4,
				UseCapital:   true,
				UseLowercase: true,
				UseDigits:    true,
				UseSymbols:   true,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Generate multiple passwords to test consistency
			for i := 0; i < 50; i++ {
				password, err := GeneratePasswordWithOptions(tt.opts)
				if err != nil {
					t.Fatalf("GeneratePasswordWithOptions() error = %v", err)
				}

				if len(password) != tt.opts.Length {
					t.Errorf("Password length = %d, want %d", len(password), tt.opts.Length)
				}

				// Verify each required type is present
				if tt.opts.UseCapital {
					if !containsAnyChar(password, capitalLetters) {
						t.Errorf("Password missing capital letter: %s", string(password))
					}
				}

				if tt.opts.UseLowercase {
					if !containsAnyChar(password, letters) {
						t.Errorf("Password missing lowercase letter: %s", string(password))
					}
				}

				if tt.opts.UseDigits {
					if !containsAnyChar(password, digits) {
						t.Errorf("Password missing digit: %s", string(password))
					}
				}

				if tt.opts.UseSymbols {
					if !containsAnyChar(password, symbols) {
						t.Errorf("Password missing symbol: %s", string(password))
					}
				}
			}
		})
	}
}

func TestGeneratePasswordWithOptionsAndExclude(t *testing.T) {
	tests := []struct {
		name    string
		opts    PasswordOptions
		exclude string
		wantErr bool
	}{
		{
			name: "exclude ambiguous characters",
			opts: PasswordOptions{
				Length:       16,
				UseCapital:   true,
				UseLowercase: true,
				UseDigits:    true,
				UseSymbols:   false,
			},
			exclude: "0O1lI",
			wantErr: false,
		},
		{
			name: "exclude all digits",
			opts: PasswordOptions{
				Length:    10,
				UseDigits: true,
			},
			exclude: digits,
			wantErr: true,
		},
		{
			name: "no exclusions",
			opts: PasswordOptions{
				Length:       12,
				UseCapital:   true,
				UseLowercase: true,
				UseDigits:    true,
			},
			exclude: "",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			password, err := GeneratePasswordWithOptionsAndExclude(tt.opts, tt.exclude)
			if (err != nil) != tt.wantErr {
				t.Errorf("GeneratePasswordWithOptionsAndExclude() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				// Verify no excluded characters
				for _, ch := range password {
					if strings.ContainsRune(tt.exclude, rune(ch)) {
						t.Errorf("Password contains excluded character: %c", ch)
					}
				}

				// Verify all required types are present
				if tt.opts.UseCapital {
					filtered := strings.Map(func(r rune) rune {
						if strings.ContainsRune(tt.exclude, r) {
							return -1
						}
						return r
					}, capitalLetters)
					if !containsAnyChar(password, filtered) {
						t.Errorf("Password missing capital letter: %s", string(password))
					}
				}

				if tt.opts.UseLowercase {
					filtered := strings.Map(func(r rune) rune {
						if strings.ContainsRune(tt.exclude, r) {
							return -1
						}
						return r
					}, letters)
					if !containsAnyChar(password, filtered) {
						t.Errorf("Password missing lowercase letter: %s", string(password))
					}
				}

				if tt.opts.UseDigits {
					filtered := strings.Map(func(r rune) rune {
						if strings.ContainsRune(tt.exclude, r) {
							return -1
						}
						return r
					}, digits)
					if !containsAnyChar(password, filtered) {
						t.Errorf("Password missing digit: %s", string(password))
					}
				}
			}
		})
	}
}

func TestGeneratePasswordWithOptionsTooShort(t *testing.T) {
	// Test that error is returned when length is less than required types
	opts := PasswordOptions{
		Length:       2, // Only 2 characters
		UseCapital:   true,
		UseLowercase: true,
		UseDigits:    true,
		UseSymbols:   true, // But 4 types required
	}

	_, err := GeneratePasswordWithOptions(opts)
	if err != ErrLengthTooShort {
		t.Errorf("Expected ErrLengthTooShort, got %v", err)
	}
}

func TestShuffleBytes(t *testing.T) {
	// Test that shuffleBytes actually changes the order
	original := []byte("ABCDEFGHIJKLMNOPQRSTUVWXYZ")
	data := make([]byte, len(original))
	copy(data, original)

	err := shuffleBytes(data)
	if err != nil {
		t.Fatalf("shuffleBytes() error = %v", err)
	}

	// Check that all characters are still present
	if len(data) != len(original) {
		t.Errorf("Length changed after shuffle")
	}

	// Statistical test: shuffle multiple times, at least one should be different
	isDifferent := string(data) != string(original)
	if !isDifferent {
		// Try a few more times (very unlikely to be the same)
		for i := 0; i < 10; i++ {
			copy(data, original)
			shuffleBytes(data)
			if string(data) != string(original) {
				isDifferent = true
				break
			}
		}
	}

	if !isDifferent {
		t.Error("Shuffle did not change order (statistically very unlikely)")
	}
}

// Helper function to check if password contains any character from a charset
func containsAnyChar(password []byte, charset string) bool {
	for _, ch := range password {
		if strings.ContainsRune(charset, rune(ch)) {
			return true
		}
	}
	return false
}

func BenchmarkGeneratePasswordWithOptionsGuaranteed(b *testing.B) {
	opts := PasswordOptions{
		Length:       16,
		UseCapital:   true,
		UseLowercase: true,
		UseDigits:    true,
		UseSymbols:   true,
	}

	for i := 0; i < b.N; i++ {
		_, _ = GeneratePasswordWithOptions(opts)
	}
}

func BenchmarkRandomSymbol(b *testing.B) {
	charset := "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"
	for i := 0; i < b.N; i++ {
		_, _ = randomSymbol(charset)
	}
}
