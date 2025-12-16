package stealth

import (
	"math/rand"
	"time"

	"github.com/go-rod/rod"
)

// HoverController handles mouse hovering and wandering behavior
type HoverController struct {
	rand   *rand.Rand
	config HoverConfig
}

// HoverConfig contains hover behavior configuration
type HoverConfig struct {
	Enabled          bool
	HoverChance      float64
	HoverDurationMin int // milliseconds
	HoverDurationMax int // milliseconds
	WanderingEnabled bool
}

// NewHoverController creates a new hover controller
func NewHoverController(config HoverConfig) *HoverController {
	return &HoverController{
		rand:   rand.New(rand.NewSource(time.Now().UnixNano())),
		config: config,
	}
}

// MaybeHover randomly hovers over an element if enabled
func (hc *HoverController) MaybeHover(page *rod.Page, element *rod.Element) error {
	if !hc.config.Enabled {
		return nil
	}

	if hc.rand.Float64() >= hc.config.HoverChance {
		return nil
	}

	box, err := element.Box()
	if err != nil {
		return err
	}

	// Move to element center
	centerX := box.X + box.Width/2
	centerY := box.Y + box.Height/2

	if err := page.Mouse.MoveTo(centerX, centerY); err != nil {
		return err
	}

	// Hover for random duration
	hoverDuration := hc.config.HoverDurationMin + 
		hc.rand.Intn(hc.config.HoverDurationMax-hc.config.HoverDurationMin+1)
	time.Sleep(time.Duration(hoverDuration) * time.Millisecond)

	// Add slight wandering if enabled
	if hc.config.WanderingEnabled {
		if err := hc.wander(page, centerX, centerY); err != nil {
			return err
		}
	}

	return nil
}

// wander adds slight random movements while hovering
func (hc *HoverController) wander(page *rod.Page, centerX, centerY float64) error {
	wanderSteps := 2 + hc.rand.Intn(3) // 2-4 small movements
	
	for i := 0; i < wanderSteps; i++ {
		// Small random offset
		offsetX := (hc.rand.Float64() - 0.5) * 10 // -5 to +5 pixels
		offsetY := (hc.rand.Float64() - 0.5) * 10
		
		if err := page.Mouse.MoveTo(centerX+offsetX, centerY+offsetY); err != nil {
			return err
		}
		
		time.Sleep(time.Duration(50+hc.rand.Intn(100)) * time.Millisecond)
	}

	// Return to center
	return page.Mouse.MoveTo(centerX, centerY)
}

