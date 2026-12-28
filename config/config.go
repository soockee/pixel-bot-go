package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// CheckSchedule validates the play and break ranges. The Logout key is
// checked when a run starts, so breaks can be switched on before it is set.
func (c Config) CheckSchedule() error {
	if c.Schedule && (c.PlayMinMinutes < 1 || c.PlayMaxMinutes < c.PlayMinMinutes || c.PlayMaxMinutes > 240 ||
		c.BreakMinMinutes < 1 || c.BreakMaxMinutes < c.BreakMinMinutes || c.BreakMaxMinutes > 240) {
		return errors.New("set ordered play and break ranges from 1 to 240 minutes")
	}
	return nil
}

// FilePath is the config file, relative to the working directory. The
// misspelling is kept so existing files keep loading.
const FilePath = "pixle_bot_config.json"

// LogPath is the JSON log of the current start, relative to the working
// directory. The logs of the LogsKept-1 starts before it are kept beside it
// (KeptLogPath).
const LogPath = "pixel_bot_logs.json"

// CrashPath collects the message and goroutine stacks of every crash, which
// the log cannot record, beside LogPath. Crashes append, so a restart keeps them.
const CrashPath = "pixel_bot_crash.txt"

// LogsKept is how many starts' logs are kept, the current one included.
const LogsKept = 3

// KeptLogPath is the log n starts back: path itself for 0, then
// pixel_bot_logs.1.json and so on.
func KeptLogPath(path string, n int) string {
	if n == 0 {
		return path
	}
	ext := filepath.Ext(path)
	return fmt.Sprintf("%s.%d%s", strings.TrimSuffix(path, ext), n, ext)
}

const (
	ReelRightClick  = "right_click"  // Reel by clicking the bobber.
	ReelInteractKey = "interact_key" // Reel with the game's native Interact binding.
)

// WaterBuffs are the buffs Bobber Marker can keep up so the character stands
// on water: the shaman's Water Walking, the priest's Levitate, or the Elixir
// of Water Walking. The addon knows each one's spell and item IDs.
var WaterBuffs = []string{"water_walking", "levitate", "elixir_water_walking"}

// Config holds runtime configuration for detection and app behavior.
// Fields may be loaded from a JSON file and overridden by command-line flags.
type Config struct {
	Debug bool `json:"debug"`
	// Screen picks the monitor the windows open on (1 = primary, 2 = next from
	// the left, ...). 0 keeps the default placement. Overridden by -screen.
	Screen int `json:"screen"`
	// DryRun logs input actions instead of injecting them. Set by the -dry-run
	// flag or PIXELBOT_DRY_RUN=1; never persisted to the config file.
	DryRun bool `json:"-"`
	// AutoWindow preselects the target window title and AutoStart starts capture
	// shortly after launch (headless runs). Set by flags; never persisted. The
	// app captures that window's client area.
	AutoWindow string `json:"-"`
	AutoStart  bool   `json:"-"`
	// CastKey is the key that casts (e.g. "F3" or "R").
	CastKey string `json:"cast_key"`
	// ReelMethod selects how the app interacts with a marked bobber.
	ReelMethod string `json:"reel_method"`
	// InteractKey matches the game's native Interact binding when selected.
	InteractKey string `json:"interact_key,omitempty"`
	// WaterBuff is one of WaterBuffs, or "" for none. Bobber Marker turns the
	// Cast macro into renewing it while it is missing or about to run out.
	WaterBuff string `json:"water_buff,omitempty"`
	// Lure has Bobber Marker turn the Cast macro into applying the best lure in
	// the bags while the fishing pole has none.
	Lure bool `json:"lure,omitempty"`
	// BuffFood names the food Bobber Marker has the Cast macro eat from the bags
	// while the character is not Well Fed, "" for none; the run waits for the
	// meal. Only food of that name whose tooltip promises Well Fed is eaten.
	BuffFood string `json:"buff_food,omitempty"`
	// ESP32Port selects the required serial BLE keyboard backend. AUTO finds the board.
	ESP32Port string `json:"esp32_port,omitempty"`
	// IdleMoves lets the pointer glance round the game window while the bobber
	// is watched, and come back beside it.
	IdleMoves bool `json:"idle_moves,omitempty"`
	// Reposition steps the character with WASD, or turns the camera with a
	// mouse drag, every 15 to 25 catches, before a verification cast.
	Reposition bool `json:"reposition,omitempty"`
	// MaxFailedCasts halts the bot after this many casts in a row end without a reel.
	MaxFailedCasts int `json:"max_failed_casts"`
	// MaxSessionMinutes halts the bot at the first cast after this long.
	MaxSessionMinutes int `json:"max_session_minutes"`
	// Schedule enables alternating play and logged-out breaks after Start.
	Schedule        bool   `json:"schedule,omitempty"`
	PlayMinMinutes  int    `json:"play_min_minutes"`
	PlayMaxMinutes  int    `json:"play_max_minutes"`
	BreakMinMinutes int    `json:"break_min_minutes"`
	BreakMaxMinutes int    `json:"break_max_minutes"`
	LogoutKey       string `json:"logout_key,omitempty"`
	// RecordDir is the folder that holds one new directory per recording.
	RecordDir string `json:"record_dir"`
	// RecordKeys records keys in the selected window as well as the mouse.
	RecordKeys bool `json:"record_keys"`

	// MaxCastDurationSeconds defines the maximum expected lifetime of a fishing cast (bobber present).
	// If monitoring exceeds this duration, the target is considered lost and the system returns to searching.
	MaxCastDurationSeconds int `json:"max_cast_duration_seconds"`
	// CooldownSeconds defines how long to wait after reeling before attempting the next cast.
	// 0, the default, casts again quickly, after a random 0.4 to 1.2 seconds.
	CooldownSeconds int `json:"cooldown_seconds"`

	// OverlayX and OverlayY place the overlay's status pill on the game window,
	// each as a share of the free space: 0 puts it against the left or top edge,
	// 1 against the right or bottom edge, 0.5 in the middle. The place holds when
	// the window changes size, and no place leaves the pill outside the window.
	OverlayX float64 `json:"overlay_x"`
	OverlayY float64 `json:"overlay_y"`
	// CatchesTotal and FishingSecondsTotal count every catch and every second
	// of fishing on this computer, for the thank-you card. SupportMilestone is
	// the catch milestone the card last asked at, and SupportMuted is set when
	// the person said they support Go Fish already or not to ask again
	// (ui/desktop/support.go). Not on the Settings tab.
	CatchesTotal        int  `json:"catches_total"`
	FishingSecondsTotal int  `json:"fishing_seconds_total"`
	SupportMilestone    int  `json:"support_milestone"`
	SupportMuted        bool `json:"support_muted"`
}

