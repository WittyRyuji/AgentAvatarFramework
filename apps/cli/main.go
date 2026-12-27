// Command aaf is the unified Agent Avatar Framework (AAF) CLI, fail-open ADE hook runner,
// pure-Go MCP stdio server, pack validator, and ADE adapter config exporter
// supporting Antigravity (AG), Codex, WorkBuddy, and DeepSeek Harness (DSH).
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/WittyRyuji/AgentAvatarFramework/adapters/antigravity"
	"github.com/WittyRyuji/AgentAvatarFramework/adapters/codex"
	"github.com/WittyRyuji/AgentAvatarFramework/adapters/common"
	"github.com/WittyRyuji/AgentAvatarFramework/adapters/dsh"
	"github.com/WittyRyuji/AgentAvatarFramework/adapters/workbuddy"
	"github.com/WittyRyuji/AgentAvatarFramework/core/avatar"
	"github.com/WittyRyuji/AgentAvatarFramework/core/schema"
	"github.com/WittyRyuji/AgentAvatarFramework/core/stage"
)

const cliVersion = "0.2.1"

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printUsage(stdout)
		return 0
	}
	switch strings.ToLower(strings.TrimSpace(args[0])) {
	case "-h", "--help", "help":
		printUsage(stdout)
		return 0
	case "-v", "--version", "version":
		fmt.Fprintf(stdout, "aaf %s (protocol %s)\n", cliVersion, schema.ProtocolVersion)
		return 0
	case "status":
		return cmdStatus(args[1:], stdout, stderr)
	case "emit":
		return cmdEmit(args[1:], stdout, stderr)
	case "hook":
		return cmdHook(args[1:], stdin)
	case "mcp":
		return cmdMCP(args[1:], stdin, stdout, stderr)
	case "pack":
		return cmdPack(args[1:], stdout, stderr)
	case "config":
		return cmdConfig(args[1:], stdout, stderr)
	case "behavior":
		return cmdBehavior(args[1:], stdout, stderr)
	case "install":
		return cmdInstall(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "unknown command %q\n", args[0])
		printUsage(stderr)
		return 2
	}
}

func printUsage(w io.Writer) {
	fmt.Fprint(w, `Agent Avatar Framework (AAF) CLI

Usage:
  aaf status   [--discovery <runtime.json>]
  aaf emit     --adapter <id> --session <id> --state <state> [--label ...] [--title ...] [--detail ...] [--question ...]
  aaf hook     <antigravity|codex|codex-notify|workbuddy|dsh> [event_name] [json_arg]
  aaf mcp      --adapter <antigravity|codex|workbuddy|dsh|custom> [--label ...] [--host-exe ...]
  aaf pack     <list|activate <id>|validate <dir-or-.aafpack>>
  aaf config   [--peek-side <px>] [--peek-window-top <px>] [--peek-taskbar <px>] [--reset] [--json]
  aaf behavior <home|stroll|peek_side|peek_left|peek_right|peek_window_top|peek_bottom>
  aaf install  <antigravity|codex|workbuddy|dsh|all> [--out <dir>] [--bin <aaf-exe-path>]
`)
}

func cmdStatus(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("status", flag.ContinueOnError)
	fs.SetOutput(stderr)
	disc := fs.String("discovery", "", "Path to runtime.json")
	jsonOut := fs.Bool("json", false, "Output raw JSON")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	cli, d, err := common.DiscoverClient(*disc, 1200*time.Millisecond)
	if err != nil {
		fmt.Fprintf(stderr, "AAF runtime not running or unreachable: %v\n", err)
		return 1
	}
	ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
	defer cancel()
	health, err := cli.Health(ctx)
	if err != nil {
		fmt.Fprintf(stderr, "GET /v1/health failed (%s): %v\n", cli.BaseURL, err)
		return 1
	}
	sess, err := cli.Sessions(ctx)
	if err != nil {
		fmt.Fprintf(stderr, "GET /v1/sessions failed: %v\n", err)
		return 1
	}
	if *jsonOut {
		_ = json.NewEncoder(stdout).Encode(map[string]any{"discovery": d, "health": health, "sessions": sess})
		return 0
	}
	fmt.Fprintf(stdout, "AAF Runtime: %s (PID %d, protocol %s)\n", cli.BaseURL, d.PID, d.ProtocolVersion)
	if ap, ok := health["activePack"].(map[string]any); ok {
		fmt.Fprintf(stdout, "Active Pack: %v (%v v%v)\n", ap["name"], ap["id"], ap["version"])
	}
	fmt.Fprintf(stdout, "Aggregate  : state=%s | active=%d | unread=%d | totalSessions=%d\n",
		sess.State, sess.ActiveCount, len(sess.Unread), len(sess.ActiveSessions))
	for _, s := range sess.ActiveSessions {
		badge := ""
		if s.Unread {
			badge = fmt.Sprintf(" [UNREAD:%s]", s.UnreadState)
		}
		fmt.Fprintf(stdout, "  - [%s] %s (%s): %s%s\n", s.SourceLabel, s.Title, s.Key, s.State, badge)
	}
	return 0
}

