package stealth

import (
	"math"
	"math/rand"
	"time"
)

// TimingController handles randomized timing patterns
type TimingController struct {
	rand   *rand.Rand
	config TimingConfig
}

// TimingConfig contains timing configuration
type TimingConfig struct {
	ThinkTimeMin   time.Duration
	ThinkTimeMax   time.Duration
	ScrollDelayMin time.Duration
	ScrollDelayMax time.Duration
	ActionDelayMin time.Duration
	ActionDelayMax time.Duration
}

// NewTimingController creates a new timing controller
func NewTimingController(config TimingConfig) *TimingController {
	return &TimingController{
		rand:   rand.New(rand.NewSource(time.Now().UnixNano())),
		config: config,
	}
}

// ThinkTime waits for a randomized "thinking" period
func (tc *TimingController) ThinkTime() {
	tc.RandomDelay(tc.config.ThinkTimeMin, tc.config.ThinkTimeMax)
}

// ScrollDelay waits for a randomized scroll delay
func (tc *TimingController) ScrollDelay() {
	tc.RandomDelay(tc.config.ScrollDelayMin, tc.config.ScrollDelayMax)
}

// ActionDelay waits for a randomized action delay
func (tc *TimingController) ActionDelay() {
	tc.RandomDelay(tc.config.ActionDelayMin, tc.config.ActionDelayMax)
}

// RandomDelay waits for a random duration between min and max
func (tc *TimingController) RandomDelay(min, max time.Duration) {
	if min >= max {
		time.Sleep(min)
		return
	}

	// Use a normal distribution with slight bias towards longer times
	// to simulate more human-like behavior (humans tend to take slightly longer)
	delay := tc.normalDistributedDelay(min, max)
	time.Sleep(delay)
}

// normalDistributedDelay generates a delay using normal distribution
// This creates more realistic timing patterns than uniform distribution
func (tc *TimingController) normalDistributedDelay(min, max time.Duration) time.Duration {
	mean := float64(min+max) / 2.0
	stdDev := float64(max-min) / 6.0 // 3-sigma rule

	// Generate normally distributed value
	value := tc.rand.NormFloat64()*stdDev + mean

	// Clamp to min/max range
	if value < float64(min) {
		value = float64(min)
	}
	if value > float64(max) {
		value = float64(max)
	}

	return time.Duration(value)
}

// VariableSpeedDelay generates a delay that varies based on a speed multiplier
func (tc *TimingController) VariableSpeedDelay(baseMin, baseMax time.Duration, speedMultiplier float64) {
	if speedMultiplier <= 0 {
		speedMultiplier = 1.0
	}

	adjustedMin := time.Duration(float64(baseMin) / speedMultiplier)
	adjustedMax := time.Duration(float64(baseMax) / speedMultiplier)
	
	tc.RandomDelay(adjustedMin, adjustedMax)
}

