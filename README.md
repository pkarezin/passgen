# passgen

A cryptographically secure password generator CLI tool written in Go.

## Overview

passgen generates strong, random passwords using Go's `crypto/rand` package for cryptographic security. Each generated password guarantees the inclusion of at least one character from each enabled character type, ensuring maximum password strength.

## Features

- **Cryptographically Secure**: Uses `crypto/rand` for all random number generation
- **Character Type Guarantees**: Ensures at least one character from each enabled type (uppercase, lowercase, digits, symbols)
- **Customizable Length**: Generate passwords from 1 to 256 characters
- **Flexible Character Sets**: Enable or disable uppercase, lowercase, digits, and special characters
- **Character Exclusions**: Exclude ambiguous or problematic characters (e.g., `0O1lI`)
- **Batch Generation**: Generate multiple passwords in a single command
- **Zero Dependencies**: Pure Go implementation with no external dependencies

## Installation

### From Source

```
git clone https://github.com/pkarezin/passgen.git
cd passgen
make install
```

### Using Go Install

```
go install github.com/pkarezin/passgen@latest
```

### Pre-built Binary

Download the latest release from the [releases page](https://github.com/pkarezin/passgen/releases).

## Usage

### Basic Examples

Generate a default 20-character password:
```
passgen
```

Generate a 32-character password:
```
passgen 32
```

Generate 5 passwords at once:
```
passgen 16 -n 5
```

### Advanced Options

Generate password without special characters:
```
passgen 16 --no-symbols
```

Generate password with only lowercase and digits:
```
passgen 12 -c -s
```

Exclude ambiguous characters (0, O, 1, l, I):
```
passgen 16 --exclude "0O1lI"
```

Exclude shell special characters:
```
passgen 20 -x '$`"\'
```

### Command-Line Options

```
Flags:
  -c, --no-capitalize    Exclude uppercase letters
  -d, --no-digits        Exclude digits
  -s, --no-symbols       Exclude special characters
  -n, --count int        Number of passwords to generate (default 1)
  -x, --exclude string   Characters to exclude from password
  -h, --help            Help for passgen
```

## Development

### Prerequisites

- Go 1.21 or higher
- Make (optional, for using Makefile)

### Building from Source

```
# Clone the repository
git clone https://github.com/pkarezin/passgen.git
cd passgen

# Build the binary
make build

# Or without Make
go build -o bin/passgen .
```

### Running Tests

```
# Run all tests
make test

# Run tests with coverage
make coverage

# Run benchmarks
make bench
```

### Code Quality

```
# Format code
make fmt

# Run go vet
make vet

# Run all checks (fmt, vet, test)
make check
```

## Project Structure

```
passgen/
├── cmd/
│   └── root.go          # CLI command definitions
├── pasgen/
│   ├── pasgen.go        # Core password generation logic
│   └── pasgen_test.go   # Unit tests
├── main.go              # Application entry point
├── Makefile             # Build automation
├── go.mod               # Go module definition
├── go.sum               # Dependency checksums
└── README.md            # This file
```

## Algorithm

passgen uses a two-step algorithm to guarantee character type inclusion:

1. **Guarantee Phase**: One character from each enabled character type is randomly selected
2. **Fill Phase**: Remaining positions are filled with random characters from the full charset
3. **Shuffle Phase**: All characters are shuffled using Fisher-Yates algorithm with `crypto/rand`

This ensures both character type diversity and position randomization while maintaining cryptographic security.

## Security

- All random number generation uses `crypto/rand`, which is cryptographically secure
- No predictable patterns in generated passwords
- Character positions are randomized using Fisher-Yates shuffle
- Suitable for generating passwords for production systems

## License

Copyright (c) 2025 pkarezin

This project is licensed under the BSD 3-Clause License. See LICENSE file for details.

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'pasgen: add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## Acknowledgments

Built with [Cobra](https://github.com/spf13/cobra) for CLI framework.
