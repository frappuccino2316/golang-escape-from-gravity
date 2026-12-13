package game

import (
	"math"
	"testing"

	"github.com/frappuccino2316/golang-escape-from-gravity/internal/physics"
)

const floatTolerance = 1e-9

func TestNewGameState(t *testing.T) {
	tests := []struct {
		name           string
		wantVelocity   float64
		wantMultiplier int
		wantAngle      float64
		wantState      physics.State
	}{
		// TC-G-01: 初期速度
		{"initial velocity", InitialVelocity, 1, 0, physics.StateOrbit},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := NewGameState()
			if g.Velocity != tt.wantVelocity {
				t.Errorf("Velocity = %v, want %v", g.Velocity, tt.wantVelocity)
			}
			if g.Multiplier() != tt.wantMultiplier {
				t.Errorf("Multiplier = %v, want %v", g.Multiplier(), tt.wantMultiplier)
			}
			if g.Angle != tt.wantAngle {
				t.Errorf("Angle = %v, want %v", g.Angle, tt.wantAngle)
			}
			if g.State != tt.wantState {
				t.Errorf("State = %v, want %v", g.State, tt.wantState)
			}
		})
	}
}

func TestNewGameStateMultiplierIndex(t *testing.T) {
	// TC-G-02: 初期 MultiplierIndex = 0
	g := NewGameState()
	if g.MultiplierIndex != 0 {
		t.Errorf("MultiplierIndex = %v, want 0", g.MultiplierIndex)
	}
}

func TestNewGameStateAngle(t *testing.T) {
	// TC-G-03: 初期 Angle = 0
	g := NewGameState()
	if g.Angle != 0 {
		t.Errorf("Angle = %v, want 0", g.Angle)
	}
}

func TestNewGameStateState(t *testing.T) {
	// TC-G-04: 初期 State = StateOrbit（v=8.0）
	g := NewGameState()
	if g.State != physics.StateOrbit {
		t.Errorf("State = %v, want StateOrbit", g.State)
	}
}

func TestIncrementVelocity(t *testing.T) {
	tests := []struct {
		name         string
		initialV     float64
		count        int
		wantVelocity float64
		wantState    physics.State
	}{
		// TC-G-05: 周回中に +1
		{"orbit increment", 8.0, 1, 9.0, physics.StateOrbit},
		// TC-G-06: 周回→地球脱出の境界
		{"orbit to earth escape", 11.0, 1, 12.0, physics.StateEarthEscape},
		// TC-G-07: 地球脱出→太陽系脱出の境界
		{"earth escape to solar", 16.0, 1, 17.0, physics.StateSolarEscape},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := NewGameState()
			g.Velocity = tt.initialV
			g.State = physics.DetermineState(tt.initialV)
			for i := 0; i < tt.count; i++ {
				g = g.IncrementVelocity()
			}
			if math.Abs(g.Velocity-tt.wantVelocity) > floatTolerance {
				t.Errorf("Velocity = %v, want %v", g.Velocity, tt.wantVelocity)
			}
			if g.State != tt.wantState {
				t.Errorf("State = %v, want %v", g.State, tt.wantState)
			}
		})
	}
}

func TestIncrementVelocityPreservesAngle(t *testing.T) {
	// TC-G-08: IncrementVelocity は Angle を変えない
	g := NewGameState()
	g.Angle = 1.0
	g = g.IncrementVelocity()
	if math.Abs(g.Angle-1.0) > floatTolerance {
		t.Errorf("Angle changed: got %v, want 1.0", g.Angle)
	}
}

func TestIncrementMultiplier(t *testing.T) {
	tests := []struct {
		name       string
		startIndex int
		count      int
		wantMul    int
	}{
		// TC-G-09: 1x → 2x
		{"1x to 2x", 0, 1, 2},
		// TC-G-10: 連続で 1000x まで到達
		{"reach 1000x", 0, len(MultiplierSteps) - 1, 1000},
		// TC-G-11: 1000x で上限頭打ち
		{"cap at 1000x", len(MultiplierSteps) - 1, 1, 1000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := NewGameState()
			g.MultiplierIndex = tt.startIndex
			for i := 0; i < tt.count; i++ {
				g = g.IncrementMultiplier()
			}
			if g.Multiplier() != tt.wantMul {
				t.Errorf("Multiplier = %v, want %v", g.Multiplier(), tt.wantMul)
			}
		})
	}
}

func TestTick(t *testing.T) {
	// TC-G-12: 1x で Tick(1.0s) → Angle = π/2
	g := NewGameState()
	g = g.Tick(1.0)
	wantAngle := math.Pi / 2
	if math.Abs(g.Angle-wantAngle) > floatTolerance {
		t.Errorf("TC-G-12: Angle = %v, want %v", g.Angle, wantAngle)
	}
}

func TestTickMultiplierDoubles(t *testing.T) {
	// TC-G-13: 2x は 1x の 2 倍の角度変化
	g1 := NewGameState()
	g1 = g1.Tick(1.0)
	angle1x := g1.Angle

	g2 := NewGameState()
	g2.MultiplierIndex = 1 // 2x
	g2 = g2.Tick(1.0)
	angle2x := g2.Angle

	if math.Abs(angle2x-2*angle1x) > floatTolerance {
		t.Errorf("TC-G-13: 2x angle %v != 2 * 1x angle %v", angle2x, angle1x)
	}
}

func TestTickAngleNormalization(t *testing.T) {
	// TC-G-14: Angle が 2π を超えたとき正規化される
	g := NewGameState()
	g.Angle = 6.0
	// dt=1.0, 1x: Δangle = π/2 ≈ 1.571 → new = 7.571 > 2π (6.283)
	g = g.Tick(1.0)
	if g.Angle < 0 || g.Angle >= 2*math.Pi {
		t.Errorf("TC-G-14: Angle %v not in [0, 2π)", g.Angle)
	}
}
