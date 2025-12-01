/*
Copyright © 2025 pkarezin
All rights reserved.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are met:

1. Redistributions of source code must retain the above copyright notice,
   this list of conditions and the following disclaimer.

2. Redistributions in binary form must reproduce the above copyright notice,
   this list of conditions and the following disclaimer in the documentation
   and/or other materials provided with the distribution.

3. Neither the name of the copyright holder nor the names of its contributors
   may be used to endorse or promote products derived from this software
   without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS "AS IS"
AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT LIMITED TO, THE
IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR A PARTICULAR PURPOSE
ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT HOLDER OR CONTRIBUTORS BE
LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL, SPECIAL, EXEMPLARY, OR
CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT LIMITED TO, PROCUREMENT OF
SUBSTITUTE GOODS OR SERVICES; LOSS OF USE, DATA, OR PROFITS; OR BUSINESS
INTERRUPTION) HOWEVER CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN
CONTRACT, STRICT LIABILITY, OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE)
ARISING IN ANY WAY OUT OF THE USE OF THIS SOFTWARE, EVEN IF ADVISED OF THE
POSSIBILITY OF SUCH DAMAGE.
*/

package cmd

import (
	"fmt"
	"os"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/pkarezin/passgen/pasgen"
)

const (
	// defaultLength is the default password length if not specified
	defaultLength = 20
	// maxLength is the maximum reasonable password length
	maxLength = 256
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "passgen [length]",
	Short: "Generate cryptographically secure random passwords",
	Long: `passgen is a command-line tool for generating cryptographically secure random passwords.

By default, it generates a 20-character password containing uppercase letters,
lowercase letters, digits, and special characters. You can customize the password
by specifying length and character types to include or exclude.

Examples:
  # Generate default 20-character password
  passgen

  # Generate 32-character password
  passgen 32

  # Generate password without special characters
  passgen 16 --no-symbols

  # Generate password with only lowercase letters and digits
  passgen 12 -c -s

  # Generate 5 passwords at once
  passgen 16 -n 5

  # Exclude ambiguous characters (0, O, 1, l, I)
  passgen 16 --exclude "0O1lI"

  # Exclude shell special characters
  passgen 20 -x '$`,
	// Validate that at most one argument is provided
	Args: cobra.MaximumNArgs(1),
	// Use RunE instead of Run for proper error handling
	RunE: runPasswordGenerator,
}

// runPasswordGenerator is the main logic for password generation.
// It parses command-line arguments and flags, validates inputs,
// builds the character set, and generates the requested passwords.
func runPasswordGenerator(cmd *cobra.Command, args []string) error {
	// Parse password length from arguments or use default
	length, err := parseLength(args)
	if err != nil {
		return fmt.Errorf("invalid length: %w", err)
	}

	// Validate length is within reasonable bounds
	if length <= 0 {
		return fmt.Errorf("password length must be greater than 0")
	}
	if length > maxLength {
		return fmt.Errorf("password length must not exceed %d", maxLength)
	}

	// Get flag values
	noCap, _ := cmd.Flags().GetBool("no-capitalize")
	noDigits, _ := cmd.Flags().GetBool("no-digits")
	noSymbols, _ := cmd.Flags().GetBool("no-symbols")
	exclude, _ := cmd.Flags().GetString("exclude")
	count, _ := cmd.Flags().GetInt("count")

	// Validate count
	if count <= 0 {
		return fmt.Errorf("count must be greater than 0")
	}

	// Build password options
	passOpt := pasgen.PasswordOptions{
		Length:       length,
		UseCapital:   !noCap,
		UseLowercase: true,
		UseDigits:    !noDigits,
		UseSymbols:   !noSymbols,
	}

	// Validate that at least one character type is enabled
	requiredTypes := 0
	if passOpt.UseCapital {
		requiredTypes++
	}
	if passOpt.UseLowercase {
		requiredTypes++
	}
	if passOpt.UseDigits {
		requiredTypes++
	}
	if passOpt.UseSymbols {
		requiredTypes++
	}

	if requiredTypes == 0 {
		return fmt.Errorf("at least one character type must be enabled")
	}

	// Check that password length is sufficient for all required types
	if length < requiredTypes {
		return fmt.Errorf("password length (%d) is too short for %d required character types (minimum: %d)",
			length, requiredTypes, requiredTypes)
	}

	// Generate and print password(s)
	for i := 0; i < count; i++ {
		var password []byte
		var err error

		if exclude != "" {
			// Use the function with exclusions and guarantees
			password, err = pasgen.GeneratePasswordWithOptionsAndExclude(passOpt, exclude)
		} else {
			// Use the standard function with guarantees
			password, err = pasgen.GeneratePasswordWithOptions(passOpt)
		}

		if err != nil {
			return fmt.Errorf("failed to generate password: %w", err)
		}
		fmt.Println(string(password))
	}

	return nil
}

// parseLength extracts and validates the length from command arguments.
// If no length is provided, it returns the default length.
func parseLength(args []string) (int, error) {
	// If no arguments provided, use default length
	if len(args) == 0 {
		return defaultLength, nil
	}

	// Parse the first argument as integer
	length, err := strconv.Atoi(args[0])
	if err != nil {
		return 0, fmt.Errorf("length must be a valid integer: %s", args[0])
	}

	return length, nil
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	// Execute command and handle errors gracefully
	if err := rootCmd.Execute(); err != nil {
		// Error is already printed by Cobra, just exit with error code
		os.Exit(1)
	}
}

func init() {
	// Define flags for customizing password generation
	rootCmd.Flags().BoolP("no-capitalize", "c", false, "Exclude uppercase letters")
	rootCmd.Flags().BoolP("no-digits", "d", false, "Exclude digits")
	rootCmd.Flags().BoolP("no-symbols", "s", false, "Exclude special characters")
	rootCmd.Flags().IntP("count", "n", 1, "Number of passwords to generate")
	rootCmd.Flags().StringP("exclude", "x", "", "Characters to exclude from password (e.g., \"0O1lI\" for ambiguous chars)")
}
