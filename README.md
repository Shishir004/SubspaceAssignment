# LinkedIn Automation Tool

> **⚠️ CRITICAL DISCLAIMER: EDUCATIONAL PURPOSE ONLY**
> 
> This tool is designed **exclusively for technical evaluation and educational purposes**. It demonstrates automation concepts and anti-detection techniques in a controlled environment.
> 
> **TERMS OF SERVICE VIOLATION**: Automating LinkedIn directly violates their Terms of Service. Using such tools on live accounts may result in permanent account bans, legal action, or other consequences.
> 
> **DO NOT USE IN PRODUCTION**: This tool must never be deployed in production environments or used for actual LinkedIn automation. It exists solely to demonstrate technical capabilities and automation engineering skills.

## Overview

A comprehensive Go-based LinkedIn automation tool using the Rod library that showcases advanced browser automation capabilities, human-like behavior simulation, and sophisticated anti-bot detection techniques.

This proof-of-concept demonstrates:
- Advanced browser automation patterns
- Stealth mechanisms and anti-detection techniques
- Clean, maintainable Go architecture
- Human-like behavior simulation

## Features

### Core Functionality

- **Authentication System**: Login with credential management, session persistence, and security checkpoint detection
- **Search & Targeting**: Search users by job title, company, location, keywords with pagination support
- **Connection Requests**: Automated connection requests with personalized notes
- **Messaging System**: Follow-up messages to accepted connections with template support

### Anti-Detection Techniques (8 Implemented)

**Mandatory (3):**
1. ✅ **Human-like Mouse Movement**: Bézier curves with variable speed, natural overshoot, and micro-corrections
2. ✅ **Randomized Timing Patterns**: Realistic, randomized delays between actions mimicking human cognitive processing
3. ✅ **Browser Fingerprint Masking**: Modified user agent, viewport dimensions, disabled automation flags

**Additional (5):**
4. ✅ **Random Scrolling Behavior**: Variable scroll speeds, natural acceleration/deceleration, occasional scroll-back
5. ✅ **Realistic Typing Simulation**: Varying keystroke intervals, occasional typos with corrections, human typing rhythm
6. ✅ **Mouse Hovering & Movement**: Random hover events, natural cursor wandering
7. ✅ **Activity Scheduling**: Business hours operation, realistic break patterns
8. ✅ **Rate Limiting & Throttling**: Connection request quotas, spaced messaging intervals, cooldown periods

## Project Structure

```
linkedin-automation/
├── cmd/                    # Application entry points
├── internal/               # Internal packages
│   ├── config/            # Configuration management
│   ├── database/          # Database layer (SQLite)
│   └── logger/            # Structured logging
├── pkg/                   # Public packages
│   ├── automation/        # Core automation logic
│   │   ├── auth/         # Authentication
│   │   ├── search/       # Profile search
│   │   ├── connection/   # Connection requests
│   │   └── messaging/    # Messaging
│   └── stealth/          # Anti-detection techniques
│       ├── mouse.go      # Mouse movement
│       ├── timing.go     # Timing patterns
│       ├── browser.go    # Browser fingerprinting
│       ├── scrolling.go  # Scrolling behavior
│       ├── typing.go     # Typing simulation
│       ├── hover.go      # Hover behavior
│       ├── rate_limit.go # Rate limiting
│       └── activity.go   # Activity scheduling
├── config.yaml.example   # Example configuration file
├── .env.example          # Example environment variables
├── go.mod                # Go module definition
└── README.md            # This file
```

## Installation

### Prerequisites

- Go 1.21 or higher
- Chrome/Chromium browser (for Rod)

### Setup

1. **Clone the repository**:
   ```bash
   git clone <repository-url>
   cd linkedin-automation
   ```

2. **Install dependencies**:
   ```bash
   go mod download
   ```

3. **Configure environment**:
   ```bash
   cp .env.example .env
   # Edit .env with your credentials
   ```

4. **Optional: Configure YAML** (optional, uses env vars by default):
   ```bash
   cp config.yaml.example config.yaml
   # Edit config.yaml with your preferences
   ```

## Configuration

### Environment Variables

The tool supports configuration via environment variables or YAML file:

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `LINKEDIN_EMAIL` | Yes | - | LinkedIn email address |
| `LINKEDIN_PASSWORD` | Yes | - | LinkedIn password |
| `LINKEDIN_BASE_URL` | No | `https://www.linkedin.com` | LinkedIn base URL |
| `LINKEDIN_COOKIE_PATH` | No | `./cookies.json` | Path to store session cookies |
| `DB_PATH` | No | `./automation.db` | SQLite database path |
| `LOG_LEVEL` | No | `INFO` | Log level (DEBUG, INFO, WARN, ERROR, FATAL) |

