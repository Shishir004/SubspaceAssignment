package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/go-rod/rod"

	"linkedin-automation/internal/config"
	"linkedin-automation/internal/logger"
	"linkedin-automation/pkg/stealth"
)

// Authenticator handles LinkedIn authentication
type Authenticator struct {
	config  *config.Config
	logger  *logger.Logger
	browser *stealth.BrowserController
	timing  *stealth.TimingController
	mouse   *stealth.MouseController
	typing  *stealth.TypingController
}

// NewAuthenticator creates a new authenticator
func NewAuthenticator(cfg *config.Config, log *logger.Logger) (*Authenticator, error) {
	browser := stealth.NewBrowserController(stealth.BrowserConfig{
		UserAgent:      cfg.AntiDetect.BrowserFingerprint.UserAgent,
		ViewportWidth:  cfg.AntiDetect.BrowserFingerprint.ViewportWidth,
		ViewportHeight: cfg.AntiDetect.BrowserFingerprint.ViewportHeight,
		Language:       cfg.AntiDetect.BrowserFingerprint.Language,
		Platform:       cfg.AntiDetect.BrowserFingerprint.Platform,
	})

	timing := stealth.NewTimingController(stealth.TimingConfig{
		ThinkTimeMin:   cfg.AntiDetect.Timing.ThinkTimeMin,
		ThinkTimeMax:   cfg.AntiDetect.Timing.ThinkTimeMax,
		ScrollDelayMin: cfg.AntiDetect.Timing.ScrollDelayMin,
		ScrollDelayMax: cfg.AntiDetect.Timing.ScrollDelayMax,
		ActionDelayMin: cfg.AntiDetect.Timing.ActionDelayMin,
		ActionDelayMax: cfg.AntiDetect.Timing.ActionDelayMax,
	})

	mouse := stealth.NewMouseController(stealth.MouseConfig{
		BezierCurves:     cfg.AntiDetect.MouseMovement.BezierCurves,
		Overshoot:        cfg.AntiDetect.MouseMovement.Overshoot,
		MicroCorrections: cfg.AntiDetect.MouseMovement.MicroCorrections,
		SpeedMin:         cfg.AntiDetect.MouseMovement.SpeedMin,
		SpeedMax:         cfg.AntiDetect.MouseMovement.SpeedMax,
	})

	typing := stealth.NewTypingController(stealth.TypingConfig{
		KeystrokeDelayMin: cfg.AntiDetect.Typing.KeystrokeDelayMin,
		KeystrokeDelayMax: cfg.AntiDetect.Typing.KeystrokeDelayMax,
		TypoChance:        cfg.AntiDetect.Typing.TypoChance,
		BackspaceChance:   cfg.AntiDetect.Typing.BackspaceChance,
		VariableRhythm:    cfg.AntiDetect.Typing.VariableRhythm,
	})

	return &Authenticator{
		config:  cfg,
		logger:  log,
		browser: browser,
		timing:  timing,
		mouse:   mouse,
		typing:  typing,
	}, nil
}

// Authenticate performs LinkedIn login and returns an authenticated page
func (a *Authenticator) Authenticate(ctx context.Context) (*rod.Page, error) {
	a.logger.Info("Starting authentication")

	// Try to load existing session
	if page, err := a.loadSession(); err == nil && page != nil {
		a.logger.Info("Loaded existing session")
		return page, nil
	}

	// Create new browser instance
	browser := rod.New().MustConnect()
	defer func() {
		if browser != nil {
			// Keep browser alive, don't close it here
		}
	}()

	// Setup browser with stealth
	if _, err := a.browser.SetupBrowser(browser); err != nil {
		return nil, fmt.Errorf("failed to setup browser: %w", err)
	}

	// Create new page
	page, err := browser.Page("")
	if err != nil {
		return nil, fmt.Errorf("failed to create page: %w", err)
	}

	// Setup page with fingerprint masking
	if err := a.browser.SetupPage(page); err != nil {
		return nil, fmt.Errorf("failed to setup page: %w", err)
	}

	// Navigate to login page
	loginURL := a.config.LinkedIn.BaseURL + "/login"
	a.logger.Debug("Navigating to login page: %s", loginURL)
	
	if err := page.Navigate(loginURL); err != nil {
		return nil, fmt.Errorf("failed to navigate to login page: %w", err)
	}

	if err := page.WaitLoad(); err != nil {
		return nil, fmt.Errorf("login page failed to load: %w", err)
	}

	a.timing.ThinkTime()

	// Fill in email
	emailInput, err := page.Element("input#username")
	if err != nil {
		return nil, fmt.Errorf("failed to find email input: %w", err)
	}

	box, err := emailInput.Box()
	if err != nil {
		return nil, fmt.Errorf("failed to get email input box: %w", err)
	}

	// Move mouse and type email
	if err := a.mouse.MoveTo(page, box.X+box.Width/2, box.Y+box.Height/2); err != nil {
		return nil, fmt.Errorf("failed to move mouse to email input: %w", err)
	}

	if err := a.mouse.Click(page, box.X+box.Width/2, box.Y+box.Height/2); err != nil {
		return nil, fmt.Errorf("failed to click email input: %w", err)
	}

	a.timing.ActionDelay()

	if err := a.typing.Type(emailInput, a.config.LinkedIn.Email); err != nil {
		return nil, fmt.Errorf("failed to type email: %w", err)
	}

	a.timing.ActionDelay()

	// Fill in password
	passwordInput, err := page.Element("input#password")
	if err != nil {
		return nil, fmt.Errorf("failed to find password input: %w", err)
	}

	box, err = passwordInput.Box()
	if err != nil {
		return nil, fmt.Errorf("failed to get password input box: %w", err)
	}

	if err := a.mouse.MoveTo(page, box.X+box.Width/2, box.Y+box.Height/2); err != nil {
		return nil, fmt.Errorf("failed to move mouse to password input: %w", err)
	}

	if err := a.mouse.Click(page, box.X+box.Width/2, box.Y+box.Height/2); err != nil {
		return nil, fmt.Errorf("failed to click password input: %w", err)
	}

	a.timing.ActionDelay()

	if err := a.typing.Type(passwordInput, a.config.LinkedIn.Password); err != nil {
		return nil, fmt.Errorf("failed to type password: %w", err)
	}

	a.timing.ThinkTime()

	// Click sign in button
	signInButton, err := page.Element("button[type='submit']")
	if err != nil {
		return nil, fmt.Errorf("failed to find sign in button: %w", err)
	}

	box, err = signInButton.Box()
	if err != nil {
		return nil, fmt.Errorf("failed to get sign in button box: %w", err)
	}

	if err := a.mouse.Click(page, box.X+box.Width/2, box.Y+box.Height/2); err != nil {
		return nil, fmt.Errorf("failed to click sign in button: %w", err)
	}

	// Wait for navigation or security check
	a.timing.ThinkTime()

	if err := page.WaitLoad(); err != nil {
		a.logger.Warn("Page load error after login, might be security check: %v", err)
	}

	// Check for security challenges (2FA, captcha, etc.)
	if err := a.checkSecurityChallenge(page); err != nil {
		return nil, fmt.Errorf("security challenge detected: %w", err)
	}

	// Verify login success by checking URL
	currentURL := page.MustInfo().URL
	a.logger.Debug("Current URL after login: %s", currentURL)

	if strings.Contains(currentURL, "/checkpoint") || strings.Contains(currentURL, "/challenge") {
		return nil, fmt.Errorf("authentication requires manual intervention (2FA/captcha)")
	}

	// Save session cookies
	if err := a.saveSession(page); err != nil {
		a.logger.Warn("Failed to save session: %v", err)
	}

	a.logger.Info("Authentication successful")
	return page, nil
}