func cmdEmit(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("emit", flag.ContinueOnError)
	fs.SetOutput(stderr)
	disc := fs.String("discovery", "", "Path to runtime.json")
	adapterID := fs.String("adapter", "cli", "Adapter ID (antigravity|codex|workbuddy|dsh|...)")
	label := fs.String("label", "", "Short badge label (e.g. AG, Codex, WorkBuddy, DSH)")
	sessionID := fs.String("session", "_default", "Session ID")
	state := fs.String("state", "working", "State (idle|working|asking|done|error|custom)")
	fallback := fs.String("fallback", "", "Optional backbone fallback state for custom states")
	title := fs.String("title", "", "Short session title")
	detail := fs.String("detail", "", "Short status detail")
	question := fs.String("question", "", "Question text when state=asking")
	hostExe := fs.String("host-exe", "", "Optional host exe name for window_focus jump")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	ev := schema.Event{
		AdapterID:     *adapterID,
		SourceLabel:   *label,
		SessionID:     *sessionID,
		Title:         *title,
		State:         schema.NormalizeState(*state),
		FallbackState: schema.NormalizeState(*fallback),
		Detail:        *detail,
		Question:      *question,
		Reason:        "cli_emit",
	}
	if strings.TrimSpace(*hostExe) != "" {
		ev.JumpAction = &schema.JumpAction{
			Type:        schema.JumpWindowFocus,
			HostExe:     strings.TrimSpace(*hostExe),
			WindowTitle: ev.Title,
		}
	}
	cli, _, err := common.DiscoverClient(*disc, 1200*time.Millisecond)
	if err != nil {
		fmt.Fprintf(stderr, "discover runtime: %v\n", err)
		return 1
	}
	ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
	defer cancel()
	res, err := cli.Emit(ctx, ev)
	if err != nil {
		fmt.Fprintf(stderr, "emit failed: %v\n", err)
		return 1
	}
	_ = json.NewEncoder(stdout).Encode(res)
	return 0
}

// cmdHook executes ultra-fast, strictly fail-open ADE lifecycle hooks (always returns exit code 0).
func cmdHook(args []string, stdin io.Reader) int {
	if len(args) == 0 {
		return 0
	}
	var (
		discPath string
		dbgPath  string
		pos      []string
	)
	for _, a := range args {
		switch {
		case strings.HasPrefix(a, "--discovery="):
			discPath = strings.TrimPrefix(a, "--discovery=")
		case strings.HasPrefix(a, "--debug-log="):
			dbgPath = strings.TrimPrefix(a, "--debug-log=")
		default:
			pos = append(pos, a)
		}
	}
	if len(pos) == 0 {
		return 0
	}
	target := strings.ToLower(strings.TrimSpace(pos[0]))
	evName := ""
	if len(pos) >= 2 {
		evName = pos[1]
	}

	var (
		ev         schema.Event
		ok         bool
		rawPayload []byte
	)

	switch target {
	case "codex-notify":
		jsonArg := ""
		if len(pos) >= 2 {
			jsonArg = pos[len(pos)-1]
		}
		if strings.TrimSpace(jsonArg) == "" {
			rawPayload = readStdinNonEmpty(stdin)
			jsonArg = string(rawPayload)
		} else {
			rawPayload = []byte(jsonArg)
		}
		ev, ok = codex.ParseNotify(jsonArg)

	case "antigravity", "ag":
		rawPayload = readStdinNonEmpty(stdin)
		ev, ok = antigravity.ParseHook(evName, rawPayload)

	case "codex":
		rawPayload = readStdinNonEmpty(stdin)
		ev, ok = codex.ParseHook(evName, rawPayload)

	case "workbuddy", "wb":
		rawPayload = readStdinNonEmpty(stdin)
		ev, ok = workbuddy.ParseHook(evName, rawPayload)

	case "dsh", "deepseek":
		rawPayload = readStdinNonEmpty(stdin)
		ev, ok = dsh.ParseHook(evName, rawPayload)

	default:
		return 0
	}

	dumpHookDebug(dbgPath, target, evName, rawPayload, ev, ok)
	if ok {
		_ = common.EmitFailOpen(discPath, ev)
	}
	return 0
}

