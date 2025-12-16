# Quick Start Guide

## Prerequisites

1. **Install Go 1.21+**: Download from https://golang.org/dl/
2. **Install Chrome/Chromium**: Required for Rod browser automation
3. **Set up environment**: Copy `.env.example` to `.env` and fill in your credentials

## Installation Steps

### 1. Clone and Setup

```bash
# Clone the repository
git clone <your-repo-url>
cd linkedin-automation

# Install dependencies
go mod download
```

### 2. Configure Environment

```bash
# Copy environment template
cp .env.example .env

# Edit .env with your LinkedIn credentials
# Required:
#   LINKEDIN_EMAIL=your.email@example.com
#   LINKEDIN_PASSWORD=your_password
```

### 3. Optional: Configure YAML (Advanced)

```bash
# Copy config template
cp config.yaml.example config.yaml

# Edit config.yaml to customize:
#   - Search query parameters
#   - Daily limits
#   - Message templates
#   - Anti-detection settings
```

### 4. Run the Application

```bash
# Using make
make run

# Or directly
go run main.go

# Or build and run
make build
./linkedin-automation
```

## First Run

1. **Authentication**: On first run, the tool will log into LinkedIn. You may need to manually solve captcha or complete 2FA if required.

2. **Session Persistence**: After successful login, cookies are saved to `cookies.json` for future runs.

3. **Database**: SQLite database `automation.db` is created automatically to track:
   - Connection requests sent
   - Messages sent
   - Daily limits

## Configuration

### Environment Variables (Recommended)

Set these in `.env`:

- `LINKEDIN_EMAIL`: Your LinkedIn email (required)
- `LINKEDIN_PASSWORD`: Your LinkedIn password (required)
- `LOG_LEVEL`: Logging level (DEBUG, INFO, WARN, ERROR, FATAL)

### YAML Configuration (Optional)

Edit `config.yaml` for advanced configuration:
- Search criteria (job title, company, location, keywords)
- Daily limits for connections and messages
- Message templates
- Anti-detection technique parameters
- Activity hours

## Workflow

The tool runs in a loop:

1. **Search** for profiles matching your criteria
2. **Send connection requests** (respecting daily limits)
3. **Send follow-up messages** to accepted connections
4. **Wait** and repeat

## Troubleshooting

### Authentication Issues

- **2FA Required**: Complete 2FA manually, then restart
- **Captcha**: Solve captcha manually, then restart
- **Session Expired**: Delete `cookies.json` and re-authenticate

### No Results Found

- Verify search criteria in config
- Check LinkedIn search URL format
- LinkedIn may have changed their UI - update selectors if needed

### Rate Limiting

- Adjust daily limits in config
- Increase cooldown periods
- LinkedIn enforces their own limits which may differ

## Important Notes

⚠️ **This tool is for educational purposes only**

- Violates LinkedIn Terms of Service
- May result in account bans
- Do not use in production
- Use at your own risk

## Project Structure

```
linkedin-automation/
├── main.go                 # Application entry point
├── internal/              # Internal packages
│   ├── config/           # Configuration management
│   ├── database/         # SQLite database layer
│   └── logger/           # Structured logging
├── pkg/                  # Public packages
│   ├── automation/       # Core automation logic
│   │   ├── auth/        # Authentication
│   │   ├── search/      # Profile search
│   │   ├── connection/  # Connection requests
│   │   └── messaging/   # Messaging
│   └── stealth/         # Anti-detection techniques
├── config.yaml.example   # Configuration template
├── .env.example         # Environment template
└── README.md           # Full documentation
```

## Development

```bash
# Format code
make fmt

# Run tests
make test

# Run with coverage
make test-coverage

# Run linter
make vet
```

## Support

For issues or questions:
1. Check the README.md for detailed documentation
2. Review error logs for specific error messages
3. Verify configuration is correct
4. Check that Chrome/Chromium is installed

---

**Remember**: Educational use only. Do not use on live LinkedIn accounts.

