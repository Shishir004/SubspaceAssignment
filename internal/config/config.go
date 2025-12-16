package config

import (
	"fmt"
	"os"
	"time"

	"github.com/joho/godotenv"
	"gopkg.in/yaml.v3"
)

// Config holds all configuration for the application
type Config struct {
	LinkedIn    LinkedInConfig    `yaml:"linkedin"`
	Automation  AutomationConfig  `yaml:"automation"`
	AntiDetect  AntiDetectConfig  `yaml:"anti_detect"`
	Database    DatabaseConfig    `yaml:"database"`
	Logging     LoggingConfig     `yaml:"logging"`
}

// LinkedInConfig contains LinkedIn-specific settings
type LinkedInConfig struct {
	Email        string `yaml:"email" env:"LINKEDIN_EMAIL"`
	Password     string `yaml:"password" env:"LINKEDIN_PASSWORD"`
	BaseURL      string `yaml:"base_url" env:"LINKEDIN_BASE_URL"`
	CookiePath   string `yaml:"cookie_path" env:"LINKEDIN_COOKIE_PATH"`
}

// AutomationConfig contains automation behavior settings
type AutomationConfig struct {
	SearchQuery      SearchQueryConfig `yaml:"search_query"`
	DailyLimits      LimitsConfig      `yaml:"daily_limits"`
	MessageTemplate  string            `yaml:"message_template"`
	ConnectionNote   string            `yaml:"connection_note"`
	ActivityHours    ActivityHours     `yaml:"activity_hours"`
}

// SearchQueryConfig defines search parameters
type SearchQueryConfig struct {
	JobTitle string `yaml:"job_title"`
	Company  string `yaml:"company"`
	Location string `yaml:"location"`
	Keywords string `yaml:"keywords"`
}

// LimitsConfig defines rate limits
type LimitsConfig struct {
	ConnectionRequests int `yaml:"connection_requests"`
	Messages          int `yaml:"messages"`
}

// ActivityHours defines when the bot should operate
type ActivityHours struct {
	StartHour int `yaml:"start_hour"` // 0-23
	EndHour   int `yaml:"end_hour"`   // 0-23
	Timezone  string `yaml:"timezone"`
}

// AntiDetectConfig contains anti-detection settings
type AntiDetectConfig struct {
	MouseMovement      MouseConfig      `yaml:"mouse_movement"`
	Timing             TimingConfig     `yaml:"timing"`
	BrowserFingerprint BrowserConfig    `yaml:"browser_fingerprint"`
	Scrolling          ScrollingConfig  `yaml:"scrolling"`
	Typing             TypingConfig     `yaml:"typing"`
	Hovering           HoveringConfig   `yaml:"hovering"`
	RateLimiting       RateLimitConfig  `yaml:"rate_limiting"`
}

// MouseConfig contains mouse movement settings
type MouseConfig struct {
	BezierCurves      bool    `yaml:"bezier_curves"`
	Overshoot         bool    `yaml:"overshoot"`
	MicroCorrections  bool    `yaml:"micro_corrections"`
	SpeedMin          float64 `yaml:"speed_min"`
	SpeedMax          float64 `yaml:"speed_max"`
}

// TimingConfig contains timing randomization settings
type TimingConfig struct {
	ThinkTimeMin      time.Duration `yaml:"think_time_min"`
	ThinkTimeMax      time.Duration `yaml:"think_time_max"`
	ScrollDelayMin    time.Duration `yaml:"scroll_delay_min"`
	ScrollDelayMax    time.Duration `yaml:"scroll_delay_max"`
	ActionDelayMin    time.Duration `yaml:"action_delay_min"`
	ActionDelayMax    time.Duration `yaml:"action_delay_max"`
}

// BrowserConfig contains browser fingerprint settings
type BrowserConfig struct {
	UserAgent      string `yaml:"user_agent"`
	ViewportWidth  int    `yaml:"viewport_width"`
	ViewportHeight int    `yaml:"viewport_height"`
	Language       string `yaml:"language"`
	Platform       string `yaml:"platform"`
}

// ScrollingConfig contains scrolling behavior settings
type ScrollingConfig struct {
	VariableSpeed      bool          `yaml:"variable_speed"`
	ScrollBackChance   float64       `yaml:"scroll_back_chance"` // 0.0-1.0
	ScrollDistanceMin  int           `yaml:"scroll_distance_min"`
	ScrollDistanceMax  int           `yaml:"scroll_distance_max"`
	ScrollDelayMin     time.Duration `yaml:"scroll_delay_min"`
	ScrollDelayMax     time.Duration `yaml:"scroll_delay_max"`
}

// TypingConfig contains typing simulation settings
type TypingConfig struct {
	KeystrokeDelayMin  time.Duration `yaml:"keystroke_delay_min"`
	KeystrokeDelayMax  time.Duration `yaml:"keystroke_delay_max"`
	TypoChance         float64       `yaml:"typo_chance"` // 0.0-1.0
	BackspaceChance    float64       `yaml:"backspace_chance"` // 0.0-1.0
	VariableRhythm     bool          `yaml:"variable_rhythm"`
}