### Configuration File

See `config.yaml.example` for detailed configuration options including:
- Search query parameters
- Daily limits
- Message templates
- Anti-detection settings
- Activity hours

## Usage

### Basic Usage

```bash
go run main.go
```

### Build and Run

```bash
# Build
go build -o linkedin-automation

# Run
./linkedin-automation
```

### Running with Custom Config

```bash
# Set environment variables
export LINKEDIN_EMAIL="your.email@example.com"
export LINKEDIN_PASSWORD="your_password"

# Run
go run main.go
```

## Workflow

The automation tool follows this workflow:

1. **Authentication**: Logs into LinkedIn and saves session cookies
2. **Search**: Searches for profiles based on configured criteria
3. **Connection Requests**: Sends connection requests with personalized notes
4. **Messaging**: Detects accepted connections and sends follow-up messages
5. **Rate Limiting**: Enforces daily limits and cooldown periods
6. **State Tracking**: Maintains database of sent requests and messages

## Database

The tool uses SQLite to track:
- Connection requests (sent, accepted status)
- Messages sent
- Daily/hourly limits
- Timestamps for all actions

Database file: `./automation.db` (configurable)

## Logging

Structured logging with levels:
- **DEBUG**: Detailed debugging information
- **INFO**: General informational messages
- **WARN**: Warning messages
- **ERROR**: Error messages
- **FATAL**: Fatal errors (exits program)

Configure log level via `LOG_LEVEL` environment variable or `config.yaml`.

## Anti-Detection Features

### Mouse Movement
- Bézier curve trajectories
- Natural overshoot and correction
- Variable speed patterns
- Micro-corrections near targets

### Timing Patterns
- Randomized think times
- Variable action delays
- Normal distribution-based delays
- Human-like response times

### Browser Fingerprinting
- Modified navigator properties
- Custom user agent
- Viewport randomization
- Automation flag masking

### Additional Techniques
- Variable scroll speeds with acceleration/deceleration
- Realistic typing with typos and corrections
- Random hover events and cursor wandering
- Business hours scheduling
- Intelligent rate limiting

## Error Handling

The tool implements comprehensive error handling:
- Graceful degradation on failures
- Retry mechanisms for transient errors
- Detailed error logging
- Session recovery on interruptions

## State Persistence

- Session cookies saved to disk for reuse
- SQLite database tracks all actions
- Resume capability after interruptions
- Duplicate detection prevents repeated actions

## Limitations & Considerations

1. **LinkedIn UI Changes**: Selectors may need updates if LinkedIn changes their UI
2. **Security Checkpoints**: 2FA and captchas require manual intervention
3. **Rate Limits**: LinkedIn enforces their own rate limits which may differ from configured limits
4. **Terms of Service**: This tool violates LinkedIn's ToS - for educational purposes only

## Troubleshooting

### Authentication Issues

- **2FA Required**: Manual intervention needed for two-factor authentication
- **Captcha Detected**: Solve captcha manually, then restart
- **Session Expired**: Delete `cookies.json` and re-authenticate

### Search Issues

- **No Results**: Verify search criteria in config
- **Selector Errors**: LinkedIn may have changed their UI - update selectors

### Rate Limiting

- **Too Many Requests**: Adjust daily limits in config
- **Cooldown Periods**: Increase cooldown durations if needed

## Development

### Project Structure

The codebase follows clean architecture principles:
- **Internal packages**: Private implementation details
- **Public packages**: Reusable components
- **Separation of concerns**: Each package has a single responsibility
- **Interface-based design**: Easy to mock and test

### Testing

```bash
# Run tests
go test ./...

# Run tests with coverage
go test -cover ./...
```

### Code Quality

```bash
# Format code
go fmt ./...

# Run linter
golangci-lint run
```

## License

This project is for educational purposes only. Use at your own risk.

## Contributing

This is an assignment project. Contributions are not expected, but feedback is welcome.

## Acknowledgments

- [Rod](https://github.com/go-rod/rod) - Browser automation library
- [go-rod/stealth](https://github.com/go-rod/stealth) - Stealth mode for Rod

## Submission

Submit your repository link through the official form: [Submission Form](https://forms.gle/fgbMxgUS19QRKGPa9)

Ensure your repository includes:
- ✅ All source code
- ✅ Clear setup instructions
- ✅ Dependency lists
- ✅ Build commands
- ✅ README with troubleshooting guidance
- ✅ Demonstration video (record separately)

---

**Remember**: This tool is for educational purposes only. Do not use on live LinkedIn accounts.

