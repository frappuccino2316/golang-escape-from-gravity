package physics

import "testing"

func TestDetermineState(t *testing.T) {
	tests := []struct {
		name     string
		velocity float64
		want     State
	}{
		// TC-P-01: 墜落（代表値）
		{"crash typical", 5.0, StateCrash},
		// TC-P-02: 墜落上限
		{"crash upper", 7.89, StateCrash},
		// TC-P-03: 周回下限
		{"orbit lower", 7.9, StateOrbit},
		// TC-P-04: 周回（代表値）
		{"orbit typical", 9.0, StateOrbit},
		// TC-P-05: 周回上限
		{"orbit upper", 11.19, StateOrbit},
		// TC-P-06: 地球脱出下限
		{"earth escape lower", 11.2, StateEarthEscape},
		// TC-P-07: 地球脱出（代表値）
		{"earth escape typical", 13.0, StateEarthEscape},
		// TC-P-08: 地球脱出上限
		{"earth escape upper", 16.69, StateEarthEscape},
		// TC-P-09: 太陽系脱出下限
		{"solar escape lower", 16.7, StateSolarEscape},
		// TC-P-10: 太陽系脱出（代表値）
		{"solar escape typical", 20.0, StateSolarEscape},
		// TC-P-11: 太陽系脱出上限
		{"solar escape upper", 29.9, StateSolarEscape},
		// TC-P-12: 銀河系脱出下限
		{"beyond galaxy lower", 30.0, StateBeyondGalaxy},
		// TC-P-13: 銀河系脱出（代表値）
		{"beyond galaxy typical", 50.0, StateBeyondGalaxy},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := DetermineState(tt.velocity)
			if got != tt.want {
				t.Errorf("DetermineState(%v) = %v, want %v", tt.velocity, got, tt.want)
			}
		})
	}
}
