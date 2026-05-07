# TUI GoDaddy CNAME Manager

A production-ready Terminal User Interface (TUI) application for managing GoDaddy CNAME DNS records, built with BubbleTea and GoDaddy API.

## Features

- List all domains in your GoDaddy account
- View CNAME records for any domain
- Add new CNAME records
- Edit existing CNAME records
- Delete CNAME records with confirmation
- Clean, intuitive interface with BubbleTea

## Prerequisites

- Go 1.25.0 or higher
- GoDaddy API Key and Secret (with DNS API access)

## Setup

1. Clone the repository
2. Copy `.env.example` to `.env` and fill in your credentials:
   ```bash
   cp .env.example .env
   ```
3. Edit `.env` with your GoDaddy API credentials:
   ```
   GODADDY_API_KEY=your_actual_api_key
   GODADDY_API_SECRET=your_actual_api_secret
   ```

## Getting API Credentials

1. Log in to your GoDaddy account
2. Go to https://developer.godaddy.com/getstarted
3. Create a new API key (OTE for testing, Production for live)
4. Copy the Key and Secret to your `.env` file

**Note**: DNS API access requires either:
- 1 or more domains in your account, OR
- An active Discount Domain Club – Domain Pro Plan

## Building and Running

```bash
# Build the application
go build -o tui-godaddy-cname ./cmd/app

# Run the application
./tui-godaddy-cname

# Or run directly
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
- `enter`: Save record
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
├── .env.example             # Environment template
├── .env                     # Your credentials (gitignored)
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