func dumpHookDebug(explicitPath, target, evName string, raw []byte, ev schema.Event, parsed bool) {
	logPath := strings.TrimSpace(explicitPath)
	if logPath == "" {
		logPath = strings.TrimSpace(os.Getenv("AAF_HOOK_DEBUG_LOG"))
	}
	if logPath == "" {
		return
	}
	rec := map[string]any{
		"ts":         time.Now().UTC().Format(time.RFC3339Nano),
		"target":     target,
		"eventArg":   evName,
		"parsed":     parsed,
		"rawStdin":   string(raw),
		"mapped":     ev,
		"hasAGLS":    os.Getenv("ANTIGRAVITY_LS_ADDRESS") != "",
		"hasAGCSRF":  os.Getenv("ANTIGRAVITY_CSRF_TOKEN") != "",
		"workingDir": func() string { d, _ := os.Getwd(); return d }(),
	}
	b, err := json.Marshal(rec)
	if err != nil {
		return
	}
	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer func() { _ = f.Close() }()
	_, _ = f.Write(append(b, '\n'))
}

func readStdinNonEmpty(r io.Reader) []byte {
	if r == nil {
		return nil
	}
	if f, ok := r.(*os.File); ok {
		if info, err := f.Stat(); err == nil && (info.Mode()&os.ModeCharDevice) != 0 {
			return nil
		}
	}
	b, _ := io.ReadAll(io.LimitReader(r, 1<<20))
	return b
}

func cmdMCP(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("mcp", flag.ContinueOnError)
	fs.SetOutput(stderr)
	adapterID := fs.String("adapter", "mcp", "Adapter ID (antigravity|codex|workbuddy|dsh|custom)")
	label := fs.String("label", "", "Display badge label")
	hostExe := fs.String("host-exe", "", "Host executable name for window focus")
	disc := fs.String("discovery", "", "Optional runtime.json path")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	lbl := strings.TrimSpace(*label)
	exe := strings.TrimSpace(*hostExe)
	switch strings.ToLower(strings.TrimSpace(*adapterID)) {
	case "antigravity", "ag":
		*adapterID = antigravity.AdapterID
		if lbl == "" {
			lbl = antigravity.SourceLabel
		}
		if exe == "" {
			exe = antigravity.HostExe
		}
	case "codex":
		*adapterID = codex.AdapterID
		if lbl == "" {
			lbl = codex.SourceLabel
		}
		if exe == "" {
			exe = codex.HostExe
		}
	case "workbuddy", "wb":
		*adapterID = workbuddy.AdapterID
		if lbl == "" {
			lbl = workbuddy.SourceLabel
		}
		if exe == "" {
			exe = workbuddy.HostExe
		}
	case "dsh", "deepseek":
		*adapterID = dsh.AdapterID
		if lbl == "" {
			lbl = dsh.SourceLabel
		}
		if exe == "" {
			exe = dsh.HostExe
		}
	}

	srv := &common.MCPServer{
		AdapterID:     *adapterID,
		SourceLabel:   lbl,
		HostExe:       exe,
		DiscoveryPath: *disc,
		Version:       cliVersion,
	}
	if err := srv.ServeStdio(context.Background(), stdin, stdout); err != nil {
		fmt.Fprintf(stderr, "mcp server error: %v\n", err)
		return 1
	}
	return 0
}

