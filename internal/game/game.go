package game

import (
	"math"

	"github.com/frappuccino2316/golang-escape-from-gravity/internal/physics"
)

const (
	BaseAngularVelocity = math.Pi / 2 // rad/s（1周 = 4秒）
	InitialVelocity     = 8.0
)

// MultiplierSteps は f キーで順に切り替わる倍率リスト。
var MultiplierSteps = []int{1, 2, 5, 10, 50, 100, 500, 1000}

// GameState はゲーム全体の状態。各操作は新しい値を返す（イミュータブル）。
type GameState struct {
	Velocity        float64
	MultiplierIndex int
	Angle           float64 // ラジアン（0 = 12時方向）
	State           physics.State
}

func NewGameState() GameState {
	v := InitialVelocity
	return GameState{
		Velocity:        v,
		MultiplierIndex: 0,
		Angle:           0,
		State:           physics.DetermineState(v),
	}
}

func (g GameState) Multiplier() int {
	return MultiplierSteps[g.MultiplierIndex]
}

// IncrementVelocity は速度を +1km/s して状態を更新する。
func (g GameState) IncrementVelocity() GameState {
	g.Velocity += 1.0
	g.State = physics.DetermineState(g.Velocity)
	return g
}

// IncrementMultiplier は倍率を次のステップに進める（上限で頭打ち）。
func (g GameState) IncrementMultiplier() GameState {
	if g.MultiplierIndex < len(MultiplierSteps)-1 {
		g.MultiplierIndex++
	}
	return g
}

// Tick は dt 秒分の角度変化を加算する。
func (g GameState) Tick(dt float64) GameState {
	g.Angle += BaseAngularVelocity * float64(g.Multiplier()) * dt
	g.Angle = math.Mod(g.Angle, 2*math.Pi)
	return g
}
