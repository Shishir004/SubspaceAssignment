package stealth

import (
	"math"
	"math/rand"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/input"
)

// MouseController handles human-like mouse movements
type MouseController struct {
	rand     *rand.Rand
	config   MouseConfig
}

// MouseConfig contains mouse movement configuration
type MouseConfig struct {
	BezierCurves     bool
	Overshoot        bool
	MicroCorrections bool
	SpeedMin         float64
	SpeedMax         float64
}

// NewMouseController creates a new mouse controller
func NewMouseController(config MouseConfig) *MouseController {
	return &MouseController{
		rand:   rand.New(rand.NewSource(time.Now().UnixNano())),
		config: config,
	}
}

// MoveTo moves the mouse to a target point using Bézier curves and human-like movement
func (mc *MouseController) MoveTo(page *rod.Page, targetX, targetY float64) error {
	if !mc.config.BezierCurves {
		// Simple linear movement if Bezier curves disabled
		return page.Mouse.MoveTo(targetX, targetY)
	}

	// Get current mouse position
	// Note: Rod doesn't provide direct mouse position, so we'll use approximation
	currentX := 0.0
	currentY := 0.0

	// Generate control points for Bézier curve
	points := mc.generateBezierPoints(currentX, currentY, targetX, targetY)
	
	// Move through the curve
	for i := 1; i < len(points); i++ {
		delay := mc.randomDelay(mc.config.SpeedMin, mc.config.SpeedMax)
		time.Sleep(time.Duration(delay * float64(time.Millisecond)))
		
		if err := page.Mouse.MoveTo(points[i].X, points[i].Y); err != nil {
			return err
		}
	}

	// Add overshoot if enabled
	if mc.config.Overshoot {
		mc.overshoot(page, targetX, targetY)
	}

	// Add micro-corrections if enabled
	if mc.config.MicroCorrections {
		mc.microCorrections(page, targetX, targetY)
	}

	return nil
}

// Point represents a 2D coordinate
type Point struct {
	X, Y float64
}

// generateBezierPoints generates points along a Bézier curve from start to end
func (mc *MouseController) generateBezierPoints(startX, startY, endX, endY float64) []Point {
	// Create control points for a cubic Bézier curve
	dx := endX - startX
	dy := endY - startY
	
	// Random control points to create natural curves
	cp1X := startX + dx*mc.randomFloat(0.2, 0.4) + mc.randomFloat(-50, 50)
	cp1Y := startY + dy*mc.randomFloat(0.2, 0.4) + mc.randomFloat(-50, 50)
	cp2X := startX + dx*mc.randomFloat(0.6, 0.8) + mc.randomFloat(-50, 50)
	cp2Y := startY + dy*mc.randomFloat(0.6, 0.8) + mc.randomFloat(-50, 50)

	// Generate points along the curve
	numPoints := 20 + mc.rand.Intn(20) // 20-40 points for smoothness
	points := make([]Point, numPoints)

	for i := 0; i < numPoints; i++ {
		t := float64(i) / float64(numPoints-1)
		points[i] = mc.bezierPoint(startX, startY, cp1X, cp1Y, cp2X, cp2Y, endX, endY, t)
	}

	return points
}

// bezierPoint calculates a point on a cubic Bézier curve
func (mc *MouseController) bezierPoint(x0, y0, x1, y1, x2, y2, x3, y3, t float64) Point {
	oneMinusT := 1 - t
	oneMinusTSquared := oneMinusT * oneMinusT
	oneMinusTCubed := oneMinusTSquared * oneMinusT
	tSquared := t * t
	tCubed := tSquared * t

	x := oneMinusTCubed*x0 + 3*oneMinusTSquared*t*x1 + 3*oneMinusT*tSquared*x2 + tCubed*x3
	y := oneMinusTCubed*y0 + 3*oneMinusTSquared*t*y1 + 3*oneMinusT*tSquared*y2 + tCubed*y3

	return Point{X: x, Y: y}
}

// overshoot adds a slight overshoot beyond the target, then corrects
func (mc *MouseController) overshoot(page *rod.Page, targetX, targetY float64) {
	overshootDistance := mc.randomFloat(5, 15)
	angle := mc.randomFloat(0, 2*math.Pi)
	
	overshootX := targetX + math.Cos(angle)*overshootDistance
	overshootY := targetY + math.Sin(angle)*overshootDistance
	
	_ = page.Mouse.MoveTo(overshootX, overshootY)
	time.Sleep(time.Duration(mc.randomFloat(10, 30)) * time.Millisecond)
	_ = page.Mouse.MoveTo(targetX, targetY)
}

// microCorrections adds small random movements near the target
func (mc *MouseController) microCorrections(page *rod.Page, targetX, targetY float64) {
	numCorrections := 1 + mc.rand.Intn(2) // 1-3 corrections
	
	for i := 0; i < numCorrections; i++ {
		correctionX := targetX + mc.randomFloat(-3, 3)
		correctionY := targetY + mc.randomFloat(-3, 3)
		_ = page.Mouse.MoveTo(correctionX, correctionY)
		time.Sleep(time.Duration(mc.randomFloat(20, 50)) * time.Millisecond)
	}
	
	_ = page.Mouse.MoveTo(targetX, targetY)
}

// Click performs a human-like click with mouse movement
func (mc *MouseController) Click(page *rod.Page, x, y float64) error {
	// Move to position first
	if err := mc.MoveTo(page, x, y); err != nil {
		return err
	}
	
	// Small delay before clicking
	time.Sleep(time.Duration(mc.randomFloat(50, 150)) * time.Millisecond)
	
	return page.Mouse.Click(input.ButtonLeft)
}

// randomFloat generates a random float between min and max
func (mc *MouseController) randomFloat(min, max float64) float64 {
	return min + mc.rand.Float64()*(max-min)
}

// randomDelay generates a random delay based on speed configuration
func (mc *MouseController) randomDelay(speedMin, speedMax float64) float64 {
	// Inverse relationship: higher speed = lower delay
	speed := speedMin + mc.rand.Float64()*(speedMax-speedMin)
	return 1000.0 / speed // Convert speed to delay in milliseconds
}