func cmdPack(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "usage: aaf pack <list|activate <id>|validate <dir-or-.aafpack>|build <srcDir> <out.aafpack>>")
		return 2
	}
	sub := strings.ToLower(strings.TrimSpace(args[0]))
	switch sub {
	case "build":
		if len(args) < 3 {
			fmt.Fprintln(stderr, "usage: aaf pack build <srcDir> <out.aafpack>")
			return 2
		}
		p, sz, err := avatar.BuildPack(args[1], args[2])
		if err != nil {
			fmt.Fprintf(stderr, "BUILD FAILED: %v\n", err)
			return 1
		}
		fmt.Fprintf(stdout, "BUILT PACK: %s (%s v%s) -> %s (%.2f MB)\n",
			p.Config.Meta.Name, p.Config.Meta.ID, p.Config.Meta.Version, args[2], float64(sz)/(1024*1024))
		return 0
	case "validate":
		if len(args) < 2 {
			fmt.Fprintln(stderr, "usage: aaf pack validate <dir-or-.aafpack>")
			return 2
		}
		target := args[1]
		info, err := os.Stat(target)
		if err != nil {
			fmt.Fprintf(stderr, "stat %s: %v\n", target, err)
			return 1
		}
		var p *avatar.Pack
		if info.IsDir() {
			p, err = avatar.LoadDir(target)
		} else {
			tmp, mkErr := os.MkdirTemp("", "aaf-validate-*")
			if mkErr != nil {
				fmt.Fprintf(stderr, "temp dir: %v\n", mkErr)
				return 1
			}
			defer func() { _ = os.RemoveAll(tmp) }()
			p, err = avatar.ExtractPack(target, tmp)
		}
		if err != nil {
			fmt.Fprintf(stderr, "INVALID PACK: %v\n", err)
			return 1
		}
		fmt.Fprintf(stdout, "VALID PACK: %s (%s v%s) | renderer=%s | states=%d | hitboxes=%d\n",
			p.Config.Meta.Name, p.Config.Meta.ID, p.Config.Meta.Version,
			p.Config.Renderer.Type, len(p.Config.States), len(p.Config.Hitboxes))
		return 0

	case "list":
		cli, _, err := common.DiscoverClient("", 1200*time.Millisecond)
		if err != nil {
			fmt.Fprintf(stderr, "discover runtime: %v\n", err)
			return 1
		}
		res, err := cli.ListPacks(context.Background())
		if err != nil {
			fmt.Fprintf(stderr, "GET /v1/packs: %v\n", err)
			return 1
		}
		b, _ := json.MarshalIndent(res, "", "  ")
		fmt.Fprintln(stdout, string(b))
		return 0

	case "activate":
		if len(args) < 2 {
			fmt.Fprintln(stderr, "usage: aaf pack activate <pack-id>")
			return 2
		}
		cli, _, err := common.DiscoverClient("", 1200*time.Millisecond)
		if err != nil {
			fmt.Fprintf(stderr, "discover runtime: %v\n", err)
			return 1
		}
		res, err := cli.ActivatePack(context.Background(), args[1])
		if err != nil {
			fmt.Fprintf(stderr, "POST /v1/packs/activate: %v\n", err)
			return 1
		}
		b, _ := json.MarshalIndent(res, "", "  ")
		fmt.Fprintln(stdout, string(b))
		return 0

	default:
		fmt.Fprintf(stderr, "unknown pack subcommand %q\n", sub)
		return 2
	}
}

