package messaging

import (
	"context"
	"fmt"
	"strings"

	"github.com/go-rod/rod"

	"linkedin-automation/internal/config"
	"linkedin-automation/internal/logger"
	"linkedin-automation/pkg/stealth"
)

// Messenger handles sending LinkedIn messages
type Messenger struct {
	config  *config.Config
	logger  *logger.Logger
	mouse   *stealth.MouseController
	timing  *stealth.TimingController
	hover   *stealth.HoverController
	typing  *stealth.TypingController
}

// NewMessenger creates a new messenger
func NewMessenger(cfg *config.Config, log *logger.Logger) (*Messenger, error) {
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

	return &Messenger{
		config: cfg,
		logger: log,
		mouse:  mouse,
		timing: timing,
		hover:  hover,
		typing: typing,
	}, nil
}

// SendMessage sends a message to a LinkedIn profile
func (m *Messenger) SendMessage(ctx context.Context, page *rod.Page, profileURL, messageTemplate string) error {
	m.logger.Info("Sending message to %s", profileURL)

	// Navigate to messaging page for this profile
	messagingURL := strings.Replace(profileURL, "/in/", "/messaging/thread/", 1)
	
	// Alternative: go to profile and click Message button
	if err := page.Navigate(profileURL); err != nil {
		return fmt.Errorf("failed to navigate to profile: %w", err)
	}

	if err := page.WaitLoad(); err != nil {
		return fmt.Errorf("profile page failed to load: %w", err)
	}

	m.timing.ThinkTime()

	// Find Message button
	messageButton, err := m.findMessageButton(page)
	if err != nil {
		return fmt.Errorf("failed to find message button: %w", err)
	}

	// Hover over button
	if err := m.hover.MaybeHover(page, messageButton); err != nil {
		m.logger.Debug("Hover failed: %v", err)
	}

	m.timing.ActionDelay()

	// Click Message button
	box, err := messageButton.Box()
	if err != nil {
		return fmt.Errorf("failed to get button box: %w", err)
	}

	if err := m.mouse.Click(page, box.X+box.Width/2, box.Y+box.Height/2); err != nil {
		return fmt.Errorf("failed to click message button: %w", err)
	}

	m.timing.ThinkTime()

	// Wait for message dialog/input to appear
	if err := page.WaitLoad(); err != nil {
		m.logger.Warn("Page load warning: %v", err)
	}

	// Find message input
	messageInput, err := m.findMessageInput(page)
	if err != nil {
		return fmt.Errorf("failed to find message input: %w", err)
	}

	m.timing.ActionDelay()

	// Type message with human-like typing
	if err := m.typing.Type(messageInput, messageTemplate); err != nil {
		return fmt.Errorf("failed to type message: %w", err)
	}

	m.timing.ThinkTime()

	// Find and click Send button
	sendButton, err := m.findSendButton(page)
	if err != nil {
		return fmt.Errorf("failed to find send button: %w", err)
	}

	box, err = sendButton.Box()
	if err != nil {
		return fmt.Errorf("failed to get send button box: %w", err)
	}

	if err := m.mouse.Click(page, box.X+box.Width/2, box.Y+box.Height/2); err != nil {
		return fmt.Errorf("failed to click send button: %w", err)
	}

	m.timing.ActionDelay()

	m.logger.Info("Message sent successfully")
	return nil
}

// findMessageButton finds the Message button on a profile page
func (m *Messenger) findMessageButton(page *rod.Page) (*rod.Element, error) {
	selectors := []string{
		"button:has-text('Message')",
		"button[aria-label*='Message' i]",
		".pvs-profile-actions button:has-text('Message')",
		"button.artdeco-button:has-text('Message')",
	}

	for _, selector := range selectors {
		button, err := page.Element(selector)
		if err == nil {
			text, err := button.Text()
			if err == nil && strings.Contains(strings.ToLower(text), "message") {
				return button, nil
			}
		}
	}

	return nil, fmt.Errorf("message button not found")
}

// findMessageInput finds the message input field
func (m *Messenger) findMessageInput(page *rod.Page) (*rod.Element, error) {
	selectors := []string{
		"div[contenteditable='true'][role='textbox']",
		"textarea[placeholder*='message' i]",
		".msg-form__contenteditable",
		"div[contenteditable='true'].msg-form__contenteditable",
	}

	for _, selector := range selectors {
		input, err := page.Element(selector)
		if err == nil {
			return input, nil
		}
	}

	return nil, fmt.Errorf("message input not found")
}

// findSendButton finds the Send button in the message dialog
func (m *Messenger) findSendButton(page *rod.Page) (*rod.Element, error) {
	selectors := []string{
		"button[aria-label*='Send' i]",
		"button:has-text('Send')",
		".msg-form__send-button",
		"button.msg-form__send-button",
	}

	for _, selector := range selectors {
		button, err := page.Element(selector)
		if err == nil {
			return button, nil
		}
	}

	return nil, fmt.Errorf("send button not found")
}

