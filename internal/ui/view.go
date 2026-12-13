package ui

import (
	"fmt"
	"math"
	"strings"

	"github.com/frappuccino2316/golang-escape-from-gravity/internal/game"
	"github.com/frappuccino2316/golang-escape-from-gravity/internal/physics"
)

const (
	orbitRX = 12 // 軌道の横半径（cols）
	orbitRY = 5  // 軌道の縦半径（rows）
)

var EarthArt = []string{
	"   .-~~~-.",
	" (  EARTH  )",
	"   '-----'",
}

var StateText = map[physics.State]string{
	physics.StateCrash:       "墜落",
	physics.StateOrbit:       "地球周回",
	physics.StateEarthEscape: "地球脱出",
	physics.StateSolarEscape: "太陽系脱出",
}

// RenderFrame は width×height のターミナルに対してフレームを文字列で返す。
func RenderFrame(g game.GameState, width, height int) string {
	playH := height - 3
	if playH < 1 {
		playH = 1
	}
	cx := width / 2
	cy := playH / 2

	var sb strings.Builder
	for row := 0; row < playH; row++ {
		sb.WriteString(renderRow(g, row, cx, cy, width))
		sb.WriteByte('\n')
	}

	sb.WriteString(fmt.Sprintf("  Speed: %.1f km/s  Multiplier: %dx  State: %s\n",
		g.Velocity, g.Multiplier(), StateText[g.State]))
	sb.WriteString("  ↑: +1km/s  f: speed up  q: quit")
	return sb.String()
}

func renderRow(g game.GameState, row, cx, cy, width int) string {
	cells := make([]string, width)
	for i := range cells {
		cells[i] = " "
	}

	// 地球アート
	earthTop := cy - len(EarthArt)/2
	for artRow, line := range EarthArt {
		if earthTop+artRow != row {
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

	// ロケット描画
	for _, angle := range rocketAngles(g) {
		col := cx + int(math.Round(float64(orbitRX)*math.Sin(angle)))
		rRow := cy - int(math.Round(float64(orbitRY)*math.Cos(angle)))
		if rRow != row {
			continue
		}
		if col >= 0 && col < width-1 {
			cells[col] = "🚀"
			cells[col+1] = "" // 🚀 は 2 cols 幅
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
