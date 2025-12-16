package automation

import (
	"context"
	"fmt"
	"time"

	"github.com/go-rod/rod"

	"linkedin-automation/internal/config"
	"linkedin-automation/internal/database"
	"linkedin-automation/internal/logger"
	"linkedin-automation/pkg/automation/auth"
	"linkedin-automation/pkg/automation/search"
	"linkedin-automation/pkg/automation/connection"
	"linkedin-automation/pkg/automation/messaging"
)

// Engine coordinates all automation activities
type Engine struct {
	config     *config.Config
	logger     *logger.Logger
	db         *database.DB
	auth       *auth.Authenticator
	searcher   *search.Searcher
	connector  *connection.Connector
	messenger  *messaging.Messenger
}

// NewEngine creates a new automation engine
func NewEngine(cfg *config.Config, log *logger.Logger, db *database.DB) (*Engine, error) {
	auth, err := auth.NewAuthenticator(cfg, log)
	if err != nil {
		return nil, fmt.Errorf("failed to create authenticator: %w", err)
	}

	searcher, err := search.NewSearcher(cfg, log)
	if err != nil {
		return nil, fmt.Errorf("failed to create searcher: %w", err)
	}

	connector, err := connection.NewConnector(cfg, log)
	if err != nil {
		return nil, fmt.Errorf("failed to create connector: %w", err)
	}

	messenger, err := messaging.NewMessenger(cfg, log)
	if err != nil {
		return nil, fmt.Errorf("failed to create messenger: %w", err)
	}

	return &Engine{
		config:    cfg,
		logger:    log,
		db:        db,
		auth:      auth,
		searcher:  searcher,
		connector: connector,
		messenger: messenger,
	}, nil
}

// Run executes the automation workflow
func (e *Engine) Run(ctx context.Context) error {
	e.logger.Info("Starting automation workflow")

	// Authenticate
	page, err := e.auth.Authenticate(ctx)
	if err != nil {
		return fmt.Errorf("authentication failed: %w", err)
	}
	defer page.Close()

	// Main automation loop
	for {
		select {
		case <-ctx.Done():
			e.logger.Info("Context cancelled, stopping automation")
			return nil
		default:
			// Check daily limits
			connCount, err := e.db.GetConnectionRequestsCountToday()
			if err != nil {
				e.logger.Error("Failed to get connection count: %v", err)
				return err
			}

			msgCount, err := e.db.GetMessagesCountToday()
			if err != nil {
				e.logger.Error("Failed to get message count: %v", err)
				return err
			}

			// Process connection requests if under limit
			if connCount < e.config.Automation.DailyLimits.ConnectionRequests {
				if err := e.processConnections(ctx, page); err != nil {
					e.logger.Error("Failed to process connections: %v", err)
					// Continue to next iteration instead of failing
				}
			}

			// Process messages if under limit
			if msgCount < e.config.Automation.DailyLimits.Messages {
				if err := e.processMessages(ctx, page); err != nil {
					e.logger.Error("Failed to process messages: %v", err)
					// Continue to next iteration instead of failing
				}
			}

			// Wait before next iteration
			e.logger.Info("Waiting before next iteration...")
			time.Sleep(30 * time.Minute)
		}
	}
}

// processConnections handles sending connection requests
func (e *Engine) processConnections(ctx context.Context, page *rod.Page) error {
	e.logger.Info("Processing connection requests")

	// Search for profiles
	profiles, err := e.searcher.SearchProfiles(ctx, page, e.config.Automation.SearchQuery)
	if err != nil {
		return fmt.Errorf("search failed: %w", err)
	}

	e.logger.Info("Found %d profiles", len(profiles))

	// Process each profile
	for _, profile := range profiles {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			// Check if already sent
			exists, err := e.db.ConnectionRequestExists(profile.URL)
			if err != nil {
				e.logger.Error("Failed to check connection existence: %v", err)
				continue
			}
			if exists {
				e.logger.Debug("Connection already sent to %s", profile.URL)
				continue
			}

			// Check daily limit
			count, err := e.db.GetConnectionRequestsCountToday()
			if err != nil {
				e.logger.Error("Failed to get connection count: %v", err)
				continue
			}
			if count >= e.config.Automation.DailyLimits.ConnectionRequests {
				e.logger.Info("Daily connection limit reached")
				return nil
			}

			// Send connection request
			if err := e.connector.SendConnectionRequest(ctx, page, profile); err != nil {
				e.logger.Error("Failed to send connection request: %v", err)
				continue
			}

			// Record in database
			if err := e.db.AddConnectionRequest(profile.URL, profile.Name); err != nil {
				e.logger.Error("Failed to record connection request: %v", err)
			}

			e.logger.Info("Sent connection request to %s", profile.Name)
		}
	}

	return nil
}

// processMessages handles sending follow-up messages
func (e *Engine) processMessages(ctx context.Context, page *rod.Page) error {
	e.logger.Info("Processing messages")

	// Get accepted connections that haven't been messaged
	connections, err := e.db.GetAcceptedConnectionsNotMessaged()
	if err != nil {
		return fmt.Errorf("failed to get accepted connections: %w", err)
	}

	e.logger.Info("Found %d connections to message", len(connections))

	// Process each connection
	for _, conn := range connections {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			// Check daily limit
			count, err := e.db.GetMessagesCountToday()
			if err != nil {
				e.logger.Error("Failed to get message count: %v", err)
				continue
			}
			if count >= e.config.Automation.DailyLimits.Messages {
				e.logger.Info("Daily message limit reached")
				return nil
			}

			// Send message
			message := e.config.Automation.MessageTemplate
			if err := e.messenger.SendMessage(ctx, page, conn.ProfileURL, message); err != nil {
				e.logger.Error("Failed to send message: %v", err)
				continue
			}

			// Record in database
			if err := e.db.AddMessage(conn.ProfileURL, conn.ProfileName, message); err != nil {
				e.logger.Error("Failed to record message: %v", err)
			}

			e.logger.Info("Sent message to %s", conn.ProfileName)
		}
	}

	return nil
}

