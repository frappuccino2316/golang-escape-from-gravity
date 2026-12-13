package ui

import (
	"fmt"
	"math"
	"strings"

	"github.com/frappuccino2316/golang-escape-from-gravity/internal/game"
	"github.com/frappuccino2316/golang-escape-from-gravity/internal/physics"
)

const (
	orbitRX = 12
	orbitRY = 5
)

// SceneArt はシーンごとの中央天体 ASCII アート。
var SceneArt = map[game.Scene][]string{
	game.SceneEarth: {
		"   .-~~~-.",
		" (  EARTH  )",
		"   '-----'",
	},
	game.SceneSolar: {
		"  . * . * .",
		" ( THE SUN )",
		"  . * . * .",
	},
	game.SceneGalaxy: {
		"  .MILKY WAY.",
		"( GALAXY !!! )",
		"  .~~~~~~~~~.",
	},
	game.SceneVoid: {
		"  *  .    *  ",
		" .   ...   . ",
		"  *    .  *  ",
	},
}

var StateText = map[physics.State]string{
	physics.StateCrash:        "墜落",
	physics.StateOrbit:        "地球周回",
	physics.StateEarthEscape:  "地球脱出",
	physics.StateSolarEscape:  "太陽系脱出",
	physics.StateBeyondGalaxy: "虚無",
}

var transitionDest = map[game.Scene]string{
	game.SceneSolar:  "THE SUN",
	game.SceneGalaxy: "GALAXY",
	game.SceneVoid:   "THE VOID",
}

// centerArt は現在のシーンまたは遷移アニメーションのアートを返す。
func centerArt(g game.GameState) []string {
	if !g.IsTransitioning() {
		return SceneArt[g.Scene]
	}
	pct := g.TransitionTick * 100 / game.TransitionDuration
	if pct > 100 {
		pct = 100
	}
	filled := pct / 10
	bar := "[" + strings.Repeat("#", filled) + strings.Repeat(".", 10-filled) + "]"
	dest := transitionDest[g.TargetScene]
	return []string{
		">>>> ESCAPE >>>>",
		"heading to " + dest,
		bar,
	}
}

// orbitRadii は現在の軌道半径を返す。
// SceneVoid では VoidTick に応じて徐々に広がり、ロケットが画面外へ消える。
func orbitRadii(g game.GameState) (rx, ry int) {
	drift := g.VoidTick / 5
	return orbitRX + drift, orbitRY + drift/4
}

// RenderFrame は width×height のターミナルに対してフレームを文字列で返す。
func RenderFrame(g game.GameState, width, height int) string {
	playH := height - 3
	if playH < 1 {
		playH = 1
	}
	cx := width / 2
	cy := playH / 2

	art := centerArt(g)

	var sb strings.Builder
	for row := 0; row < playH; row++ {
		sb.WriteString(renderRow(g, art, row, cx, cy, width))
		sb.WriteByte('\n')
	}

	sb.WriteString(fmt.Sprintf("  Speed: %.1f km/s  Multiplier: %dx  State: %s\n",
		g.Velocity, g.Multiplier(), StateText[g.State]))
	sb.WriteString("  ↑: +1km/s  f: speed up  q: quit")
	return sb.String()
}

func renderRow(g game.GameState, art []string, row, cx, cy, width int) string {
	cells := make([]string, width)
	for i := range cells {
		cells[i] = " "
	}

	// 中央天体アート
	artTop := cy - len(art)/2
	for artRow, line := range art {
		if artTop+artRow != row {
			continue
		}
		runes := []rune(line)
		startCol := cx - len(runes)/2
		for c, ch := range runes {
			col := startCol + c
			if col >= 0 && col < width {
				cells[col] = string(ch)
			}
		}
		break
	}

	// ロケット描画（SceneVoid では軌道が徐々に広がる）
	rx, ry := orbitRadii(g)
	for _, angle := range rocketAngles(g) {
		col := cx + int(math.Round(float64(rx)*math.Sin(angle)))
		rRow := cy - int(math.Round(float64(ry)*math.Cos(angle)))
		if rRow != row {
			continue
		}
		if col >= 0 && col < width-1 {
			cells[col] = "🚀"
			cells[col+1] = ""
		}
	}

	return strings.Join(cells, "")
}

// rocketAngles は描画するロケットの角度スライスを返す。
// 1000x 倍速のとき 8 機分身する。
func rocketAngles(g game.GameState) []float64 {
	if g.Multiplier() == 1000 {
		angles := make([]float64, 8)
		for i := range angles {
			angles[i] = g.Angle + float64(i)*math.Pi/4
		}
		return angles
	}
	return []float64{g.Angle}
}
