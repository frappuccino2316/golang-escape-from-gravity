# 設計

バージョン: 1.0  
作成日: 2026-12-13  
フェーズ: 2（設計）

---

## 1. モジュール構成

```
golang-escape-from-gravity/
├── cmd/
│   └── escape/
│       └── main.go          # エントリポイント。ui.Start() 呼び出し
├── internal/
│   ├── physics/
│   │   ├── physics.go       # DetermineState(v float64) State  ← 純粋関数
│   │   └── physics_test.go
│   ├── game/
│   │   ├── game.go          # GameState 構造体と操作メソッド
│   │   └── game_test.go
│   └── ui/
│       ├── tui.go           # Bubble Tea Model（Init/Update/View）
│       └── view.go          # ASCII アートレンダリング
├── go.mod                   # module github.com/frappuccino2316/golang-escape-from-gravity
└── docs/
```

**パッケージ依存関係（依存の方向）:**

```
cmd/escape → ui → game → physics
                         (physics は外部依存なし)
```

`physics` と `game` は `ui` に依存しないため、TUI なしで単体テスト可能。

---

## 2. 型・インターフェース定義

### 2.1 physics パッケージ

```go
type State int

const (
    StateCrash       State = iota // v < 7.9
    StateOrbit                    // 7.9 ≤ v < 11.2
    StateEarthEscape              // 11.2 ≤ v < 16.7
    StateSolarEscape              // v ≥ 16.7
)

// DetermineState は速度（km/s）から状態を返す純粋関数。
func DetermineState(velocity float64) State
```

### 2.2 game パッケージ

```go
// MultiplierSteps は f キーで順に選択される倍率の列。
var MultiplierSteps = []int{1, 2, 5, 10, 50, 100, 500, 1000}

type GameState struct {
    Velocity        float64        // 現在の速度 (km/s)
    MultiplierIndex int            // MultiplierSteps のインデックス
    Angle           float64        // ロケットの周回角度 (ラジアン, 0 = 12 時)
    State           physics.State
}

func NewGameState() GameState                      // 初期状態生成 (v=8.0, multiplier=1x)
func (g GameState) Multiplier() int                // MultiplierSteps[g.MultiplierIndex]
func (g GameState) IncrementVelocity() GameState   // v += 1.0
func (g GameState) IncrementMultiplier() GameState // 次の倍率ステップへ
func (g GameState) Tick(dt float64) GameState      // Angle を倍率に応じて進める
```

`GameState` はイミュータブル（各操作が新しい値を返す）。これにより Bubble Tea の Update パターンに自然にフィットする。

### 2.3 ui パッケージ

```go
// EarthArt は地球 ASCII アートの行スライス（3 行 × 11 列）。
var EarthArt = []string{
    "   .-~~~-.",
    " (  EARTH  )",
    "   '-----'",
}

// StateText は State 定数から画面表示テキストへのマッピング。
var StateText = map[physics.State]string{
    physics.StateCrash:       "墜落",
    physics.StateOrbit:       "地球周回",
    physics.StateEarthEscape: "地球脱出",
    physics.StateSolarEscape: "太陽系脱出",
}

// RenderFrame は GameState と端末サイズを受け取り、
// Bubble Tea の View() が返す画面全体の文字列を生成する。
func RenderFrame(g game.GameState, width, height int) string
```

`tui.go` の Bubble Tea `View()` は `RenderFrame(g, width, height)` を呼ぶだけとする。
ロケット表示文字は **🚀**（2 列幅）に確定する。

---

## 3. 状態遷移表

状態は速度のみで決まる。遷移はキー操作（↑）によって速度が更新されるたびに再評価される。

| イベント | 速度条件 | 遷移先 |
|---|---|---|
| 起動 | v = 8.0 | StateOrbit |
| ↑ キー押下後 | v < 7.9 | StateCrash |
| ↑ キー押下後 | 7.9 ≤ v < 11.2 | StateOrbit |
| ↑ キー押下後 | 11.2 ≤ v < 16.7 | StateEarthEscape |
| ↑ キー押下後 | v ≥ 16.7 | StateSolarEscape |

> 速度を下げる操作がないため、実際の操作では Crash には到達しない。  
> ただし判定ロジックは定義し、単体テストで検証する。

---

## 4. ロケット描画ロジック

### 4.1 周回位置計算