// DefaultConfig returns a Config populated with standard defaults.
func DefaultConfig() *Config {
	return &Config{
		// F9 to F12 are free in WoW's default bindings.
		CastKey:                "F9",
		InteractKey:            "F10",
		LogoutKey:              "F12",
		ReelMethod:             ReelRightClick,
		MaxFailedCasts:         5,
		MaxSessionMinutes:      60,
		PlayMinMinutes:         20,
		PlayMaxMinutes:         45,
		BreakMinMinutes:        5,
		BreakMaxMinutes:        15,
		RecordDir:              "datasets",
		RecordKeys:             false,
		MaxCastDurationSeconds: 30,
		CooldownSeconds:        0,
		OverlayX:               0.5,
		OverlayY:               0.01,
	}
}

// ValidFoodName reports whether name can be a BuffFood: empty, or at most 100
// bytes of printable text. Keys.lua quotes it for Lua 5.1, which cannot read
// the escapes Go writes for anything else.
func ValidFoodName(name string) bool {
	return len(name) <= 100 && utf8.ValidString(name) && !strings.ContainsFunc(name, func(r rune) bool { return !strconv.IsPrint(r) })
}

// Validate clamps/normalizes values to safe ranges.
func (c *Config) Validate() error {
	d := DefaultConfig()
	if c.CastKey == "" {
		c.CastKey = d.CastKey
	}
	if c.ReelMethod == "" {
		c.ReelMethod = d.ReelMethod
	}
	c.InteractKey = strings.TrimSpace(c.InteractKey)
	if !slices.Contains(WaterBuffs, c.WaterBuff) {
		c.WaterBuff = ""
	}
	if c.BuffFood = strings.TrimSpace(c.BuffFood); !ValidFoodName(c.BuffFood) {
		c.BuffFood = ""
	}
	c.ESP32Port = strings.ToUpper(strings.TrimSpace(c.ESP32Port))
	if c.OverlayX < 0 || c.OverlayX > 1 {
		c.OverlayX = d.OverlayX
	}
	if c.OverlayY < 0 || c.OverlayY > 1 {
		c.OverlayY = d.OverlayY
	}
	if c.MaxFailedCasts <= 0 {
		c.MaxFailedCasts = d.MaxFailedCasts
	}
	if c.MaxSessionMinutes <= 0 {
		c.MaxSessionMinutes = d.MaxSessionMinutes
	}
	if c.PlayMinMinutes == 0 {
		c.PlayMinMinutes = d.PlayMinMinutes
	}
	if c.PlayMaxMinutes == 0 {
		c.PlayMaxMinutes = d.PlayMaxMinutes
	}
	if c.BreakMinMinutes == 0 {
		c.BreakMinMinutes = d.BreakMinMinutes
	}
	if c.BreakMaxMinutes == 0 {
		c.BreakMaxMinutes = d.BreakMaxMinutes
	}
	c.LogoutKey = strings.TrimSpace(c.LogoutKey)
	if c.RecordDir == "" {
		c.RecordDir = d.RecordDir
	}
	c.MaxCastDurationSeconds = min(max(c.MaxCastDurationSeconds, 5), 180)
	c.CooldownSeconds = min(max(c.CooldownSeconds, 0), 60)
	c.Screen = max(c.Screen, 0)
	return nil
}

// Load attempts to read configuration from the given JSON file path. If the file does not
// exist it returns DefaultConfig(). On JSON error it returns defaults with the error.
func Load(path string) (*Config, error) {
	cfg := DefaultConfig()
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return cfg, err
	}
	if err := json.Unmarshal(data, cfg); err != nil {
		return cfg, err
	}
	// Files saved before the rename keep their key; a silent F3 could press the wrong one.
	var saved struct {
		CastKey string `json:"cast_key"`
		ReelKey string `json:"reel_key"`
	}
	if err := json.Unmarshal(data, &saved); err == nil && saved.CastKey == "" && saved.ReelKey != "" {
		cfg.CastKey = saved.ReelKey
	}
	_ = cfg.Validate()
	return cfg, nil
}

// Save writes the configuration to the given path in JSON format.
func (c *Config) Save(path string) error {
	_ = c.Validate()
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	return enc.Encode(c)
}
