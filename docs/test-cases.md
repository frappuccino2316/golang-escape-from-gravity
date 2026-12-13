# テストケース

バージョン: 1.0  
作成日: 2026-12-13  
フェーズ: 2（設計）

---

## 1. physics.DetermineState — 境界値テスト

テーブル駆動テストで実装する。

| TC ID | 入力 velocity | 期待 State | 観点 |
|---|---|---|---|
| TC-P-01 | 0.0 | StateCrash | 最小値 |
| TC-P-02 | 7.8 | StateCrash | 7.9 未満（下限境界の1つ下） |
| TC-P-03 | 7.9 | StateOrbit | 下限境界ちょうど（周回の最小値） |
| TC-P-04 | 8.0 | StateOrbit | 初期速度 |
| TC-P-05 | 11.1 | StateOrbit | 11.2 未満（上限境界の1つ下） |
| TC-P-06 | 11.2 | StateEarthEscape | 地球脱出境界ちょうど |
| TC-P-07 | 16.6 | StateEarthEscape | 16.7 未満（太陽系脱出の1つ下） |
| TC-P-08 | 16.7 | StateSolarEscape | 太陽系脱出境界ちょうど |
| TC-P-09 | 100.0 | StateSolarEscape | 大きい値 |
| TC-P-10 | -1.0 | StateCrash | 負の速度（念のため） |

> 境界値は 0.1 km/s 刻みで定義する（↑ キーは 1.0 刻みだが、ロジックは任意の float64 を受け取る）。

---

## 2. game.GameState — 操作テスト

### 2.1 初期状態

| TC ID | 観点 | 期待値 |
|---|---|---|
| TC-G-01 | 初期速度 | 8.0 km/s |
| TC-G-02 | 初期倍率 | 1x |
| TC-G-03 | 初期角度 | 0.0 rad |
| TC-G-04 | 初期状態 | StateOrbit |

### 2.2 IncrementVelocity

| TC ID | 前提 | 操作 | 期待 Velocity | 期待 State |
|---|---|---|---|---|
| TC-G-05 | v = 8.0, legacy=false | 1 回 | 9.0 | StateOrbit |
| TC-G-06 | v = 11.0, legacy=false | 1 回 | 12.0 | StateEarthEscape |
| TC-G-07 | v = 16.0, legacy=false | 1 回 | 17.0 | StateSolarEscape |
| TC-G-08 | v = 8.0, angle=1.0 | 1 回 | 9.0 | Angle 変化なし |

### 2.3 IncrementMultiplier

| TC ID | 前提 MultiplierIndex | 操作 | 期待 Multiplier |
|---|---|---|---|
| TC-G-09 | 0 (1x) | 1 回 | 2x |
| TC-G-10 | 1 (2x) | 1 回 | 5x |
| TC-G-11 | 7 (1000x) | 1 回 | 1000x（上限、変化なし） |

### 2.4 Tick（角度更新）

| TC ID | 前提 | 操作 | 期待 |
|---|---|---|---|
| TC-G-12 | angle=0, multiplier=1x | Tick(dt=1.0) | angle > 0 |
| TC-G-13 | angle=0, multiplier=2x | Tick(dt=1.0) | angle が 1x のときの 2 倍 |
| TC-G-14 | angle が 2π を超えた | Tick(dt) | angle が 0〜2π に正規化される |

---

## 3. 受け入れテスト（手動確認用、フェーズ 4 で実施）

| TC ID | 要件 | 操作手順 | 期待結果 |
|---|---|---|---|
| TC-A-01 | FR-01 | `escape` を実行する | TUI が起動し地球とロケットが表示される |
| TC-A-02 | FR-01 | 起動直後のステータスを確認する | 速度 8.0 km/s、倍率 1x、状態「地球周回」 |
| TC-A-03 | FR-03 | `↑` を 3 回押す | 速度が 11.0 km/s になる |
| TC-A-04 | FR-03, FR-08 | `↑` をさらに 1 回押す | 速度 12.0 km/s、状態「地球脱出」に変わる |
| TC-A-05 | FR-03, FR-09 | `↑` を合計 9 回押す（8.0 + 9 = 17.0） | 速度 17.0 km/s、状態「太陽系脱出」に変わる |
| TC-A-06 | FR-04 | `f` を 7 回押す | 倍率が順に 2x→5x→10x→50x→100x→500x→1000x に変わる |
| TC-A-07 | FR-04 | 倍率 1000x でさらに `f` を押す | 倍率が 1000x のまま変化しない |
| TC-A-08 | FR-05 | `q` を押す | TUI が終了し通常のプロンプトに戻る |
| TC-A-09 | FR-10 | 倍率を 1000x にする | ロケットが 8 機等間隔で表示される |
| TC-A-10 | FR-10 | 倍率を 500x 以下にする | ロケットが 1 機のみ表示される |
| TC-A-11 | NFR-01 | `go install github.com/frappuccino2316/golang-escape-from-gravity/cmd/escape@latest` を実行する | `escape` コマンドが使用可能になる |

---

## 4. 探索的テスト観点（フェーズ 4 で 15 分実施）

| 観点 | 確認内容 |
|---|---|
| Ctrl+C | TUI が正常終了し端末が壊れない |
| 端末リサイズ | クラッシュしない（表示崩れは許容） |
| 狭い端末（< 80x24） | クラッシュしない |
| `↑` キー連打 | 速度が正しく加算される（取りこぼし・多重計上なし） |
| `f` キー連打 | 倍率ステップが正しく進む |
