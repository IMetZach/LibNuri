# LibNuri Phase 03 — Tokyo Night theme on Daifuku styles

**Phase:** 03 of 09
**Depends on:** Phase 01 (MIT, cgo-free, permissive licenses), Phase 02 (layout and breaking-API list)
**Authoritative sources:** [phases/README.md](README.md), Daifuku `style.go` at `v0.2.0`, the Tokyo Night tokens in the task for this plan

This phase replaces `monokai-neon` and lipgloss with three embedded Tokyo Night variants whose colors are `daifuku.Color` values.

---

## Goal

1. Change the default theme from `monokai-neon` to `tokyo-night`.
2. Embed `tokyo-night`, `tokyo-night-storm`, and `tokyo-night-light` with the canonical hex values below.
3. Map each theme onto Daifuku styles without a lipgloss adapter.
4. Keep load order: user file, then embed, then default plus an error.
5. Remove the Charmbracelet and koanf modules from `go.mod`.

---

## Prerequisites

- `github.com/IMetZach/daifuku` `v0.2.0` added to `go.mod`. `CGO_ENABLED=0` still builds. Daifuku's own module line is `go 1.27` with no `toolchain` line.
- TOML parser is `github.com/BurntSushi/toml` (MIT). Do not keep koanf.
- No Daifuku API change is required. `daifuku.RGB` and `Style.WithFG` / `WithBG` / `WithAttr` are the whole styling surface.

---

## Canonical palettes

Hex values are lowercase in the embed files, matching the task. Tests compare the decoded `daifuku.Color` from `daifuku.RGB`, not a stringly lipgloss color.

### `tokyo-night` (default, dark)

| Token | Hex | Role |
|-------|-----|------|
| background | `#1a1b26` | `Background` |
| foreground | `#a9b1d6` | `Foreground` |
| bright | `#c0caf5` | `Bright` |
| secondary | `#9aa5ce` | `Secondary` |
| muted | `#565f89` | `Muted` |
| muted strong | `#414868` | `MutedStrong` |
| bar | `#16161e` | `Bar` |
| bar deep | `#101014` | `BarDeep` |
| selection | `#28344a` | `Selection` |
| active border | `#3d59a1` | `Border` |
| red | `#f7768e` | `Red` |
| orange | `#ff9e64` | `Orange` |
| yellow | `#e0af68` | `Yellow` |
| neutral | `#cfc9c2` | `Neutral` |
| green | `#9ece6a` | `Green` |
| teal | `#73daca` | `Teal` |
| cyan bright | `#b4f9f8` | `CyanBright` |
| cyan | `#2ac3de` | `Cyan` |
| blue bright | `#7dcfff` | `BlueBright` |
| blue | `#7aa2f7` | `Blue` |
| purple | `#bb9af7` | `Purple` |

Suite roles, filled from those tokens rather than from a second invented palette:

| Role | Source |
|------|--------|
| `StatusBG` | `Bar` `#16161e` |
| `StatusFG` | `Foreground` `#a9b1d6` |
| `RosterActive` | `Green` |
| `RosterAway` | `Orange` |
| `RosterOffline` | `Muted` |
| `Accent` | `Blue` `#7aa2f7` |
| `PaletteBG` | `BarDeep` `#101014` |
| `PaletteSelected` | `Selection` `#28344a` |
| `PaletteSelectedFG` | `Bright` `#c0caf5` |

### `tokyo-night-storm`

Same table as `tokyo-night` except `Background` is `#24283b`. Accents and the other chrome tokens stay on the night values. The task specifies the storm background and the same accent set. Do not invent a storm-only selection or border.

### `tokyo-night-light`

The task names these colors and does not name a separate light bar, selection, or border. Use only the hex values below. Do not add a hex that is not in this table.

| Token | Hex | Role |
|-------|-----|------|
| background | `#e6e7ed` | `Background`, `Bar`, `BarDeep`, `PaletteBG` |
| foreground | `#343b58` | `Foreground`, `StatusFG` |
| secondary foreground | `#40434f` | `Bright`, `Secondary` |
| muted | `#6c6e75` | `Muted`, `MutedStrong`, `RosterOffline` |
| red | `#8c4351` | `Red` |
| orange | `#965027` | `Orange`, `RosterAway` |
| yellow | `#8f5e15` | `Yellow` |
| neutral | `#634f30` | `Neutral` |
| green | `#385f0d` | `Green`, `RosterActive` |
| teal | `#33635c` | `Teal` |
| cyan | `#006c86` | `Cyan`, `CyanBright` |
| blue deep | `#0f4b6e` | `BlueBright` |
| blue | `#2959aa` | `Blue`, `Accent`, `Border` |
| purple | `#5a3e8e` | `Purple` |
| selection | foreground on background | `Selection` is `Foreground`; `PaletteSelected` is `Blue`. The selected row is `Foreground` text on a `Blue` background, built in `Styles`, not stored as a new hex |

Light has ten accents against night's eleven. `Cyan` and `CyanBright` share `#006c86`. `BlueBright` is the light blue-deep `#0f4b6e`. That is the mapping, not a missing color to go look up.

---

## API