地球 ASCII アートの中心を原点とし、楕円軌道上にロケットを配置する。
端末の文字は縦が横の約 2 倍のため、視覚的に円に見えるよう rx ≒ 2 × ry とする。

```
col = cx + rx * sin(angle)   // rx = 12 列（EarthArt 幅 11 ÷ 2 + 余白 7、🚀 の 2 列幅を含む）
row = cy - ry * cos(angle)   // ry =  5 行（EarthArt 高  3 ÷ 2 + 余白 4）
```

rx・ry は `EarthArt` の寸法から導出しており、ロケットが地球 ASCII アートと重ならないことを保証する。
80 列 × 24 行の端末での収まり: 横 2×12+2=26 列、縦 2×5+1=11 行（プレイエリア内に収まる）。

### 4.2 倍率とアニメーション速度

確定値:
- Tick 間隔 T = **50ms**（固定）
- `BaseAngularVelocity` = **π/2 rad/s**（1 周 = 4 秒）
- `Tick(dt float64)` の `dt` の単位は**秒**（Bubble Tea の tick duration を秒に変換して渡す）

```
Δangle = BaseAngularVelocity * float64(Multiplier) * dt
       = (π/2) * 1 * 0.05 ≒ 0.0785 rad/tick（1x 時）
```

### 4.3 1000 倍速でのロケット分身

`Multiplier() == 1000` のとき、ロケットを 8 機描画する。  
k 番目（0〜7）のロケットの角度: `angle + k * (2π / 8)`

---

## 5. TUI レイアウト

```
┌─────────────────────────────────────────────┐
│                                             │
│           🚀                               │
│        .-~~~-.                              │
│      (  EARTH  )                            │
│        '-----'                              │
│                                             │
│  Speed: 11.0 km/s  Multiplier: 1x           │
│  State: 地球周回                            │
│                                             │
│  ↑: +1km/s  f: speed up  q: quit           │
└─────────────────────────────────────────────┘
```

**配置ルール:**
- 地球 ASCII アートは、ステータス行・キーガイド行・余白（下部 3 行分）を除いた「プレイエリア」の中央に配置する（端末全体の中央ではない）
- ロケット表示文字: **🚀**（2 列幅）
- ステータスは下から 3 行目に表示
- キーガイドは下から 2 行目に表示

---

## 6. 要件との対応表

| 要件 ID | 設計要素 | パッケージ |
|---|---|---|
| FR-01 | `NewGameState`, `ui.Start()` | game, ui |
| FR-02 AC1（起動直後に自動開始） | `tui.go Init()` が即座に Tick コマンドを返す | ui |
| FR-02 AC2（時計回りに移動し続ける） | `GameState.Tick`、`RenderFrame` | game, ui |
| FR-02 AC3（地球 ASCII アートと重ならない） | rx=12, ry=5 による楕円軌道（§4.1） | ui |
| FR-02 AC4（80×24 に全要素が収まる） | `RenderFrame(g, width, height)` が端末サイズを受け取りレンダリング | ui |
| FR-03 | `GameState.IncrementVelocity` | game |
| FR-04 | `GameState.IncrementMultiplier` | game |
| FR-05 | Bubble Tea `KeyMsg "q"` ハンドラ | ui |
| FR-06 | `physics.DetermineState` (StateCrash) | physics |
| FR-07 | `physics.DetermineState` (StateOrbit) | physics |
| FR-08 | `physics.DetermineState` (StateEarthEscape) | physics |
| FR-09 | `physics.DetermineState` (StateSolarEscape) | physics |
| FR-10 | `RenderFrame` 内の 1000x 分身描画 | ui |
| NFR-01 | `cmd/escape/main.go`, `go.mod` | – |
| NFR-02 AC1（正常起動） | Bubble Tea が端末制御を担当 | ui |
| NFR-02 AC2（小端末クラッシュなし） | `RenderFrame` が width/height にクリッピング | ui |

**対応しない要件: 0 件** ✅

---

## 7. フェーズ 2 品質ゲート チェックリスト

| 項目 | 確認 |
|---|---|
| 対応表で、どの設計にも対応しない要件が 0 件 | ✅ |
| 状態遷移（墜落／周回／地球脱出／太陽系脱出）の全組み合わせを定義している | ✅ |
| 境界値（7.9／11.2／16.7）をテストケースとして洗い出している（test-cases.md） | ✅ |
| 判定ロジックが UI から分離されていて、UI なしでテストできる | ✅（physics, game パッケージは ui に依存しない） |