// checkSecurityChallenge checks for and handles security challenges
func (a *Authenticator) checkSecurityChallenge(page *rod.Page) error {
	// Wait a bit for any security challenge to appear
	time.Sleep(3 * time.Second)

	currentURL := page.MustInfo().URL

	if strings.Contains(currentURL, "/checkpoint") {
		return fmt.Errorf("security checkpoint detected - manual intervention required")
	}

	if strings.Contains(currentURL, "/challenge") {
		return fmt.Errorf("challenge detected - manual intervention required")
	}

	// Check for captcha
	captcha, err := page.Element("iframe[title*='captcha' i], iframe[src*='captcha' i]")
	if err == nil && captcha != nil {
		return fmt.Errorf("captcha detected - manual intervention required")
	}

	return nil
}

// saveSession saves cookies to file
func (a *Authenticator) saveSession(page *rod.Page) error {
	cookies, err := page.Cookies([]string{a.config.LinkedIn.BaseURL})
	if err != nil {
		return fmt.Errorf("failed to get cookies: %w", err)
	}

	cookieData, err := json.Marshal(cookies)
	if err != nil {
		return fmt.Errorf("failed to marshal cookies: %w", err)
	}

	if err := os.WriteFile(a.config.LinkedIn.CookiePath, cookieData, 0600); err != nil {
		return fmt.Errorf("failed to write cookie file: %w", err)
	}

	a.logger.Info("Session saved to %s", a.config.LinkedIn.CookiePath)
	return nil
}

// loadSession attempts to load an existing session from cookies
func (a *Authenticator) loadSession() (*rod.Page, error) {
	// Check if cookie file exists
	if _, err := os.Stat(a.config.LinkedIn.CookiePath); os.IsNotExist(err) {
		return nil, fmt.Errorf("cookie file does not exist")
	}

	// Read cookies
	cookieData, err := os.ReadFile(a.config.LinkedIn.CookiePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read cookie file: %w", err)
	}

	var cookies []*rod.HTTPCookie
	if err := json.Unmarshal(cookieData, &cookies); err != nil {
		return nil, fmt.Errorf("failed to unmarshal cookies: %w", err)
	}

	// Create browser and page
	browser := rod.New().MustConnect()
	
	// Setup browser with stealth
	if _, err := a.browser.SetupBrowser(browser); err != nil {
		return nil, fmt.Errorf("failed to setup browser: %w", err)
	}

	page, err := browser.Page("")
	if err != nil {
		return nil, fmt.Errorf("failed to create page: %w", err)
	}

	// Setup page
	if err := a.browser.SetupPage(page); err != nil {
		return nil, fmt.Errorf("failed to setup page: %w", err)
	}

	// Set cookies
	if err := page.SetCookies(cookies); err != nil {
		return nil, fmt.Errorf("failed to set cookies: %w", err)
	}

	// Navigate to LinkedIn to verify session
	if err := page.Navigate(a.config.LinkedIn.BaseURL); err != nil {
		return nil, fmt.Errorf("failed to navigate: %w", err)
	}

	if err := page.WaitLoad(); err != nil {
		return nil, fmt.Errorf("page failed to load: %w", err)
	}

	// Check if we're logged in (verify by checking for login indicators)
	currentURL := page.MustInfo().URL
	if strings.Contains(currentURL, "/login") {
		return nil, fmt.Errorf("session expired, login required")
	}

	return page, nil
}

