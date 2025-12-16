package stealth

import (
	"sync"
	"time"
)

// RateLimiter handles rate limiting and throttling
type RateLimiter struct {
	mu                   sync.Mutex
	connectionCooldown   time.Time
	messageCooldown      time.Time
	connectionCount      int
	messageCount         int
	dailyResetHour       int
	lastResetDate        time.Time
	config               RateLimitConfig
}

// RateLimitConfig contains rate limiting configuration
type RateLimitConfig struct {
	ConnectionCooldownMin time.Duration
	ConnectionCooldownMax time.Duration
	MessageCooldownMin    time.Duration
	MessageCooldownMax    time.Duration
	DailyResetHour        int
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(config RateLimitConfig) *RateLimiter {
	return &RateLimiter{
		config:        config,
		lastResetDate: time.Now(),
	}
}

// WaitForConnectionCooldown waits for the connection cooldown period
func (rl *RateLimiter) WaitForConnectionCooldown() {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	if now.Before(rl.connectionCooldown) {
		waitTime := rl.connectionCooldown.Sub(now)
		time.Sleep(waitTime)
	}

	// Set next cooldown
	cooldown := rl.randomDuration(rl.config.ConnectionCooldownMin, rl.config.ConnectionCooldownMax)
	rl.connectionCooldown = time.Now().Add(cooldown)
}

// WaitForMessageCooldown waits for the message cooldown period
func (rl *RateLimiter) WaitForMessageCooldown() {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	if now.Before(rl.messageCooldown) {
		waitTime := rl.messageCooldown.Sub(now)
		time.Sleep(waitTime)
	}

	// Set next cooldown
	cooldown := rl.randomDuration(rl.config.MessageCooldownMin, rl.config.MessageCooldownMax)
	rl.messageCooldown = time.Now().Add(cooldown)
}

// CheckAndResetDailyLimits checks if daily limits should be reset
func (rl *RateLimiter) CheckAndResetDailyLimits() {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	
	// Check if we've crossed the reset hour threshold
	if now.Hour() >= rl.config.DailyResetHour && 
		rl.lastResetDate.Day() != now.Day() {
		rl.connectionCount = 0
		rl.messageCount = 0
		rl.lastResetDate = now
	}
}

// IncrementConnectionCount increments the connection count
func (rl *RateLimiter) IncrementConnectionCount() {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	rl.connectionCount++
}

// IncrementMessageCount increments the message count
func (rl *RateLimiter) IncrementMessageCount() {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	rl.messageCount++
}

// GetConnectionCount returns the current connection count
func (rl *RateLimiter) GetConnectionCount() int {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	return rl.connectionCount
}

// GetMessageCount returns the current message count
func (rl *RateLimiter) GetMessageCount() int {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	return rl.messageCount
}

// randomDuration generates a random duration between min and max
func (rl *RateLimiter) randomDuration(min, max time.Duration) time.Duration {
	if min >= max {
		return min
	}
	diff := max - min
	nanos := diff.Nanoseconds()
	if nanos <= 0 {
		return min
	}
	// Use modulo for random value (seeded randomness would be better but simple for now)
	randomValue := time.Now().UnixNano() % nanos
	if randomValue < 0 {
		randomValue = -randomValue
	}
	return min + time.Duration(randomValue)
}

