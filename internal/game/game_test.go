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

// --- シーン遷移テスト ---

func TestNewGameStateScene(t *testing.T) {
	// TC-G-15: 初期シーン = SceneEarth、遷移なし
	g := NewGameState()
	if g.Scene != SceneEarth {
		t.Errorf("Scene = %v, want SceneEarth", g.Scene)
	}
	if g.TargetScene != SceneEarth {
		t.Errorf("TargetScene = %v, want SceneEarth", g.TargetScene)
	}
	if g.IsTransitioning() {
		t.Errorf("should not be transitioning initially")
	}
}

func TestIncrementVelocityTriggersEarthToSolar(t *testing.T) {
	// TC-G-16: v が 11.2 を超えたとき TargetScene = SceneSolar、遷移開始
	g := NewGameState()
	g.Velocity = 11.0
	g.State = physics.DetermineState(11.0)
	g = g.IncrementVelocity() // → 12.0, StateEarthEscape
	if g.TargetScene != SceneSolar {
		t.Errorf("TargetScene = %v, want SceneSolar", g.TargetScene)
	}
	if g.TransitionTick != 1 {
		t.Errorf("TransitionTick = %v, want 1", g.TransitionTick)
	}
	if !g.IsTransitioning() {
		t.Errorf("should be transitioning after crossing 11.2")
	}
}

func TestIncrementVelocityTriggersGalaxy(t *testing.T) {
	// TC-G-17: v が 16.7 を超えたとき TargetScene = SceneGalaxy
	g := NewGameState()
	g.Velocity = 16.0
	g.State = physics.DetermineState(16.0)
	g.Scene = SceneSolar
	g.TargetScene = SceneSolar
	g = g.IncrementVelocity() // → 17.0, StateSolarEscape
	if g.TargetScene != SceneGalaxy {
		t.Errorf("TargetScene = %v, want SceneGalaxy", g.TargetScene)
	}
}

func TestTickAdvancesTransition(t *testing.T) {
	// TC-G-18: 遷移中に Tick すると TransitionTick が増加する
	g := NewGameState()
	g.Velocity = 11.0
	g.State = physics.DetermineState(11.0)
	g = g.IncrementVelocity() // TransitionTick = 1
	g = g.Tick(0.05)
	if g.TransitionTick != 2 {
		t.Errorf("TransitionTick = %v, want 2", g.TransitionTick)
	}
	if g.Scene != SceneEarth {
		t.Errorf("Scene should still be SceneEarth during transition")
	}
}

func TestIncrementVelocityTriggersVoid(t *testing.T) {
	// TC-G-20: v が 30.0 を超えたとき TargetScene = SceneVoid
	g := NewGameState()
	g.Velocity = 29.0
	g.State = physics.DetermineState(29.0)
	g.Scene = SceneGalaxy
	g.TargetScene = SceneGalaxy
	g = g.IncrementVelocity() // → 30.0, StateBeyondGalaxy
	if g.TargetScene != SceneVoid {
		t.Errorf("TargetScene = %v, want SceneVoid", g.TargetScene)
	}
}

func TestVoidTickIncrements(t *testing.T) {
	// TC-G-21: SceneVoid のとき Tick が VoidTick を増加させる
	g := NewGameState()
	g.Scene = SceneVoid
	g.TargetScene = SceneVoid
	g = g.Tick(0.05)
	if g.VoidTick != 1 {
		t.Errorf("VoidTick = %v, want 1", g.VoidTick)
	}
}

func TestVoidTickDoesNotIncrementOutsideVoid(t *testing.T) {
	// TC-G-22: SceneVoid 以外では VoidTick が増加しない
	g := NewGameState() // SceneEarth
	g = g.Tick(0.05)
	if g.VoidTick != 0 {
		t.Errorf("VoidTick = %v, want 0 outside SceneVoid", g.VoidTick)
	}
}

func TestTickCompletesTransition(t *testing.T) {
	// TC-G-19: TransitionDuration tick 後に Scene が TargetScene になる
	g := NewGameState()
	g.Velocity = 11.0
	g.State = physics.DetermineState(11.0)
	g = g.IncrementVelocity() // TransitionTick = 1, TargetScene = Solar
	for i := 0; i <= TransitionDuration; i++ {
		g = g.Tick(0.05)
	}
	if g.Scene != SceneSolar {
		t.Errorf("Scene = %v, want SceneSolar after transition", g.Scene)
	}
	if g.IsTransitioning() {
		t.Errorf("should not be transitioning after completion")
	}
	if g.TransitionTick != 0 {
		t.Errorf("TransitionTick = %v, want 0 after completion", g.TransitionTick)
	}
}