// HoveringConfig contains mouse hover settings
type HoveringConfig struct {
	Enabled             bool    `yaml:"enabled"`
	HoverChance         float64 `yaml:"hover_chance"` // 0.0-1.0
	HoverDurationMin    int     `yaml:"hover_duration_min"` // milliseconds
	HoverDurationMax    int     `yaml:"hover_duration_max"` // milliseconds
	WanderingEnabled    bool    `yaml:"wandering_enabled"`
}

// RateLimitConfig contains rate limiting settings
type RateLimitConfig struct {
	ConnectionCooldownMin time.Duration `yaml:"connection_cooldown_min"`
	ConnectionCooldownMax time.Duration `yaml:"connection_cooldown_max"`
	MessageCooldownMin    time.Duration `yaml:"message_cooldown_min"`
	MessageCooldownMax    time.Duration `yaml:"message_cooldown_max"`
	DailyResetHour        int           `yaml:"daily_reset_hour"` // 0-23
}

// DatabaseConfig contains database settings
type DatabaseConfig struct {
	Path string `yaml:"path" env:"DB_PATH"`
}

// LoggingConfig contains logging settings
type LoggingConfig struct {
	Level  string `yaml:"level" env:"LOG_LEVEL"`
	Format string `yaml:"format"` // json, text
}

// LoadConfig loads configuration from file and environment variables
func LoadConfig() (*Config, error) {
	// Load .env file if it exists
	_ = godotenv.Load()

	// Default configuration
	config := &Config{
		LinkedIn: LinkedInConfig{
			BaseURL:    "https://www.linkedin.com",
			CookiePath: "./cookies.json",
		},
		Automation: AutomationConfig{
			DailyLimits: LimitsConfig{
				ConnectionRequests: 20,
				Messages:          10,
			},
			MessageTemplate: "Hi {{Name}}, thanks for connecting! I'd love to learn more about your work at {{Company}}.",
			ConnectionNote:  "Hi, I'd love to connect and learn from your experience!",
			ActivityHours: ActivityHours{
				StartHour: 9,
				EndHour:   17,
				Timezone:  "UTC",
			},
		},
		AntiDetect: AntiDetectConfig{
			MouseMovement: MouseConfig{
				BezierCurves:     true,
				Overshoot:        true,
				MicroCorrections: true,
				SpeedMin:         0.5,
				SpeedMax:         2.5,
			},
			Timing: TimingConfig{
				ThinkTimeMin:   2 * time.Second,
				ThinkTimeMax:   8 * time.Second,
				ScrollDelayMin: 100 * time.Millisecond,
				ScrollDelayMax: 500 * time.Millisecond,
				ActionDelayMin: 500 * time.Millisecond,
				ActionDelayMax: 3 * time.Second,
			},
			BrowserFingerprint: BrowserConfig{
				ViewportWidth:  1920,
				ViewportHeight: 1080,
				Language:       "en-US",
				Platform:       "Win32",
			},
			Scrolling: ScrollingConfig{
				VariableSpeed:     true,
				ScrollBackChance:  0.1,
				ScrollDistanceMin: 100,
				ScrollDistanceMax: 500,
				ScrollDelayMin:    50 * time.Millisecond,
				ScrollDelayMax:    200 * time.Millisecond,
			},
			Typing: TypingConfig{
				KeystrokeDelayMin: 50 * time.Millisecond,
				KeystrokeDelayMax: 200 * time.Millisecond,
				TypoChance:        0.05,
				BackspaceChance:   0.03,
				VariableRhythm:    true,
			},
			Hovering: HoveringConfig{
				Enabled:          true,
				HoverChance:      0.3,
				HoverDurationMin: 200,
				HoverDurationMax: 800,
				WanderingEnabled: true,
			},
			RateLimiting: RateLimitConfig{
				ConnectionCooldownMin: 30 * time.Second,
				ConnectionCooldownMax: 120 * time.Second,
				MessageCooldownMin:    10 * time.Second,
				MessageCooldownMax:    30 * time.Second,
				DailyResetHour:        0,
			},
		},
		Database: DatabaseConfig{
			Path: "./automation.db",
		},
		Logging: LoggingConfig{
			Level:  "INFO",
			Format: "text",
		},
	}

	// Load from config.yaml if exists
	if data, err := os.ReadFile("config.yaml"); err == nil {
		if err := yaml.Unmarshal(data, config); err != nil {
			return nil, fmt.Errorf("failed to parse config.yaml: %w", err)
		}
	}

	// Override with environment variables
	if email := os.Getenv("LINKEDIN_EMAIL"); email != "" {
		config.LinkedIn.Email = email
	}
	if password := os.Getenv("LINKEDIN_PASSWORD"); password != "" {
		config.LinkedIn.Password = password
	}
	if dbPath := os.Getenv("DB_PATH"); dbPath != "" {
		config.Database.Path = dbPath
	}
	if logLevel := os.Getenv("LOG_LEVEL"); logLevel != "" {
		config.Logging.Level = logLevel
	}

	// Validate required fields
	if config.LinkedIn.Email == "" {
		return nil, fmt.Errorf("LINKEDIN_EMAIL is required")
	}
	if config.LinkedIn.Password == "" {
		return nil, fmt.Errorf("LINKEDIN_PASSWORD is required")
	}

	return config, nil
}