func cmdInstall(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "usage: aaf install <antigravity|codex|workbuddy|dsh|all> [--out <dir>] [--bin <aaf-exe-path>]")
		return 2
	}
	target := strings.ToLower(strings.TrimSpace(args[0]))
	fs := flag.NewFlagSet("install", flag.ContinueOnError)
	fs.SetOutput(stderr)
	outDir := fs.String("out", "", "Output directory for generated adapter bundles (defaults to %LOCALAPPDATA%\\AAF\\adapters)")
	binPath := fs.String("bin", "", "Path to aaf binary (defaults to current executable)")
	if err := fs.Parse(args[1:]); err != nil {
		return 2
	}

	aafBin := strings.TrimSpace(*binPath)
	if aafBin == "" {
		if exe, err := os.Executable(); err == nil && exe != "" {
			aafBin = exe
		} else {
			aafBin = "aaf"
		}
	}
	baseOut := strings.TrimSpace(*outDir)
	if baseOut == "" {
		baseOut = filepath.Join(filepath.Dir(schema.DefaultDiscoveryPath()), "adapters")
	}

	targets := []string{target}
	if target == "all" {
		targets = []string{"antigravity", "codex", "workbuddy", "dsh"}
	}

	for _, t := range targets {
		var (
			files []string
			err   error
			sub   string
		)
		switch t {
		case "antigravity", "ag":
			sub = filepath.Join(baseOut, "antigravity")
			files, err = antigravity.WritePluginBundle(sub, aafBin)
		case "codex":
			sub = filepath.Join(baseOut, "codex")
			files, err = codex.WritePluginBundle(sub, aafBin)
		case "workbuddy", "wb":
			sub = filepath.Join(baseOut, "workbuddy", "aaf-companion")
			files, err = workbuddy.WritePluginBundle(sub, aafBin)
		case "dsh", "deepseek":
			sub = filepath.Join(baseOut, "dsh")
			files, err = dsh.WriteConfigBundle(sub, aafBin)
		default:
			fmt.Fprintf(stderr, "unsupported adapter %q (supported: antigravity, codex, workbuddy, dsh, all)\n", t)
			return 2
		}
		if err != nil {
			fmt.Fprintf(stderr, "install %s failed: %v\n", t, err)
			return 1
		}
		fmt.Fprintf(stdout, "[%s] generated %d file(s) in %s:\n", t, len(files), sub)
		for _, f := range files {
			fmt.Fprintf(stdout, "  - %s\n", f)
		}
		if t == "codex" {
			fmt.Fprintf(stdout, "Register: codex plugin marketplace add %q\n", filepath.ToSlash(sub))
			fmt.Fprintln(stdout, "Install:  codex plugin add aaf-codex@agent-avatar-framework")
			fmt.Fprintln(stdout, "Then restart Codex Desktop and review the plugin in Settings > Hooks.")
		}
	}
	return 0
}

