package stealth

import (
	"math/rand"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/input"
)

// TypingController handles human-like typing simulation
type TypingController struct {
	rand   *rand.Rand
	config TypingConfig
}

// TypingConfig contains typing simulation configuration
type TypingConfig struct {
	KeystrokeDelayMin time.Duration
	KeystrokeDelayMax time.Duration
	TypoChance        float64
	BackspaceChance   float64
	VariableRhythm    bool
}

// NewTypingController creates a new typing controller
func NewTypingController(config TypingConfig) *TypingController {
	return &TypingController{
		rand:   rand.New(rand.NewSource(time.Now().UnixNano())),
		config: config,
	}
}

// Type types text with human-like behavior including typos and corrections
func (tc *TypingController) Type(element *rod.Element, text string) error {
	if err := element.Focus(); err != nil {
		return err
	}

	// Clear existing content
	if err := element.SelectAllText(); err == nil {
		tc.randomDelay(tc.config.KeystrokeDelayMin, tc.config.KeystrokeDelayMax)
		_ = element.Input("")
	}

	// Type character by character
	for i, char := range text {
		// Check if we should introduce a typo
		if tc.config.TypoChance > 0 && tc.rand.Float64() < tc.config.TypoChance {
			if err := tc.introduceTypo(element, char); err != nil {
				return err
			}
			continue
		}

		// Type the character
		charStr := string(char)
		if err := element.Input(charStr); err != nil {
			return err
		}

		// Variable rhythm delay
		delay := tc.getKeystrokeDelay(i, len(text))
		time.Sleep(delay)
	}

	return nil
}

// introduceTypo introduces a typo and corrects it (simulating human behavior)
func (tc *TypingController) introduceTypo(element *rod.Element, correctChar rune) error {
	// Generate a typo (adjacent key on keyboard)
	typo := tc.generateTypo(correctChar)
	
	// Type the typo
	if err := element.Input(string(typo)); err != nil {
		return err
	}

	// Pause (realizing the mistake)
	tc.randomDelay(tc.config.KeystrokeDelayMin*2, tc.config.KeystrokeDelayMax*3)
	time.Sleep(time.Duration(200+tc.rand.Intn(300)) * time.Millisecond)

	// Correct with backspace
	if err := element.KeyPress(input.Backspace); err != nil {
		return err
	}

	tc.randomDelay(tc.config.KeystrokeDelayMin, tc.config.KeystrokeDelayMax)

	// Type the correct character
	return element.Input(string(correctChar))
}

// generateTypo generates a common typo for a given character
func (tc *TypingController) generateTypo(char rune) rune {
	charStr := strings.ToLower(string(char))
	
	// Common keyboard layout typos
	typoMap := map[string]string{
		"a": "s", "s": "a", "d": "f", "f": "d",
		"q": "w", "w": "q", "e": "r", "r": "e",
		"t": "y", "y": "t", "u": "i", "i": "u",
		"o": "p", "p": "o",
		"z": "x", "x": "z", "c": "v", "v": "c",
		"b": "n", "n": "b",
	}

	if replacement, ok := typoMap[charStr]; ok {
		if tc.rand.Float64() < 0.5 {
			return []rune(replacement)[0]
		}
	}

	// Random adjacent character if no specific typo mapping
	offset := -1 + tc.rand.Intn(3) // -1, 0, or 1
	return char + rune(offset)
}

// getKeystrokeDelay returns a delay for typing a keystroke
func (tc *TypingController) getKeystrokeDelay(currentIndex, totalLength int) time.Duration {
	if !tc.config.VariableRhythm {
		return tc.randomDelay(tc.config.KeystrokeDelayMin, tc.config.KeystrokeDelayMax)
	}

	// Simulate variable typing rhythm:
	// - Faster at start (warming up)
	// - Consistent in middle
	// - Slightly slower at end (thinking about what to type next)
	progress := float64(currentIndex) / float64(totalLength)
	
	var multiplier float64
	if progress < 0.1 {
		multiplier = 0.8 // Faster at start
	} else if progress > 0.9 {
		multiplier = 1.2 // Slower at end
	} else {
		multiplier = 1.0 + (tc.rand.Float64()-0.5)*0.3 // Slight variation
	}

	baseDelay := tc.randomDelay(tc.config.KeystrokeDelayMin, tc.config.KeystrokeDelayMax)
	return time.Duration(float64(baseDelay) * multiplier)
}

// randomDelay generates a random delay
func (tc *TypingController) randomDelay(min, max time.Duration) time.Duration {
	if min >= max {
		return min
	}
	diff := max - min
	return min + time.Duration(tc.rand.Int63n(int64(diff)))
}

