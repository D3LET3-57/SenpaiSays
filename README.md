# 🌸 SenpaiSays - Original Version

> A simple CLI tool to fetch inspirational anime quotes from your favorite characters

SenpaiSays is a command-line application built with Go and Cobra CLI framework that fetches random anime quotes from the AnimeChan API. This version represents the initial implementation with a straightforward approach to CLI development.

## ✨ Features

- 🎲 Get completely random anime quotes
- 🎯 Filter quotes by specific anime series
- 👤 Filter quotes by specific characters
- 📺 Browse quotes from your favorite shows
- 🗣️ Discover quotes from beloved characters

## 🚀 Installation

### Prerequisites

- Go 1.22.2 or higher
- Internet connection for API access

### Build from Source

```bash
# Clone the repository
git clone <repository-url>
cd SenpaiSays

# Download dependencies
go mod tidy

# Build the application
go build -o SenpaiSays

# Run the application
./SenpaiSays
```

## 📖 Usage

### Basic Commands

```bash
# Show help and welcome message
./SenpaiSays

# Get help for quote command
./SenpaiSays quote --help
```

### Quote Options

```bash
# Get a completely random quote
./SenpaiSays quote -r
./SenpaiSays quote --random

# Get random quote from specific anime
./SenpaiSays quote -a "Naruto"
./SenpaiSays quote --random-anime "One Piece"

# Get random quote from specific character
./SenpaiSays quote -c "Monkey D. Luffy"
./SenpaiSays quote --random-character "Natsu Dragneel"

# Get quote from specific anime (first available)
./SenpaiSays quote -A "Attack on Titan"
./SenpaiSays quote --anime "Death Note"

# Get quote from specific character (first available)
./SenpaiSays quote -C "Edward Elric"
./SenpaiSays quote --character "Ichigo Kurosaki"
```

## 🏗️ Project Structure

```
SenpaiSays/
├── cmd/
│   ├── quote.go    # Quote command implementation
│   └── root.go     # Root command and CLI setup
├── main.go         # Application entry point
├── go.mod          # Go module definition
├── go.sum          # Dependency checksums
└── README.md       # Project documentation
```

## 🔧 Technical Details

### Architecture

- **Framework**: Cobra CLI for command structure
- **API**: AnimeChan API (https://api.animechan.io/v1)
- **Language**: Go 1.22.2
- **HTTP Client**: Standard `net/http` package

### Code Characteristics

This original version follows a straightforward approach:

- Direct HTTP requests for each command flag
- Simple error handling with `log.Fatalf()`
- Immediate program termination on errors
- Hardcoded API endpoints
- Basic output formatting

### Dependencies

```go
require (
    github.com/spf13/cobra v1.9.1
    github.com/inconshreveable/mousetrap v1.1.0 // indirect
    github.com/spf13/pflag v1.0.6 // indirect
)
```

## 🎨 Output Examples

```
✨ Random Anime Quote ✨

"The only thing we're allowed to believe is that we won't regret the choice we made."
  — Levi Ackerman (from Attack on Titan)
```

## ⚠️ Known Limitations

- No timeout configuration for HTTP requests
- Program exits immediately on any error
- No input validation or sanitization
- Repetitive code for similar operations
- No graceful error recovery
- No offline functionality

## 🛠️ Development

### Adding New Features

1. Modify the appropriate command in `cmd/` directory
2. Update flag definitions in the `init()` function
3. Add new HTTP request logic in `generateQuote()`
4. Test with `go run main.go`

### Building for Distribution

```bash
# For current platform
go build -o SenpaiSays

# For different platforms
GOOS=windows GOARCH=amd64 go build -o SenpaiSays.exe
GOOS=linux GOARCH=amd64 go build -o SenpaiSays-linux
GOOS=darwin GOARCH=amd64 go build -o SenpaiSays-mac
```

## 🤝 Contributing

This is the original version preserved for reference. For active development, please check the improved version in the parent directory.

## 📄 License

This project is open source. Please check the LICENSE file for details.

## 🙏 Acknowledgments

- [AnimeChan API](https://animechan.io/) for providing the anime quotes
- [Cobra CLI](https://github.com/spf13/cobra) for the excellent CLI framework
- The anime community for inspiration

---
