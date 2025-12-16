package stealth

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/stealth"
)

// BrowserController handles browser fingerprint masking
type BrowserController struct {
	rand   *rand.Rand
	config BrowserConfig
}

// BrowserConfig contains browser fingerprint configuration
type BrowserConfig struct {
	UserAgent      string
	ViewportWidth  int
	ViewportHeight int
	Language       string
	Platform       string
}

// NewBrowserController creates a new browser controller
func NewBrowserController(config BrowserConfig) *BrowserController {
	return &BrowserController{
		rand:   rand.New(rand.NewSource(time.Now().UnixNano())),
		config: config,
	}
}

// SetupBrowser configures a browser with anti-detection measures
func (bc *BrowserController) SetupBrowser(browser *rod.Browser) (*rod.Browser, error) {
	// Use stealth mode to hide automation flags
	stealth.MustStealth(browser)

	return browser, nil
}

// SetupPage configures a page with fingerprint masking
func (bc *BrowserController) SetupPage(page *rod.Page) error {
	// Set viewport
	if bc.config.ViewportWidth > 0 && bc.config.ViewportHeight > 0 {
		if err := page.SetViewport(&rod.DeviceViewport{
			Width:  bc.config.ViewportWidth,
			Height: bc.config.ViewportHeight,
			Scale:  1,
		}); err != nil {
			return fmt.Errorf("failed to set viewport: %w", err)
		}
	}

	// Override navigator properties to hide automation
	script := fmt.Sprintf(`
		() => {
			// Override webdriver flag
			Object.defineProperty(navigator, 'webdriver', {
				get: () => undefined
			});
			
			// Override user agent if specified
			if ('%s' !== '') {
				Object.defineProperty(navigator, 'userAgent', {
					get: () => '%s'
				});
			}
			
			// Override platform if specified
			if ('%s' !== '') {
				Object.defineProperty(navigator, 'platform', {
					get: () => '%s'
				});
			}
			
			// Override language if specified
			if ('%s' !== '') {
				Object.defineProperty(navigator, 'language', {
					get: () => '%s'
				});
				Object.defineProperty(navigator, 'languages', {
					get: () => ['%s', 'en']
				});
			}
			
			// Add chrome object
			window.chrome = {
				runtime: {}
			};
			
			// Override permissions
			const originalQuery = window.navigator.permissions.query;
			window.navigator.permissions.query = (parameters) => (
				parameters.name === 'notifications' ?
					Promise.resolve({ state: Notification.permission }) :
					originalQuery(parameters)
			);
		}
	`, bc.config.UserAgent, bc.config.UserAgent, bc.config.Platform, 
		bc.config.Platform, bc.config.Language, bc.config.Language)

	if err := page.Eval(script); err != nil {
		return fmt.Errorf("failed to override navigator properties: %w", err)
	}

	return nil
}

// RandomizeViewport slightly randomizes viewport size to avoid fingerprinting
func (bc *BrowserController) RandomizeViewport(page *rod.Page) error {
	// Add small random variations to viewport
	variance := 50 // pixels
	width := bc.config.ViewportWidth + bc.rand.Intn(variance*2) - variance
	height := bc.config.ViewportHeight + bc.rand.Intn(variance*2) - variance

	return page.SetViewport(&rod.DeviceViewport{
		Width:  width,
		Height: height,
		Scale:  1,
	})
}

