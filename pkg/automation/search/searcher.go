package search

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/go-rod/rod"

	"linkedin-automation/internal/config"
	"linkedin-automation/internal/logger"
	"linkedin-automation/pkg/stealth"
)

// Searcher handles LinkedIn profile searches
type Searcher struct {
	config           *config.Config
	logger           *logger.Logger
	scrolling        *stealth.ScrollingController
	timing           *stealth.TimingController
	mouse            *stealth.MouseController
	hover            *stealth.HoverController
}

// NewSearcher creates a new searcher
func NewSearcher(cfg *config.Config, log *logger.Logger) (*Searcher, error) {
	scrolling := stealth.NewScrollingController(stealth.ScrollingConfig{
		VariableSpeed:     cfg.AntiDetect.Scrolling.VariableSpeed,
		ScrollBackChance:  cfg.AntiDetect.Scrolling.ScrollBackChance,
		ScrollDistanceMin: cfg.AntiDetect.Scrolling.ScrollDistanceMin,
		ScrollDistanceMax: cfg.AntiDetect.Scrolling.ScrollDistanceMax,
		ScrollDelayMin:    cfg.AntiDetect.Scrolling.ScrollDelayMin,
		ScrollDelayMax:    cfg.AntiDetect.Scrolling.ScrollDelayMax,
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

	hover := stealth.NewHoverController(stealth.HoverConfig{
		Enabled:          cfg.AntiDetect.Hovering.Enabled,
		HoverChance:      cfg.AntiDetect.Hovering.HoverChance,
		HoverDurationMin: cfg.AntiDetect.Hovering.HoverDurationMin,
		HoverDurationMax: cfg.AntiDetect.Hovering.HoverDurationMax,
		WanderingEnabled: cfg.AntiDetect.Hovering.WanderingEnabled,
	})

	return &Searcher{
		config:    cfg,
		logger:    log,
		scrolling: scrolling,
		timing:    timing,
		mouse:     mouse,
		hover:     hover,
	}, nil
}

// SearchProfiles searches for LinkedIn profiles based on query parameters
func (s *Searcher) SearchProfiles(ctx context.Context, page *rod.Page, query config.SearchQueryConfig) ([]Profile, error) {
	s.logger.Info("Starting profile search")

	// Build search URL
	searchURL := s.buildSearchURL(query)
	s.logger.Debug("Search URL: %s", searchURL)

	// Navigate to search page
	if err := page.Navigate(searchURL); err != nil {
		return nil, fmt.Errorf("failed to navigate to search page: %w", err)
	}

	s.timing.ThinkTime()

	// Wait for page to load
	if err := page.WaitLoad(); err != nil {
		return nil, fmt.Errorf("page failed to load: %w", err)
	}

	s.timing.ActionDelay()

	var profiles []Profile
	seenURLs := make(map[string]bool)
	maxPages := 5 // Limit pagination

	// Process multiple pages
	for pageNum := 0; pageNum < maxPages; pageNum++ {
		select {
		case <-ctx.Done():
			return profiles, ctx.Err()
		default:
			// Extract profiles from current page
			pageProfiles, err := s.extractProfiles(page)
			if err != nil {
				s.logger.Warn("Failed to extract profiles from page %d: %v", pageNum+1, err)
				break
			}

			// Add new profiles (avoid duplicates)
			for _, profile := range pageProfiles {
				if !seenURLs[profile.URL] {
					profiles = append(profiles, profile)
					seenURLs[profile.URL] = true
				}
			}

			s.logger.Info("Extracted %d profiles from page %d (total: %d)", len(pageProfiles), pageNum+1, len(profiles))

			// Try to go to next page
			if !s.goToNextPage(page) {
				s.logger.Info("No more pages available")
				break
			}

			s.timing.ThinkTime()
		}
	}

	s.logger.Info("Search completed. Found %d unique profiles", len(profiles))
	return profiles, nil
}

// buildSearchURL constructs the LinkedIn search URL
func (s *Searcher) buildSearchURL(query config.SearchQueryConfig) string {
	baseURL := s.config.LinkedIn.BaseURL + "/search/results/people/"

	var params []string
	if query.Keywords != "" {
		params = append(params, "keywords="+strings.ReplaceAll(query.Keywords, " ", "%20"))
	}
	if query.JobTitle != "" {
		params = append(params, "title="+strings.ReplaceAll(query.JobTitle, " ", "%20"))
	}
	if query.Company != "" {
		params = append(params, "currentCompany="+strings.ReplaceAll(query.Company, " ", "%20"))
	}
	if query.Location != "" {
		params = append(params, "geoUrn="+strings.ReplaceAll(query.Location, " ", "%20"))
	}

	if len(params) > 0 {
		baseURL += "?" + strings.Join(params, "&")
	}

	return baseURL
}

// extractProfiles extracts profile information from the current page
func (s *Searcher) extractProfiles(page *rod.Page) ([]Profile, error) {
	var profiles []Profile

	// Scroll to load more profiles
	for i := 0; i < 3; i++ {
		if err := s.scrolling.ScrollDown(page); err != nil {
			s.logger.Warn("Failed to scroll: %v", err)
		}
		s.timing.ScrollDelay()

		// Randomly scroll back (human behavior)
		if err := s.scrolling.MaybeScrollBack(page); err != nil {
			s.logger.Debug("Scroll back failed: %v", err)
		}
	}

	// Wait a bit for dynamic content to load
	time.Sleep(2 * time.Second)

	// Find profile cards using CSS selectors
	// Note: LinkedIn's selectors may change, these are examples
	profileCards, err := page.Elements(".reusable-search__result-container")
	if err != nil {
		return profiles, fmt.Errorf("failed to find profile cards: %w", err)
	}

	s.logger.Debug("Found %d profile cards", len(profileCards))

	for _, card := range profileCards {
		profile, err := s.extractProfileFromCard(card)
		if err != nil {
			s.logger.Debug("Failed to extract profile from card: %v", err)
			continue
		}

		if profile.URL != "" {
			profiles = append(profiles, profile)
		}
	}

	return profiles, nil
}

// extractProfileFromCard extracts profile information from a single card element
func (s *Searcher) extractProfileFromCard(card *rod.Element) (Profile, error) {
	var profile Profile

	// Extract profile URL
	linkElem, err := card.Element("a.app-aware-link")
	if err == nil {
		if href, err := linkElem.Attribute("href"); err == nil && href != nil {
			if strings.HasPrefix(*href, "/in/") {
				profile.URL = s.config.LinkedIn.BaseURL + *href
			} else {
				profile.URL = *href
			}
		}
	}

	// Extract name
	nameElem, err := card.Element("span.entity-result__title-text a span[aria-hidden='true']")
	if err == nil {
		if name, err := nameElem.Text(); err == nil {
			profile.Name = strings.TrimSpace(name)
		}
	}

	// Extract title
	titleElem, err := card.Element(".entity-result__primary-subtitle")
	if err == nil {
		if title, err := titleElem.Text(); err == nil {
			profile.Title = strings.TrimSpace(title)
		}
	}

	// Extract location (if available)
	locationElem, err := card.Element(".entity-result__secondary-subtitle")
	if err == nil {
		if location, err := locationElem.Text(); err == nil {
			profile.Location = strings.TrimSpace(location)
		}
	}

	return profile, nil
}

// goToNextPage navigates to the next page of results
func (s *Searcher) goToNextPage(page *rod.Page) bool {
	// Look for "Next" button
	nextButton, err := page.Element("button[aria-label='Next']")
	if err != nil {
		s.logger.Debug("Next button not found: %v", err)
		return false
	}

	// Hover over button
	box, err := nextButton.Box()
	if err == nil {
		if err := s.hover.MaybeHover(page, nextButton); err != nil {
			s.logger.Debug("Hover failed: %v", err)
		}
	}

	// Click using human-like mouse movement
	if err := s.mouse.Click(page, box.X+box.Width/2, box.Y+box.Height/2); err != nil {
		s.logger.Debug("Failed to click next button: %v", err)
		return false
	}

	s.timing.ThinkTime()

	// Wait for page to load
	if err := page.WaitLoad(); err != nil {
		return false
	}

	return true
}

