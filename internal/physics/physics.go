package physics

// State は速度から決まるロケットの状態。
type State int

const (
	StateCrash       State = iota // v < 7.9
	StateOrbit                    // 7.9 ≤ v < 11.2
	StateEarthEscape              // 11.2 ≤ v < 16.7
	StateSolarEscape              // v ≥ 16.7
)

// DetermineState は速度（km/s）から State を返す純粋関数。
func DetermineState(velocity float64) State {
	switch {
	case velocity < 7.9:
		return StateCrash
	case velocity < 11.2:
		return StateOrbit
	case velocity < 16.7:
		return StateEarthEscape
	default:
		return StateSolarEscape
	}
}