func cmdConfig(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("config", flag.ContinueOnError)
	fs.SetOutput(stderr)
	disc := fs.String("discovery", "", "Path to runtime.json")
	cfgPath := fs.String("config", "", "Path to config.toml (offline fallback)")
	peekSide := fs.Int("peek-side", 0, "Mirrored horizontal pixel offset for side peeks (+px tucks deeper into edge: right +px / left -px; -px pulls inward)")
	peekTop := fs.Int("peek-window-top", 0, "Vertical pixel offset for window-top peek (+px down, -px up)")
	peekTaskbar := fs.Int("peek-taskbar", 0, "Vertical pixel offset for taskbar peek (+px down, -px up)")
	reset := fs.Bool("reset", false, "Reset all 3 peek pixel offsets to 0")
	jsonOut := fs.Bool("json", false, "Output raw JSON")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	setFlags := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { setFlags[f.Name] = true })

	patch := map[string]any{}
	if *reset {
		patch["peekSideOffsetPx"] = 0
		patch["peekWindowTopOffsetPx"] = 0
		patch["peekTaskbarOffsetPx"] = 0
	}
	if setFlags["peek-side"] {
		patch["peekSideOffsetPx"] = stage.ClampPeekOffsetPx(*peekSide)
	}
	if setFlags["peek-window-top"] {
		patch["peekWindowTopOffsetPx"] = stage.ClampPeekOffsetPx(*peekTop)
	}
	if setFlags["peek-taskbar"] {
		patch["peekTaskbarOffsetPx"] = stage.ClampPeekOffsetPx(*peekTaskbar)
	}

	// Prefer talking to live aaf-runtime so desktop window repositions immediately.
	if cli, _, err := common.DiscoverClient(*disc, 1200*time.Millisecond); err == nil {
		ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
		defer cancel()
		var (
			res  map[string]any
			rErr error
		)
		if len(patch) > 0 {
			res, rErr = cli.UpdateConfig(ctx, patch)
		} else {
			res, rErr = cli.GetConfig(ctx)
		}
		if rErr == nil {
			if *jsonOut {
				_ = json.NewEncoder(stdout).Encode(res)
				return 0
			}
			fmt.Fprintf(stdout, "AAF Runtime Config (live: %s)\n", cli.BaseURL)
			fmt.Fprintf(stdout, "  peek_side_offset_px       : %v (effective: %v px; right +%v / left -%v)\n",
				res["peekSideOffsetPx"], res["effectiveSideOffsetPx"], res["effectiveSideOffsetPx"], res["effectiveSideOffsetPx"])
			fmt.Fprintf(stdout, "  peek_window_top_offset_px : %v (effective: %v px; +down / -up)\n",
				res["peekWindowTopOffsetPx"], res["effectiveWindowTopOffsetPx"])
			fmt.Fprintf(stdout, "  peek_taskbar_offset_px    : %v (effective: %v px; +down / -up)\n",
				res["peekTaskbarOffsetPx"], res["effectiveTaskbarOffsetPx"])
			return 0
		}
	}

	// Offline fallback: read/write config.toml directly.
	path := strings.TrimSpace(*cfgPath)
	if path == "" {
		path = stage.DefaultConfigPath()
	}
	cfg := stage.LoadRuntimeConfig(path)
	if len(patch) > 0 {
		if v, ok := patch["peekSideOffsetPx"].(int); ok {
			cfg.PeekSideOffsetPx = v
		}
		if v, ok := patch["peekWindowTopOffsetPx"].(int); ok {
			cfg.PeekWindowTopOffsetPx = v
		}
		if v, ok := patch["peekTaskbarOffsetPx"].(int); ok {
			cfg.PeekTaskbarOffsetPx = v
		}
		if err := stage.SaveRuntimeConfig(path, cfg); err != nil {
			fmt.Fprintf(stderr, "save config %s failed: %v\n", path, err)
			return 1
		}
	}
	if *jsonOut {
		_ = json.NewEncoder(stdout).Encode(map[string]any{
			"path":                  path,
			"peekSideOffsetPx":      cfg.PeekSideOffsetPx,
			"peekWindowTopOffsetPx": cfg.PeekWindowTopOffsetPx,
			"peekTaskbarOffsetPx":   cfg.PeekTaskbarOffsetPx,
		})
		return 0
	}
	fmt.Fprintf(stdout, "AAF Config (offline: %s)\n", path)
	fmt.Fprintf(stdout, "  peek_side_offset_px       : %d px (right +%d / left -%d)\n", cfg.PeekSideOffsetPx, cfg.PeekSideOffsetPx, cfg.PeekSideOffsetPx)
	fmt.Fprintf(stdout, "  peek_window_top_offset_px : %d px (+down / -up)\n", cfg.PeekWindowTopOffsetPx)
	fmt.Fprintf(stdout, "  peek_taskbar_offset_px    : %d px (+down / -up)\n", cfg.PeekTaskbarOffsetPx)
	return 0
}

func cmdBehavior(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "usage: aaf behavior <home|stroll|peek_side|peek_left|peek_right|peek_window_top|peek_bottom>")
		return 2
	}
	beh := strings.ToLower(strings.TrimSpace(args[0]))
	fs := flag.NewFlagSet("behavior", flag.ContinueOnError)
	fs.SetOutput(stderr)
	disc := fs.String("discovery", "", "Path to runtime.json")
	if err := fs.Parse(args[1:]); err != nil {
		return 2
	}
	cli, _, err := common.DiscoverClient(*disc, 1200*time.Millisecond)
	if err != nil {
		fmt.Fprintf(stderr, "AAF runtime not running or unreachable: %v\n", err)
		return 1
	}
	ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
	defer cancel()
	if _, err := cli.TriggerBehavior(ctx, beh); err != nil {
		fmt.Fprintf(stderr, "POST /v1/behavior failed: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "Triggered behavior: %s\n", beh)
	return 0
}
