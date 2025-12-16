package stealth

import (
	"math"
	"math/rand"
	"time"

	"github.com/go-rod/rod"
)

// ScrollingController handles human-like scrolling behavior
type ScrollingController struct {
	rand   *rand.Rand
	config ScrollingConfig
}

// ScrollingConfig contains scrolling behavior configuration
type ScrollingConfig struct {
	VariableSpeed     bool
	ScrollBackChance  float64
	ScrollDistanceMin int
	ScrollDistanceMax int
	ScrollDelayMin    time.Duration
	ScrollDelayMax    time.Duration
}

// NewScrollingController creates a new scrolling controller
func NewScrollingController(config ScrollingConfig) *ScrollingController {
	return &ScrollingController{
		rand:   rand.New(rand.NewSource(time.Now().UnixNano())),
		config: config,
	}
}

// ScrollDown scrolls down the page with human-like behavior
func (sc *ScrollingController) ScrollDown(page *rod.Page) error {
	distance := sc.randomScrollDistance()
	
	if sc.config.VariableSpeed {
		return sc.variableSpeedScroll(page, distance, false)
	}
	
	return page.Mouse.Scroll(0, distance, 1)
}

// ScrollUp scrolls up the page (scroll-back behavior)
func (sc *ScrollingController) ScrollUp(page *rod.Page) error {
	distance := sc.randomScrollDistance()
	
	if sc.config.VariableSpeed {
		return sc.variableSpeedScroll(page, -distance, false)
	}
	
	return page.Mouse.Scroll(0, -distance, 1)
}

// ScrollToElement scrolls to bring an element into view
func (sc *ScrollingController) ScrollToElement(page *rod.Page, element *rod.Element) error {
	// Calculate position
	box, err := element.Box()
	if err != nil {
		return err
	}

	// Scroll with acceleration/deceleration
	return sc.smoothScrollTo(page, int(box.Y))
}

// variableSpeedScroll performs scrolling with variable speed (acceleration/deceleration)
func (sc *ScrollingController) variableSpeedScroll(page *rod.Page, totalDistance int, scrollUp bool) error {
	if totalDistance == 0 {
		return nil
	}

	// Divide scroll into multiple steps with varying speeds
	numSteps := 3 + sc.rand.Intn(5) // 3-8 steps
	stepSize := totalDistance / numSteps
	remaining := totalDistance

	for i := 0; i < numSteps && remaining != 0; i++ {
		// Calculate speed multiplier (faster in middle, slower at start/end)
		progress := float64(i) / float64(numSteps-1)
		speedMultiplier := sc.getSpeedMultiplier(progress)

		currentStep := stepSize
		if i == numSteps-1 {
			currentStep = remaining // Last step takes remainder
		}

		adjustedStep := int(float64(currentStep) * speedMultiplier)
		if scrollUp {
			adjustedStep = -adjustedStep
		}

		if err := page.Mouse.Scroll(0, adjustedStep, 1); err != nil {
			return err
		}

		// Variable delay between scroll steps
		sc.config.ScrollDelayMin = sc.config.ScrollDelayMin / time.Duration(numSteps)
		sc.config.ScrollDelayMax = sc.config.ScrollDelayMax / time.Duration(numSteps)
		time.Sleep(sc.randomDelay(sc.config.ScrollDelayMin, sc.config.ScrollDelayMax))

		remaining -= currentStep
	}

	return nil
}

// smoothScrollTo smoothly scrolls to a target Y position
func (sc *ScrollingController) smoothScrollTo(page *rod.Page, targetY int) error {
	// Get current scroll position (approximation)
	currentY := 0

	// Scroll in steps with acceleration/deceleration
	steps := 10 + sc.rand.Intn(10) // 10-20 steps
	distance := targetY - currentY

	for i := 0; i < steps; i++ {
		progress := float64(i) / float64(steps)
		speedMultiplier := sc.getSpeedMultiplier(progress)

		stepDistance := int(float64(distance) / float64(steps) * speedMultiplier)
		if err := page.Mouse.Scroll(0, stepDistance, 1); err != nil {
			return err
		}

		time.Sleep(sc.randomDelay(sc.config.ScrollDelayMin, sc.config.ScrollDelayMax))
	}

	return nil
}

// MaybeScrollBack randomly decides to scroll back (simulating reading behavior)
func (sc *ScrollingController) MaybeScrollBack(page *rod.Page) error {
	if sc.rand.Float64() < sc.config.ScrollBackChance {
		return sc.ScrollUp(page)
	}
	return nil
}

// getSpeedMultiplier returns a speed multiplier based on scroll progress
// Simulates acceleration (faster in middle) and deceleration (slower at ends)
func (sc *ScrollingController) getSpeedMultiplier(progress float64) float64 {
	// Use a sine wave to create smooth acceleration/deceleration
	// This creates a natural feeling scroll
	return 0.5 + 0.5*math.Sin(progress*math.Pi)
}

// randomScrollDistance generates a random scroll distance
func (sc *ScrollingController) randomScrollDistance() int {
	return sc.config.ScrollDistanceMin + sc.rand.Intn(sc.config.ScrollDistanceMax-sc.config.ScrollDistanceMin+1)
}

// randomDelay generates a random delay
func (sc *ScrollingController) randomDelay(min, max time.Duration) time.Duration {
	if min >= max {
		return min
	}
	diff := max - min
	return min + time.Duration(sc.rand.Int63n(int64(diff)))
}