```go
package theme

const Default = "tokyo-night"

type Theme struct {
    Name string

    Background, Foreground, Bright, Secondary daifuku.Color
    Muted, MutedStrong, Bar, BarDeep, Selection, Border daifuku.Color
    Red, Orange, Yellow, Neutral, Green, Teal daifuku.Color
    CyanBright, Cyan, BlueBright, Blue, Purple daifuku.Color

    StatusBG, StatusFG daifuku.Color
    RosterActive, RosterAway, RosterOffline daifuku.Color
    Accent, PaletteBG, PaletteSelected, PaletteSelectedFG daifuku.Color
}

type Styles struct {
    Normal, Bright, Muted, Secondary daifuku.Style
    Selected, Status, Border, Accent daifuku.Style
    Palette, PaletteSelected daifuku.Style
    RosterActive, RosterAway, RosterOffline daifuku.Style
}

func (t Theme) Styles() Styles
func TokyoNight() Theme
func Builtin(name string) (Theme, bool)
func Load(name string, dirs []string) (Theme, error)
```

`Styles` mapping:

- `Normal`: foreground on background.
- `Bright`: bright on background, bold.
- `Muted`: muted on background.
- `Secondary`: secondary on background.
- `Selected`: `PaletteSelectedFG` on `Selection` (light: foreground on blue, per the table).
- `Status`: `StatusFG` on `StatusBG`.
- `Border`: border color as foreground, background unchanged.
- `Accent`: accent on background.
- `Palette`: foreground on `PaletteBG`.
- `PaletteSelected`: same as `Selected`.
- Roster styles: the roster color as foreground on background.

`daifuku.Color` zero value is the terminal default. Every embedded token must be `ColorRGB`, never the zero color. A test that type-asserts through `daifuku.RGB` equality is the check. Build colors with `daifuku.RGB` from the hex, in one helper, so a bad hex fails `Load` instead of painting the default terminal color.

### Loader behavior to keep

- `Load("", dirs)` and `Load(Default, dirs)` return `TokyoNight()` when no file overrides it.
- Search `dirs` in order for `<name>.toml`, then the embed. First hit wins.
- A file overrides an embedded theme of the same name.
- A color the file omits keeps the base theme's value. The base is `TokyoNight()` for a file that is not one of the three built-ins. For an embedded name, the base is that built-in, so a user file `tokyo-night-storm.toml` that sets only `background` does not reset accents to night.
- An unknown name with no file returns `TokyoNight()` and an error that includes the requested name.
- A broken TOML file returns the parse error and does not silently fall back.
- `Builtin("")` is the default and reports ok.
- Remove `MonokaiNeon` and `themes/monokai-neon.toml`. A user who still has that name on disk can load it as a user file if they write a full TOML document. It is not embedded and it is not the fallback.

### TOML shape

Keep a `[colors]` table so existing user files are readable once keys are renamed. Accept the new token names (`bright`, `secondary`, `muted`, `muted_strong`, `bar`, `bar_deep`, `cyan_bright`, `blue_bright`, `neutral`, `teal`, `palette_selected_fg`). Unknown keys are ignored. Document the key list in the package comment.

Do not watch the file. `Load` reads once.

### What "maps cleanly" excludes

- No `lipgloss.Color` field, no `lipgloss.Style`, no stringly color type that apps must cast.
- No runtime conversion from lipgloss.
- No Daifuku theme type added upstream. The suite palette stays in this package.
- Widgets in later phases take a `theme.Theme` and call `Styles()`. They do not hard-code hex.

---

## Tests

Rewrite `theme_test.go`. Cover:

- Default name and the night background `#1a1b26`, foreground `#a9b1d6`, border `#3d59a1`, red `#f7768e`, blue `#7aa2f7`.
- Storm background `#24283b` and the same red and blue as night.
- Light background `#e6e7ed`, foreground `#343b58`, red `#8c4351`, blue `#2959aa`, muted `#6c6e75`.
- `Styles().Normal` foreground and background match the theme tokens.
- Empty name loads the default with no files present.
- First directory wins. Omitted colors keep the base.
- A file named `tokyo-night.toml` overrides the embed.
- Unknown name returns the default and a non-nil error.
- Malformed TOML returns an error.
- A hex that is not `#` plus six hex digits returns an error from `Load`.

Table-test the three palettes from the tables in this file so a drift from the canonical list fails in one place.

---

## Deliverables

- `theme.Default == "tokyo-night"`.
- Three embedded TOML files and no monokai file.
- `Styles()` returns Daifuku styles.
- `go.mod` requires Daifuku `v0.2.0` and `BurntSushi/toml`, and does not require lipgloss or koanf.
- README package row for `theme` names Tokyo Night as the default.

---

## Non-goals

- Drawing a palette or switcher (Phases 05 and 06).
- A fourth built-in theme.
- Editing Daifuku.
- Migrating NuriX or NuriMat in this repository.

---

## Acceptance criteria

- [ ] `Default` is `tokyo-night`. `MonokaiNeon` is gone. `themes/monokai-neon.toml` is gone.
- [ ] The three palettes match the tables in this file. Tests fail if a hex drifts.
- [ ] `theme` imports `github.com/IMetZach/daifuku` and does not import `lipgloss` or `koanf`.
- [ ] `go.sum` has no `github.com/charmbracelet/` module.
- [ ] User-file override, missing-color base, and unknown-name fallback behave as specified.
- [ ] `Styles()` uses `WithFG` / `WithBG` and does not shell out to another styling library.
- [ ] Verification commands below pass. License check from Phase 01 still passes.

---

## Verification

```bash
gofmt -l .
GOTOOLCHAIN=local CGO_ENABLED=0 go test ./...
go test -race ./...
go vet ./...
GOPROXY=off GOTOOLCHAIN=local CGO_ENABLED=0 go build ./...
```

`gofmt -l .` prints nothing. Run `go mod download` before the `GOPROXY=off` build when the cache is cold. `go test -race` is not run with `CGO_ENABLED=0`.

Do not merge, tag, or release. Zach reviews and merges the pull request.
