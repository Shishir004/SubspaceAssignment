package connection

import (
	"context"
	"fmt"
	"strings"

	"github.com/go-rod/rod"

	"linkedin-automation/internal/config"
	"linkedin-automation/internal/logger"
	"linkedin-automation/pkg/automation/search"
	"linkedin-automation/pkg/stealth"
)

// Connector handles sending LinkedIn connection requests
type Connector struct {
	config  *config.Config
	logger  *logger.Logger
	mouse   *stealth.MouseController
	timing  *stealth.TimingController
	hover   *stealth.HoverController
	typing  *stealth.TypingController
}

// NewConnector creates a new connector
func NewConnector(cfg *config.Config, log *logger.Logger) (*Connector, error) {
	mouse := stealth.NewMouseController(stealth.MouseConfig{
		BezierCurves:     cfg.AntiDetect.MouseMovement.BezierCurves,
		Overshoot:        cfg.AntiDetect.MouseMovement.Overshoot,
		MicroCorrections: cfg.AntiDetect.MouseMovement.MicroCorrections,
		SpeedMin:         cfg.AntiDetect.MouseMovement.SpeedMin,
		SpeedMax:         cfg.AntiDetect.MouseMovement.SpeedMax,
	})

	timing := stealth.NewTimingController(stealth.TimingConfig{
		ThinkTimeMin:   cfg.AntiDetect.Timing.ThinkTimeMin,
		ThinkTimeMax:   cfg.AntiDetect.Timing.ThinkTimeMax,
		ScrollDelayMin: cfg.AntiDetect.Timing.ScrollDelayMin,
		ScrollDelayMax: cfg.AntiDetect.Timing.ScrollDelayMax,
		ActionDelayMin: cfg.AntiDetect.Timing.ActionDelayMin,
		ActionDelayMax: cfg.AntiDetect.Timing.ActionDelayMax,
	})

	hover := stealth.NewHoverController(stealth.HoverConfig{
		Enabled:          cfg.AntiDetect.Hovering.Enabled,
		HoverChance:      cfg.AntiDetect.Hovering.HoverChance,
		HoverDurationMin: cfg.AntiDetect.Hovering.HoverDurationMin,
		HoverDurationMax: cfg.AntiDetect.Hovering.HoverDurationMax,
		WanderingEnabled: cfg.AntiDetect.Hovering.WanderingEnabled,
	})

	typing := stealth.NewTypingController(stealth.TypingConfig{
		KeystrokeDelayMin: cfg.AntiDetect.Typing.KeystrokeDelayMin,
		KeystrokeDelayMax: cfg.AntiDetect.Typing.KeystrokeDelayMax,
		TypoChance:        cfg.AntiDetect.Typing.TypoChance,
		BackspaceChance:   cfg.AntiDetect.Typing.BackspaceChance,
		VariableRhythm:    cfg.AntiDetect.Typing.VariableRhythm,
	})

	return &Connector{
		config: cfg,
		logger: log,
		mouse:  mouse,
		timing: timing,
		hover:  hover,
		typing: typing,
	}, nil
}

// SendConnectionRequest sends a connection request to a profile
func (c *Connector) SendConnectionRequest(ctx context.Context, page *rod.Page, profile search.Profile) error {
	c.logger.Info("Sending connection request to %s", profile.Name)

	// Navigate to profile
	if err := page.Navigate(profile.URL); err != nil {
		return fmt.Errorf("failed to navigate to profile: %w", err)
	}

	if err := page.WaitLoad(); err != nil {
		return fmt.Errorf("profile page failed to load: %w", err)
	}

	c.timing.ThinkTime()

	// Look for Connect button
	connectButton, err := c.findConnectButton(page)
	if err != nil {
		return fmt.Errorf("failed to find connect button: %w", err)
	}

	// Hover over button
	if err := c.hover.MaybeHover(page, connectButton); err != nil {
		c.logger.Debug("Hover failed: %v", err)
	}

	c.timing.ActionDelay()

	// Click Connect button
	box, err := connectButton.Box()
	if err != nil {
		return fmt.Errorf("failed to get button box: %w", err)
	}

	if err := c.mouse.Click(page, box.X+box.Width/2, box.Y+box.Height/2); err != nil {
		return fmt.Errorf("failed to click connect button: %w", err)
	}

	c.timing.ThinkTime()

	// Check if note dialog appears
	noteDialog, err := page.Element("div[role='dialog']")
	if err == nil {
		// Personalize note if dialog is available
		if err := c.addPersonalizedNote(noteDialog, profile); err != nil {
			c.logger.Warn("Failed to add personalized note: %v", err)
		}

		// Find and click Send button
		sendButton, err := noteDialog.Element("button[aria-label*='Send' i], button:has-text('Send')")
		if err == nil {
			box, err := sendButton.Box()
			if err == nil {
				if err := c.mouse.Click(page, box.X+box.Width/2, box.Y+box.Height/2); err != nil {
					c.logger.Warn("Failed to click send button: %v", err)
				}
			}
		}
	}

	c.timing.ActionDelay()

	c.logger.Info("Connection request sent to %s", profile.Name)
	return nil
}

// findConnectButton finds the Connect button on a profile page
func (c *Connector) findConnectButton(page *rod.Page) (*rod.Element, error) {
	// Try multiple selectors as LinkedIn UI may vary
	selectors := []string{
		"button:has-text('Connect')",
		"button[aria-label*='Connect' i]",
		".pvs-profile-actions button",
		"button.artdeco-button:has-text('Connect')",
	}

	for _, selector := range selectors {
		button, err := page.Element(selector)
		if err == nil {
			// Verify it's actually a Connect button
			text, err := button.Text()
			if err == nil && strings.Contains(strings.ToLower(text), "connect") {
				return button, nil
			}
		}
	}

	return nil, fmt.Errorf("connect button not found")
}

// addPersonalizedNote adds a personalized note to the connection request
func (c *Connector) addPersonalizedNote(dialog *rod.Element, profile search.Profile) error {
	// Find textarea for note
	textarea, err := dialog.Element("textarea")
	if err != nil {
		return fmt.Errorf("failed to find note textarea: %w", err)
	}

	// Personalize note with profile information
	note := c.personalizeNote(c.config.Automation.ConnectionNote, profile)

	// Type note with human-like typing
	if err := c.typing.Type(textarea, note); err != nil {
		return fmt.Errorf("failed to type note: %w", err)
	}

	return nil
}

// personalizeNote personalizes a note template with profile information
func (c *Connector) personalizeNote(template string, profile search.Profile) string {
	note := template
	note = strings.ReplaceAll(note, "{{Name}}", profile.Name)
	note = strings.ReplaceAll(note, "{{Title}}", profile.Title)
	note = strings.ReplaceAll(note, "{{Company}}", profile.Company)
	note = strings.ReplaceAll(note, "{{Location}}", profile.Location)

	// Ensure note is within LinkedIn's character limit (300 characters)
	if len(note) > 300 {
		note = note[:297] + "..."
	}

	return note
}

