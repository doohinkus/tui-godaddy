# TUI GoDaddy CNAME Manager

A Terminal User Interface (TUI) application for managing GoDaddy CNAME DNS records, built with BubbleTea and GoDaddy API.

## Quick Start

**Option A — Download a pre-built binary (no Go required):**
1. Go to the [Releases page](https://github.com/doohinkus/tui-godaddy/releases)
2. Download the archive for your OS/arch
3. Extract and run `./tui-godaddy-cname`
4. Enter your GoDaddy API credentials when prompted

**Option B — Build from source:**
```bash
git clone https://github.com/doohinkus/tui-godaddy.git
cd tui-godaddy-cname
cp .env.example .env   # fill in your credentials
go run ./cmd/app
```

## Features

- List all domains in your GoDaddy account
- View CNAME records for any domain
- Add new CNAME records
- Edit existing CNAME records
- Delete CNAME records with confirmation
- Clean, intuitive interface with BubbleTea

## Prerequisites

- **Binary users**: No dependencies required (download and run)
- **Source builders**: Go 1.25.0 or higher
- A GoDaddy API Key and Secret (with DNS API access)

## Setup

### Credentials

You can provide your GoDaddy API credentials in two ways:

1. **Environment / .env file** — Create a `.env` file in the same directory:
   ```
   GODADDY_API_KEY=your_key
   GODADDY_API_SECRET=your_secret
   ```
2. **In-app prompt** — If no credentials are found, the app will show a
   form asking for your API Key and Secret on first launch.

## Getting API Credentials

1. Log in to your GoDaddy account
2. Go to https://developer.godaddy.com/getstarted
3. Create a new API key (OTE for testing, Production for live)
4. Copy the Key and Secret to your `.env` file

The API Base URL defaults to `https://api.godaddy.com` (Production).
To use the OTE (test) environment, set `GODADDY_BASE_URL=https://api.ote-godaddy.com` in your `.env` file.

**Note**: DNS API access requires either:
- 1 or more domains in your account, OR
- An active Discount Domain Club – Domain Pro Plan

## Downloading

Pre-built binaries for Linux, macOS, and Windows (amd64 + arm64) are
available on the [Releases page](https://github.com/doohinkus/tui-godaddy/releases).
No Go installation required.

## Building from Source

```bash
git clone https://github.com/doohinkus/tui-godaddy.git
cd tui-godaddy-cname

# Build
go build -o tui-godaddy-cname ./cmd/app

# Run
./tui-godaddy-cname

# Or run directly without building
go run ./cmd/app
```

## Usage

### Domain Selection Screen
- `↑/↓` or `k/j`: Navigate through domains
- `enter`: Select domain and view CNAME records
- `q`: Quit application

### Record List Screen
- `a` or `n`: Add new CNAME record
- `e`: Edit selected CNAME record
- `d` or `delete`: Delete selected CNAME record
- `r`: Refresh records
- `b` or `esc`: Go back to domain selection
- `q`: Quit application

### Add/Edit Form
- `tab`: Navigate between fields
- `enter`: Save record (TTL is clamped to a minimum of 600)
- `esc`: Cancel and go back

### Delete Confirmation
- `y` or `enter`: Confirm deletion
- `n` or `esc`: Cancel deletion

## Debugging

To enable debug logging to a file:

```bash
DEBUG=1 ./tui-godaddy-cname
```

This will create `debug.log` in the current directory.

## Project Structure

```
tui-godaddy-cname/
├── cmd/
│   └── app/
│       └── main.go          # Application entry point
├── internal/
│   ├── api/
│   │   ├── client.go        # GoDaddy API client
│   │   ├── config.go        # API configuration struct
│   │   └── types.go        # DNS record types
│   ├── tui/
│   │   ├── model.go         # BubbleTea model
│   │   ├── update.go        # Update logic
│   │   ├── view.go          # View rendering
│   │   ├── commands.go      # Async commands
│   │   ├── messages.go      # Message types
│   │   └── styles.go       # Lip Gloss styles
│   └── config/
│       └── config.go        # Configuration loader
├── .goreleaser.yaml         # Release automation config
├── .env.example             # Environment template
├── .env                     # Your credentials (gitignored)
├── dist/                    # Built release binaries (gitignored)
├── go.mod
└── README.md
```

## Dependencies

- [BubbleTea v2](https://github.com/charmbracelet/bubbletea) - TUI framework
- [Bubbles v2](https://github.com/charmbracelet/bubbles) - TUI components
- [Lip Gloss v2](https://github.com/charmbracelet/lipgloss) - Styling

## API Rate Limits

GoDaddy API has a limit of 60 requests per minute. This application respects this limit and caches data where appropriate.

## License

MIT

## Troubleshooting

### "no domains found" error
- Verify your API key has correct permissions
- Ensure you have at least 1 domain in your account (for DNS API access)

### API authentication errors
- Double-check your API key and secret in `.env`
- Verify you're using the correct environment (OTE vs Production)

### Build errors
- Run `go mod tidy` to fix dependencies
- Ensure you have Go 1.25.0+ installed
