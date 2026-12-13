package game

import (
	"math"

	"github.com/frappuccino2316/golang-escape-from-gravity/internal/physics"
)

const (
	BaseAngularVelocity = math.Pi / 2 // rad/s（1周 = 4秒）
	InitialVelocity     = 8.0
	TransitionDuration  = 30 // tick数（約1.5秒 @50ms/tick）
)

// Scene は現在の表示シーン（物理 State と分離）。
type Scene int

const (
	SceneEarth  Scene = iota // 地球周回
	SceneSolar               // 太陽系
	SceneGalaxy              // 銀河系
	SceneVoid                // 銀河系脱出（虚無）
)

// MultiplierSteps は f キーで順に切り替わる倍率リスト。
var MultiplierSteps = []int{1, 2, 5, 10, 50, 100, 500, 1000}

// GameState はゲーム全体の状態。各操作は新しい値を返す（イミュータブル）。
type GameState struct {
	Velocity        float64
	MultiplierIndex int
	Angle           float64 // ラジアン（0 = 12時方向）
	State           physics.State
	Scene           Scene // 現在描画しているシーン
	TargetScene     Scene // 遷移先シーン（Scene と一致すれば遷移なし）
	TransitionTick  int   // 遷移アニメーションの進行カウント
	VoidTick        int   // SceneVoid でのロケット漂流カウント
}

// sceneFor は physics.State からあるべき Scene を返す。
func sceneFor(s physics.State) Scene {
	switch s {
	case physics.StateEarthEscape:
		return SceneSolar
	case physics.StateSolarEscape:
		return SceneGalaxy
	case physics.StateBeyondGalaxy:
		return SceneVoid
	default:
		return SceneEarth
	}
}

func NewGameState() GameState {
	v := InitialVelocity
	return GameState{
		Velocity:        v,
		MultiplierIndex: 0,
		Angle:           0,
		State:           physics.DetermineState(v),
		Scene:           SceneEarth,
		TargetScene:     SceneEarth,
		TransitionTick:  0,
		VoidTick:        0,
	}
}

func (g GameState) Multiplier() int {
	return MultiplierSteps[g.MultiplierIndex]
}

// IncrementVelocity は速度を +1km/s して状態を更新する。
// シーン変更が必要なら遷移を開始する。
func (g GameState) IncrementVelocity() GameState {
	g.Velocity += 1.0
	g.State = physics.DetermineState(g.Velocity)
	if newTarget := sceneFor(g.State); newTarget != g.TargetScene {
		g.TargetScene = newTarget
		g.TransitionTick = 1
	}
	return g
}

// IncrementMultiplier は倍率を次のステップに進める（上限で頭打ち）。
func (g GameState) IncrementMultiplier() GameState {
	if g.MultiplierIndex < len(MultiplierSteps)-1 {
		g.MultiplierIndex++
	}
	return g
}

// Tick は dt 秒分の角度変化を加算し、遷移・漂流を進める。
func (g GameState) Tick(dt float64) GameState {
	g.Angle += BaseAngularVelocity * float64(g.Multiplier()) * dt
	g.Angle = math.Mod(g.Angle, 2*math.Pi)
	if g.Scene != g.TargetScene {
		g.TransitionTick++
		if g.TransitionTick > TransitionDuration {
			g.Scene = g.TargetScene
			g.TransitionTick = 0
		}
	}
	if g.Scene == SceneVoid {
		g.VoidTick++
	}
	return g
}

// IsTransitioning はシーン遷移アニメーション中かどうかを返す。
func (g GameState) IsTransitioning() bool {
	return g.Scene != g.TargetScene
}
