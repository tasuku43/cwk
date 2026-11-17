package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	appauthn "github.com/tasuku43/cwk/internal/app/authn"
	"github.com/tasuku43/cwk/internal/app/chatworkcmd"
	"github.com/tasuku43/cwk/internal/app/configcmd"
	"github.com/tasuku43/cwk/internal/domain/commandselection"
	"github.com/tasuku43/cwk/internal/domain/fault"
	"github.com/tasuku43/cwk/internal/domain/operation"
	"github.com/tasuku43/cwk/internal/infra/commandconfig"
	"github.com/tasuku43/cwk/internal/infra/terminalui"
)

type fakeConfigTerminalOpener struct {
	openErr    error
	width      int
	height     int
	sizes      []fakeConfigTerminalSize
	sizeErr    error
	readErr    error
	closeErr   error
	opens      int
	last       *fakeConfigTerminalSession
	beforeOpen func()
}

func (o *fakeConfigTerminalOpener) Open(input io.Reader, _ io.Writer) (terminalui.Session, error) {
	o.opens++
	if o.beforeOpen != nil {
		o.beforeOpen()
	}
	if o.openErr != nil {
		return nil, o.openErr
	}
	width, height := o.width, o.height
	if width == 0 {
		width = 120
	}
	if height == 0 {
		height = 12
	}
	o.last = &fakeConfigTerminalSession{
		reader: input, width: width, height: height, sizes: append([]fakeConfigTerminalSize(nil), o.sizes...),
		sizeErr: o.sizeErr, readErr: o.readErr, closeErr: o.closeErr,
	}
	return o.last, nil
}

type fakeConfigTerminalSize struct {
	width, height int
	err           error
}

type fakeConfigTerminalSession struct {
	reader        io.Reader
	width, height int
	sizes         []fakeConfigTerminalSize
	sizeCalls     int
	sizeErr       error
	readErr       error
	closeErr      error
	closed        bool
	closes        int
}

func (s *fakeConfigTerminalSession) Size() (int, int, error) {
	if len(s.sizes) != 0 {
		index := s.sizeCalls
		if index >= len(s.sizes) {
			index = len(s.sizes) - 1
		}
		s.sizeCalls++
		return s.sizes[index].width, s.sizes[index].height, s.sizes[index].err
	}
	return s.width, s.height, s.sizeErr
}

func (s *fakeConfigTerminalSession) Read(ctx context.Context, buffer []byte) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if s.readErr != nil {
		return 0, s.readErr
	}
	if reader, ok := s.reader.(interface {
		ReadContext(context.Context, []byte) (int, error)
	}); ok {
		return reader.ReadContext(ctx, buffer)
	}
	return s.reader.Read(buffer)
}

func (s *fakeConfigTerminalSession) Close() error {
	s.closes++
	s.closed = true
	return s.closeErr
}

type commandSelectionHarness struct {
	base     string
	store    *commandconfig.FileStore
	command  *CLI
	terminal *fakeConfigTerminalOpener
	stdout   *bytes.Buffer
	stderr   *bytes.Buffer
}

func newCommandSelectionHarness(t *testing.T, input io.Reader) *commandSelectionHarness {
	t.Helper()
	base := t.TempDir()
	store := commandconfig.NewFileStoreAt(base)
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}
	command := newCLI(input, stdout, stderr, DefaultCatalog(), passingInspector("unused"))
	terminal := &fakeConfigTerminalOpener{}
	command.terminal = terminal
	command.commandSelection = configcmd.New(store)
	return &commandSelectionHarness{
		base: base, store: store, command: command, terminal: terminal, stdout: stdout, stderr: stderr,
	}
}

func (h *commandSelectionHarness) reset(input io.Reader) {
	h.command.In = input
	h.stdout.Reset()
	h.stderr.Reset()
	h.terminal = &fakeConfigTerminalOpener{}
	h.command.terminal = h.terminal
}

func saveCommandSelection(t *testing.T, store *commandconfig.FileStore, paths []string) {
	t.Helper()
	profile, err := commandselection.New(paths)
	if err != nil {
		t.Fatalf("commandselection.New(%v): %v", paths, err)
	}
	if err := store.Save(context.Background(), profile); err != nil {
		t.Fatalf("store.Save(%v): %v", paths, err)
	}
}

func loadCommandSelection(t *testing.T, store *commandconfig.FileStore) []string {
	t.Helper()
	profile, configured, err := store.Load(context.Background())
	if err != nil {
		t.Fatalf("store.Load(): %v", err)
	}
	if !configured {
		t.Fatal("store.Load() reports an absent profile")
	}
	return profile.EnabledCommands()
}

func configurableCommandPaths(catalog Catalog) []string {
	commands := catalog.ConfigurableCommands()
	paths := make([]string, len(commands))
	for index, command := range commands {
		paths[index] = command.Path
	}
	return paths
}

func TestMissingProfileRequiresConfigAndExplainsTheReducedHelpView(t *testing.T) {
	h := newCommandSelectionHarness(t, strings.NewReader(""))
	factoryCalls := 0
	h.command.chatworkFactory = func(context.Context) (*chatworkcmd.Service, *appauthn.Gate, error) {
		factoryCalls++
		return nil, nil, errors.New("must not resolve authentication")
	}

	if code := runCLI(h.command, []string{"help"}); code != ExitOK {
		t.Fatalf("root help exit=%d stderr=%q", code, h.stderr.String())
	}
	for _, want := range []string{
		"config が未設定のため、このcwkで実行できるのは制御コマンドだけです。",
		"cwk config",
		"エージェントの選択ミスとトークン消費も抑えられます。",
	} {
		if !strings.Contains(h.stdout.String(), want) {
			t.Errorf("root help lacks %q:\n%s", want, h.stdout.String())
		}
	}
	if strings.Contains(h.stdout.String(), "名前空間:") || strings.Contains(h.stdout.String(), "rooms") {
		t.Fatalf("unconfigured root help leaked Chatwork commands:\n%s", h.stdout.String())
	}
	if !strings.Contains(h.stdout.String(), "全体全文検索とリアクション集計はありません。") ||
		strings.Contains(h.stdout.String(), "代替は 'cwk messages list --help'") {
		t.Fatalf("unconfigured root help did not preserve the limitation while hiding the unavailable alternative:\n%s", h.stdout.String())
	}

	h.reset(strings.NewReader(""))
	if code := runCLI(h.command, []string{"help", "--format", "agent"}); code != ExitUsage {
		t.Fatalf("retired agent help exit=%d stderr=%q", code, h.stderr.String())
	}
	if h.stdout.Len() != 0 || !strings.Contains(h.stderr.String(), "agent 形式は廃止済み") || !strings.Contains(h.stderr.String(), "--help") {
		t.Fatalf("retired agent help stdout=%q stderr=%q", h.stdout.String(), h.stderr.String())
	}

	for _, args := range [][]string{
		{"rooms", "list"},
		{"rooms"},
		{"help", "rooms"},
		{"rooms", "--help"},
	} {
		h.reset(strings.NewReader(""))
		if code := runCLI(h.command, args); code != ExitRejected {
			t.Fatalf("unconfigured invocation %v exit=%d stderr=%q", args, code, h.stderr.String())
		}
		for _, want := range []string{"code: command_selection_required", "cwk config", "トークン消費"} {
			if !strings.Contains(h.stderr.String(), want) {
				t.Errorf("unconfigured invocation %v lacks %q: %s", args, want, h.stderr.String())
			}
		}
	}
	if factoryCalls != 0 {
		t.Fatalf("unconfigured commands resolved PAT %d times", factoryCalls)
	}

	h.reset(strings.NewReader(""))
	if code := runCLI(h.command, []string{"--error-format=json", "rooms", "list"}); code != ExitRejected {
		t.Fatalf("unconfigured JSON invocation exit=%d stderr=%q", code, h.stderr.String())
	}
	var failure errorDocument
	if err := json.Unmarshal(h.stderr.Bytes(), &failure); err != nil {
		t.Fatalf("unconfigured JSON error: %v\n%s", err, h.stderr.String())
	}
	if failure.Error.Kind != fault.KindRejected || failure.Error.Code != "command_selection_required" || failure.Error.Retryable ||
		len(failure.Error.NextActions) != 1 || failure.Error.NextActions[0].Command != "config" {
		t.Fatalf("unconfigured JSON error=%+v", failure.Error)
	}

	h.reset(strings.NewReader(""))
	if code := runCLI(h.command, []string{"unknown"}); code != ExitUsage {
		t.Fatalf("unknown command exit=%d stderr=%q", code, h.stderr.String())
	}
	if !strings.Contains(h.stderr.String(), "code: unknown_command") {
		t.Fatalf("unknown command was mistaken for first-run recovery: %q", h.stderr.String())
	}

	h.reset(strings.NewReader(""))
	if code := runCLI(h.command, []string{"help", "config"}); code != ExitOK {
		t.Fatalf("config help exit=%d stderr=%q", code, h.stderr.String())
	}
}

func configKeysForSelection(catalog Catalog, initial, target []string) string {
	initialSet := stringSet(initial)
	targetSet := stringSet(target)
	var keys strings.Builder
	cursor := 0
	for index, command := range catalog.ConfigurableCommands() {
		if initialSet[command.Path] == targetSet[command.Path] {
			continue
		}
		for cursor < index {
			keys.WriteString("\x1b[B")
			cursor++
		}
		keys.WriteByte(' ')
	}
	keys.WriteByte('\r')
	return keys.String()
}

func stringSet(values []string) map[string]bool {
	set := make(map[string]bool, len(values))
	for _, value := range values {
		set[value] = true
	}
	return set
}

func withoutPrefix(values []string, prefix string) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		if !strings.HasPrefix(value, prefix) {
			result = append(result, value)
		}
	}
	return result
}

func TestConfigIsOneAlwaysOnInteractiveCommandAndLegacyPathsAreGone(t *testing.T) {
	catalog := DefaultCatalog()
	if _, found := catalog.Lookup("config"); !found {
		t.Fatal("exact config command is missing")
	}
	for _, old := range []string{"config show", "config edit"} {
		if _, found := catalog.Lookup(old); found {
			t.Fatalf("legacy command %q remains in catalog", old)
		}
	}
	wantAlways := []string{"doctor", "help", "version", "config"}
	if got := catalogPaths(NewCatalog(catalog.AlwaysCommands()...)); !reflect.DeepEqual(got, wantAlways) {
		t.Fatalf("always-on paths = %v, want %v", got, wantAlways)
	}
	for _, command := range catalog.ConfigurableCommands() {
		if command.chatwork == nil && command.Path != "messages resolve-link" && command.Path != "messages link" {
			t.Fatalf("non-Chatwork command %q is selectable", command.Path)
		}
	}

	h := newCommandSelectionHarness(t, strings.NewReader("\r"))
	h.command.terminal = &fakeConfigTerminalOpener{openErr: terminalui.ErrNotTerminal}
	if code := runCLI(h.command, []string{"config"}); code != ExitUnavailable {
		t.Fatalf("non-TTY config exit=%d stdout=%q stderr=%q", code, h.stdout.String(), h.stderr.String())
	}
	if h.stdout.Len() != 0 || !strings.Contains(h.stderr.String(), "code: interactive_terminal_required") || !strings.Contains(h.stderr.String(), "cwk help config") {
		t.Fatalf("non-TTY fault = stdout=%q stderr=%q", h.stdout.String(), h.stderr.String())
	}
}

func TestProfileFailureRecoveryIslandDerivesFromCatalogMetadata(t *testing.T) {
	catalog := DefaultCatalog()
	for _, command := range catalog.Commands() {
		scopedHelp := append([]string{"help"}, strings.Fields(command.Path)...)
		if got := commandViewAlwaysInvocation(catalog, scopedHelp); got != !command.Configurable {
			t.Fatalf("scoped help for %q allowed=%v want=%v", command.Path, got, !command.Configurable)
		}
		if command.Path != "help" {
			if got := commandViewAlwaysInvocation(catalog, strings.Fields(command.Path)); got != !command.Configurable {
				t.Fatalf("direct %q allowed=%v want=%v", command.Path, got, !command.Configurable)
			}
		}
	}
	if commandViewAlwaysInvocation(catalog, []string{"help"}) {
		t.Fatal("bare root help must not present an always-only view after profile failure")
	}

	commands := catalog.Commands()
	for index := range commands {
		switch commands[index].Path {
		case "version":
			commands[index].Configurable = true
		case "rooms list":
			commands[index].Configurable = false
		}
	}
	mutated := NewCatalog(commands...)
	if commandViewAlwaysInvocation(mutated, []string{"version"}) {
		t.Fatal("retired always-on path remained hard-coded in the recovery island")
	}
	if !commandViewAlwaysInvocation(mutated, []string{"rooms", "list"}) ||
		!commandViewAlwaysInvocation(mutated, []string{"help", "rooms", "list"}) {
		t.Fatal("new catalog-declared always-on path was not admitted to direct and scoped recovery")
	}
}

func TestConfigTUITogglesInCatalogOrderShowsEffectsAndSavesAfterRestore(t *testing.T) {
	catalog := DefaultCatalog()
	initial := configurableCommandPaths(catalog)
	target := withoutPrefix(initial, "contact-requests ")
	h := newCommandSelectionHarness(t, strings.NewReader(configKeysForSelection(catalog, initial, target)))
	if code := runCLI(h.command, []string{"config"}); code != ExitOK {
		t.Fatalf("config exit=%d stdout=%q stderr=%q", code, h.stdout.String(), h.stderr.String())
	}
	if got := loadCommandSelection(t, h.store); !reflect.DeepEqual(got, target) {
		t.Fatalf("saved paths=%v want=%v", got, target)
	}
	if h.terminal.last == nil || !h.terminal.last.closed || h.terminal.last.closes != 1 {
		t.Fatalf("terminal was not restored exactly once: %+v", h.terminal.last)
	}
	output := h.stdout.String()
	wantResult := string(configSaveSuccessOutput(
		len(target),
		len(initial)-len(target),
		len(initial)-len(target),
		0,
	))
	if !strings.HasSuffix(output, wantResult) {
		t.Errorf("save result suffix = %q, want %q", output, wantResult)
	}
	for _, want := range []string{"[read]", "[create]", "[write]", "コマンドの実行範囲を保存しました。", "件を有効にし、", "件を無効にしました（"} {
		if !strings.Contains(output, want) {
			t.Errorf("output lacks %q:\n%s", want, output)
		}
	}
	for _, forbidden := range []string{"purpose=", "security-boundary=", "source=", "Selectable commands:", "config>", "enabled=", "disabled=", "fingerprint=", "sha256:"} {
		if strings.Contains(output, forbidden) {
			t.Errorf("legacy presentation %q remains:\n%s", forbidden, output)
		}
	}
}

func TestConfigSaveSuccessOutputUsesNaturalJapaneseAndConditionalCleanup(t *testing.T) {
	tests := []struct {
		name    string
		cleaned int
		want    string
	}{
		{
			name: "normal save",
			want: "コマンドの実行範囲を保存しました。\n" +
				"12件を有効にし、21件を無効にしました（22件変更）。\n",
		},
		{
			name:    "old settings cleaned",
			cleaned: 2,
			want: "コマンドの実行範囲を保存しました。\n" +
				"12件を有効にし、21件を無効にしました（22件変更）。\n" +
				"古い設定を2件整理しました。\n",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := string(configSaveSuccessOutput(12, 21, 22, test.cleaned))
			if got != test.want {
				t.Fatalf("success output = %q, want %q", got, test.want)
			}
			for _, forbidden := range []string{"enabled=", "disabled=", "changed=", "stale-removed=", "legacy-removed=", "fingerprint=", "sha256:"} {
				if strings.Contains(got, forbidden) {
					t.Fatalf("success output contains machine-oriented detail %q: %q", forbidden, got)
				}
			}
		})
	}
}

func TestConfigTUIFullWidthSpaceTogglesCurrentItem(t *testing.T) {
	catalog := DefaultCatalog()
	want := configurableCommandPaths(catalog)
	want = append([]string(nil), want[1:]...)
	h := newCommandSelectionHarness(t, strings.NewReader("　\r"))
	if code := runCLI(h.command, []string{"config"}); code != ExitOK {
		t.Fatalf("config exit=%d stdout=%q stderr=%q", code, h.stdout.String(), h.stderr.String())
	}
	if got := loadCommandSelection(t, h.store); !reflect.DeepEqual(got, want) {
		t.Fatalf("saved paths=%v want=%v", got, want)
	}
	if h.terminal.last == nil || !h.terminal.last.closed {
		t.Fatalf("terminal was not restored: %+v", h.terminal.last)
	}
}

func TestBatchedMoveToggleAndSaveRepaintsEachActionableSelection(t *testing.T) {
	catalog := DefaultCatalog()
	choices := catalog.ConfigurableCommands()
	if len(choices) < 2 {
		t.Fatal("selector needs at least two configurable commands")
	}

	// Height four leaves exactly one item row. strings.Reader returns this
	// complete Down, Space, Enter sequence in one terminal read, so the second
	// command cannot be reviewed unless dispatch repaints between decoded keys.
	h := newCommandSelectionHarness(t, strings.NewReader("\x1b[B \r"))
	h.terminal.height = 4
	if code := runCLI(h.command, []string{"config"}); code != ExitOK {
		t.Fatalf("config exit=%d stdout=%q stderr=%q", code, h.stdout.String(), h.stderr.String())
	}

	want := configurableCommandPaths(catalog)
	want = append([]string(nil), want...)
	want = append(want[:1], want[2:]...)
	if got := loadCommandSelection(t, h.store); !reflect.DeepEqual(got, want) {
		t.Fatalf("saved paths=%v want=%v", got, want)
	}
	output := h.stdout.String()
	identity := choices[1].Path
	identityIndex := strings.Index(output, identity)
	savedIndex := strings.Index(output, "コマンドの実行範囲を保存しました。")
	if identityIndex < 0 || savedIndex < 0 || identityIndex >= savedIndex {
		t.Fatalf("batched target %q was not displayed before save:\n%s", identity, output)
	}
}

func TestConfigQuitEOFAndInterruptPreserveTheLastSavedProfile(t *testing.T) {
	before := []string{"rooms list"}
	for _, test := range []struct {
		name     string
		input    string
		wantCode int
		wantText string
	}{
		{name: "q", input: "q", wantCode: ExitOK, wantText: "config は変更されませんでした"},
		{name: "escape", input: "\x1b", wantCode: ExitOK, wantText: "config は変更されませんでした"},
		{name: "EOF", input: "", wantCode: ExitOK, wantText: "config は変更されませんでした"},
		{name: "Ctrl-C", input: string([]byte{0x03}), wantCode: ExitCanceled, wantText: "code: operation_canceled"},
	} {
		t.Run(test.name, func(t *testing.T) {
			h := newCommandSelectionHarness(t, strings.NewReader(test.input))
			saveCommandSelection(t, h.store, before)
			if code := runCLI(h.command, []string{"config"}); code != test.wantCode {
				t.Fatalf("exit=%d stdout=%q stderr=%q", code, h.stdout.String(), h.stderr.String())
			}
			if got := loadCommandSelection(t, h.store); !reflect.DeepEqual(got, before) {
				t.Fatalf("profile changed: got=%v want=%v", got, before)
			}
			if !strings.Contains(h.stdout.String()+h.stderr.String(), test.wantText) {
				t.Fatalf("result lacks %q: stdout=%q stderr=%q", test.wantText, h.stdout.String(), h.stderr.String())
			}
			if h.terminal.last == nil || !h.terminal.last.closed {
				t.Fatal("terminal was not restored")
			}
		})
	}
}

type dataAndEOFReader struct {
	data []byte
}

func (r *dataAndEOFReader) Read(buffer []byte) (int, error) {
	if len(r.data) == 0 {
		return 0, io.EOF
	}
	count := copy(buffer, r.data)
	r.data = r.data[count:]
	return count, io.EOF
}

func TestConfigProcessesTerminalBytesReturnedWithEOF(t *testing.T) {
	h := newCommandSelectionHarness(t, &dataAndEOFReader{data: []byte{'\r'}})
	if code := runCLI(h.command, []string{"config"}); code != ExitOK {
		t.Fatalf("exit=%d stdout=%q stderr=%q", code, h.stdout.String(), h.stderr.String())
	}
	if _, configured, err := h.store.Load(context.Background()); err != nil || !configured {
		t.Fatalf("Enter returned with EOF was not saved: configured=%v err=%v", configured, err)
	}
	if !strings.Contains(h.stdout.String(), "コマンドの実行範囲を保存しました。") {
		t.Fatalf("result=%q", h.stdout.String())
	}
}

type blockingCommandConfigReader struct {
	started chan struct{}
	release chan struct{}
	once    sync.Once
}

func newBlockingCommandConfigReader() *blockingCommandConfigReader {
	return &blockingCommandConfigReader{started: make(chan struct{}), release: make(chan struct{})}
}

func (r *blockingCommandConfigReader) Read([]byte) (int, error) {
	r.once.Do(func() { close(r.started) })
	<-r.release
	return 0, io.EOF
}

func (r *blockingCommandConfigReader) ReadContext(ctx context.Context, _ []byte) (int, error) {
	r.once.Do(func() { close(r.started) })
	select {
	case <-ctx.Done():
		return 0, ctx.Err()
	case <-r.release:
		return 0, io.EOF
	}
}

func TestConfigContextCancellationRestoresTerminalAndWritesNothing(t *testing.T) {
	reader := newBlockingCommandConfigReader()
	h := newCommandSelectionHarness(t, reader)
	before := []string{"rooms list"}
	saveCommandSelection(t, h.store, before)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan int, 1)
	go func() { done <- h.command.RunContext(ctx, []string{"config"}) }()
	select {
	case <-reader.started:
	case <-time.After(2 * time.Second):
		close(reader.release)
		t.Fatal("config did not begin reading")
	}
	cancel()
	select {
	case code := <-done:
		if code != ExitCanceled {
			t.Errorf("exit=%d stderr=%q", code, h.stderr.String())
		}
	case <-time.After(2 * time.Second):
		close(reader.release)
		t.Fatal("config did not honor context cancellation")
	}
	close(reader.release)
	if got := loadCommandSelection(t, h.store); !reflect.DeepEqual(got, before) {
		t.Fatalf("profile changed: got=%v want=%v", got, before)
	}
	if h.terminal.last == nil || !h.terminal.last.closed {
		t.Fatal("terminal was not restored")
	}
}

func TestMalformedProfileFailsTasksButAlwaysOnHelpAndExplicitConfigRepairRemainAvailable(t *testing.T) {
	h := newCommandSelectionHarness(t, strings.NewReader("q"))
	writeMalformedCommandSelection(t, h.base, []byte("{\n"))
	factoryCalls := 0
	h.command.chatworkFactory = func(context.Context) (*chatworkcmd.Service, *appauthn.Gate, error) {
		factoryCalls++
		return nil, nil, errors.New("must not resolve authentication")
	}
	if code := runCLI(h.command, []string{"rooms", "list"}); code != ExitUsage {
		t.Fatalf("task exit=%d stderr=%q", code, h.stderr.String())
	}
	if factoryCalls != 0 || !strings.Contains(h.stderr.String(), "code: command_selection_invalid") {
		t.Fatalf("malformed profile reached PAT or changed fault: calls=%d stderr=%q", factoryCalls, h.stderr.String())
	}

	h.reset(strings.NewReader(""))
	if code := runCLI(h.command, []string{"help"}); code != ExitOK {
		t.Fatalf("root help under invalid profile exit=%d stderr=%q", code, h.stderr.String())
	}
	if !strings.Contains(h.stdout.String(), "Chatwork CLI\n") || !strings.Contains(h.stdout.String(), "rooms") || h.stderr.Len() != 0 {
		t.Fatalf("root help did not use the static full catalog: stdout=%q stderr=%q", h.stdout.String(), h.stderr.String())
	}
	h.reset(strings.NewReader(""))
	if code := runCLI(h.command, []string{"help", "config"}); code != ExitOK {
		t.Fatalf("config help under invalid profile exit=%d stderr=%q", code, h.stderr.String())
	}
	if !strings.Contains(h.stdout.String(), "cwk config") || strings.Contains(h.stdout.String(), "rooms") {
		t.Fatalf("config help under invalid profile is not isolated:\n%s", h.stdout.String())
	}
	h.reset(strings.NewReader(""))
	if code := runCLI(h.command, []string{"version"}); code != ExitOK {
		t.Fatalf("version under invalid profile exit=%d stderr=%q", code, h.stderr.String())
	}
	h.reset(strings.NewReader(""))
	if code := runCLI(h.command, []string{"doctor"}); code != ExitRejected {
		t.Fatalf("doctor under invalid profile exit=%d stdout=%q stderr=%q", code, h.stdout.String(), h.stderr.String())
	}
	if !strings.Contains(h.stdout.String(), "command-selection\tfail\tstate=invalid") {
		t.Fatalf("doctor lacks invalid selection diagnostic:\n%s", h.stdout.String())
	}
	h.reset(strings.NewReader(""))
	if code := runCLI(h.command, []string{"help", "rooms"}); code != ExitOK {
		t.Fatalf("scoped task help under invalid profile exit=%d stderr=%q", code, h.stderr.String())
	}
	if !strings.Contains(h.stdout.String(), "名前空間: rooms") || h.stderr.Len() != 0 {
		t.Fatalf("scoped task help did not use the static full catalog: stdout=%q stderr=%q", h.stdout.String(), h.stderr.String())
	}

	h.reset(strings.NewReader("q"))
	if code := runCLI(h.command, []string{"config"}); code != ExitOK {
		t.Fatalf("repair quit exit=%d stderr=%q", code, h.stderr.String())
	}
	contents, err := os.ReadFile(filepath.Join(h.base, "cwk", "command-selection.json"))
	if err != nil || string(contents) != "{\n" {
		t.Fatalf("quit changed malformed profile: contents=%q err=%v", contents, err)
	}

	h.reset(strings.NewReader("\r"))
	if code := runCLI(h.command, []string{"config"}); code != ExitOK {
		t.Fatalf("repair save exit=%d stdout=%q stderr=%q", code, h.stdout.String(), h.stderr.String())
	}
	if got, want := loadCommandSelection(t, h.store), configurableCommandPaths(DefaultCatalog()); !reflect.DeepEqual(got, want) {
		t.Fatalf("repaired profile=%v want=%v", got, want)
	}
}

func TestUnsafeProfileKeepsAlwaysOnDiagnosticsAvailableAndRefusesSelector(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symbolic-link creation requires platform-specific privileges on Windows")
	}
	h := newCommandSelectionHarness(t, strings.NewReader("\r"))
	app := filepath.Join(h.base, "cwk")
	if err := os.Mkdir(app, 0o700); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(h.base, "target.json")
	if err := os.WriteFile(target, []byte("{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(app, "command-selection.json")); err != nil {
		t.Fatal(err)
	}

	if code := runCLI(h.command, []string{"help"}); code != ExitOK {
		t.Fatalf("unsafe root help exit=%d stdout=%q stderr=%q", code, h.stdout.String(), h.stderr.String())
	}
	if !strings.Contains(h.stdout.String(), "Chatwork CLI\n") || !strings.Contains(h.stdout.String(), "rooms") || h.stderr.Len() != 0 {
		t.Fatalf("unsafe root help did not use the static full catalog: stdout=%q stderr=%q", h.stdout.String(), h.stderr.String())
	}
	h.reset(strings.NewReader(""))
	if code := runCLI(h.command, []string{"help", "config"}); code != ExitOK {
		t.Fatalf("unsafe scoped config help exit=%d stderr=%q", code, h.stderr.String())
	}
	h.reset(strings.NewReader("\r"))
	if code := runCLI(h.command, []string{"config"}); code != ExitUnavailable {
		t.Fatalf("unsafe config exit=%d stdout=%q stderr=%q", code, h.stdout.String(), h.stderr.String())
	}
	if h.terminal.opens != 0 || !strings.Contains(h.stderr.String(), "code: command_selection_file_symlink") || !strings.Contains(h.stderr.String(), "cwk doctor") {
		t.Fatalf("unsafe storage entered selector: opens=%d stderr=%q", h.terminal.opens, h.stderr.String())
	}
	h.reset(strings.NewReader(""))
	if code := runCLI(h.command, []string{"doctor"}); code != ExitRejected {
		t.Fatalf("unsafe doctor exit=%d stdout=%q stderr=%q", code, h.stdout.String(), h.stderr.String())
	}
	if !strings.Contains(h.stdout.String(), "reason=file-symlink") || !strings.Contains(h.stderr.String(), "diagnostic_file_symlink") || !strings.Contains(h.stderr.String(), commandSelectionFileSymlinkRecoveryReason) {
		t.Fatalf("doctor lacks safe storage state:\n%s", h.stdout.String())
	}
	h.reset(strings.NewReader(""))
	if code := runCLI(h.command, []string{"doctor", "--format", "json"}); code != ExitRejected {
		t.Fatalf("doctor JSON exit=%d stderr=%q", code, h.stderr.String())
	}
	if !strings.Contains(h.stdout.String(), "reason=file-symlink") || !strings.Contains(h.stderr.String(), "diagnostic_file_symlink") || strings.Contains(h.stdout.String()+h.stderr.String(), h.base) {
		t.Fatalf("doctor JSON diagnosis or path leak: stdout=%q stderr=%q", h.stdout.String(), h.stderr.String())
	}
	h.reset(strings.NewReader(""))
	if code := runCLI(h.command, []string{"rooms", "list"}); code != ExitUnavailable || !strings.Contains(h.stderr.String(), "command_selection_file_symlink") || strings.Contains(h.stderr.String(), h.base) {
		t.Fatalf("file symlink dispatch exit=%d stderr=%q", code, h.stderr.String())
	}
	contents, err := os.ReadFile(target)
	if err != nil || string(contents) != "{}\n" {
		t.Fatalf("unsafe target changed: contents=%q err=%v", contents, err)
	}
}

func TestUnsafeOwnedDirectoryRejectsConfigAndChatworkBeforeSideEffects(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symbolic-link creation requires platform-specific privileges on Windows")
	}
	h := newCommandSelectionHarness(t, strings.NewReader("\r"))
	target := t.TempDir()
	targetConfig := filepath.Join(target, "command-selection.json")
	before := []byte("{\"schema_version\":1,\"enabled_commands\":[\"rooms list\"]}\n")
	if err := os.WriteFile(targetConfig, before, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(h.base, "cwk")); err != nil {
		t.Fatal(err)
	}
	factoryCalls := 0
	h.command.chatworkFactory = func(context.Context) (*chatworkcmd.Service, *appauthn.Gate, error) {
		factoryCalls++
		return nil, nil, errors.New("must not resolve PAT or initialize Chatwork")
	}

	config, found := DefaultCatalog().Lookup("config")
	if !found {
		t.Fatal("default catalog lacks config")
	}
	var declared *CommandError
	for index := range config.Agent.Errors {
		if config.Agent.Errors[index].Code == "command_selection_directory_symlink" {
			declared = &config.Agent.Errors[index]
			break
		}
	}
	if declared == nil || len(declared.NextActions) != 1 || declared.NextActions[0].Command != "doctor" || declared.NextActions[0].Reason != commandSelectionDirectorySymlinkRecoveryReason {
		t.Fatalf("unsafe selection recovery contract = %+v", declared)
	}

	if code := runCLI(h.command, []string{"config"}); code != ExitUnavailable {
		t.Fatalf("unsafe config exit=%d stdout=%q stderr=%q", code, h.stdout.String(), h.stderr.String())
	}
	if h.terminal.opens != 0 || !strings.Contains(h.stderr.String(), "next_action: cwk doctor — "+commandSelectionDirectorySymlinkRecoveryReason) {
		t.Fatalf("unsafe config entered selector or omitted scoped recovery: opens=%d stderr=%q", h.terminal.opens, h.stderr.String())
	}

	h.reset(strings.NewReader(""))
	if code := runCLI(h.command, []string{"rooms", "list"}); code != ExitUnavailable {
		t.Fatalf("unsafe Chatwork invocation exit=%d stdout=%q stderr=%q", code, h.stdout.String(), h.stderr.String())
	}
	if h.stdout.Len() != 0 || factoryCalls != 0 || h.terminal.opens != 0 ||
		!strings.Contains(h.stderr.String(), "code: command_selection_directory_symlink") ||
		!strings.Contains(h.stderr.String(), "next_action: cwk doctor — "+commandSelectionDirectorySymlinkRecoveryReason) {
		t.Fatalf("unsafe Chatwork invocation crossed a boundary or omitted recovery: stdout=%q stderr=%q factory_calls=%d terminal_opens=%d", h.stdout.String(), h.stderr.String(), factoryCalls, h.terminal.opens)
	}

	h.reset(strings.NewReader(""))
	if code := runCLI(h.command, []string{"doctor"}); code != ExitRejected {
		t.Fatalf("unsafe doctor exit=%d stdout=%q stderr=%q", code, h.stdout.String(), h.stderr.String())
	}
	if !strings.Contains(h.stdout.String(), "reason=directory-symlink") || !strings.Contains(h.stderr.String(), "diagnostic_directory_symlink") || !strings.Contains(h.stderr.String(), commandSelectionDirectorySymlinkRecoveryReason) {
		t.Fatalf("doctor lacks unsafe storage state:\n%s", h.stdout.String())
	}
	h.reset(strings.NewReader(""))
	if code := runCLI(h.command, []string{"doctor", "--format", "json"}); code != ExitRejected {
		t.Fatalf("doctor JSON exit=%d stderr=%q", code, h.stderr.String())
	}
	if !strings.Contains(h.stdout.String(), "reason=directory-symlink") || !strings.Contains(h.stderr.String(), "diagnostic_directory_symlink") || strings.Contains(h.stdout.String()+h.stderr.String(), h.base) || strings.Contains(h.stdout.String()+h.stderr.String(), target) {
		t.Fatalf("doctor JSON diagnosis or path leak: stdout=%q stderr=%q", h.stdout.String(), h.stderr.String())
	}
	after, err := os.ReadFile(targetConfig)
	if err != nil || string(after) != string(before) {
		t.Fatalf("unsafe directory target changed: contents=%q err=%v", after, err)
	}
}

type unavailableCommandSelectionStore struct{}

func (unavailableCommandSelectionStore) Load(context.Context) (commandselection.Profile, bool, error) {
	return commandselection.Profile{}, false, fault.New(fault.KindUnavailable, "command_selection_unavailable", "command selection is unavailable", true)
}

func (unavailableCommandSelectionStore) Save(context.Context, commandselection.Profile) error {
	return errors.New("must not save unavailable configuration")
}

func TestUnavailableProfileRoutesConfigToDoctorAndDoctorRemainsReadOnly(t *testing.T) {
	var stdout, stderr bytes.Buffer
	command := newCLI(strings.NewReader("\r"), &stdout, &stderr, DefaultCatalog(), passingInspector("runtime"))
	command.commandSelection = configcmd.New(unavailableCommandSelectionStore{})
	command.terminal = &fakeConfigTerminalOpener{}

	if code := command.RunContext(context.Background(), []string{"config"}); code != ExitUnavailable {
		t.Fatalf("config exit=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stderr.String(), "cwk doctor") {
		t.Fatalf("config unavailable recovery=%q", stderr.String())
	}
	stdout.Reset()
	stderr.Reset()
	if code := command.RunContext(context.Background(), []string{"doctor"}); code != ExitRejected {
		t.Fatalf("doctor exit=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stdout.String(), "state=unavailable") {
		t.Fatalf("doctor lacks unavailable diagnostic:\n%s", stdout.String())
	}
}

type canceledCommandSelectionStore struct{}

func (canceledCommandSelectionStore) Load(context.Context) (commandselection.Profile, bool, error) {
	return commandselection.Profile{}, false, fault.New(fault.KindCanceled, "operation_canceled", "command selection operation was canceled", true)
}

func (canceledCommandSelectionStore) Save(context.Context, commandselection.Profile) error {
	return errors.New("must not save canceled configuration")
}

func TestCanceledProfileLoadRetainsNormalRetryRecovery(t *testing.T) {
	var stdout, stderr bytes.Buffer
	command := newCLI(strings.NewReader(""), &stdout, &stderr, DefaultCatalog(), passingInspector("unused"))
	command.commandSelection = configcmd.New(canceledCommandSelectionStore{})
	if code := command.RunContext(context.Background(), []string{"rooms", "list"}); code != ExitCanceled {
		t.Fatalf("exit=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
	if stdout.Len() != 0 || !strings.Contains(stderr.String(), "code: operation_canceled") || !strings.Contains(stderr.String(), "cwk help") {
		t.Fatalf("canceled load recovery: stdout=%q stderr=%q", stdout.String(), stderr.String())
	}
}

type cancelAfterConfigSaveStore struct {
	cancel        context.CancelFunc
	saved         []string
	saves         int
	sessionClosed func() bool
}

func (s *cancelAfterConfigSaveStore) Load(context.Context) (commandselection.Profile, bool, error) {
	return commandselection.Profile{}, false, nil
}

func (s *cancelAfterConfigSaveStore) Save(_ context.Context, profile commandselection.Profile) error {
	if s.sessionClosed != nil && !s.sessionClosed() {
		return fault.New(fault.KindContract, "save_before_terminal_restore", "terminal must be restored before save", false)
	}
	s.saves++
	s.saved = profile.EnabledCommands()
	s.cancel()
	return nil
}

func TestConfigRestoresBeforeSaveAndDoesNotOverwriteSuccessWithLateCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	var stdout, stderr bytes.Buffer
	terminal := &fakeConfigTerminalOpener{}
	store := &cancelAfterConfigSaveStore{cancel: cancel, sessionClosed: func() bool { return terminal.last != nil && terminal.last.closed }}
	command := newCLI(strings.NewReader("\r"), &stdout, &stderr, DefaultCatalog(), passingInspector("unused"))
	command.commandSelection = configcmd.New(store)
	command.terminal = terminal
	if code := command.RunContext(ctx, []string{"config"}); code != ExitOK {
		t.Fatalf("exit=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
	if ctx.Err() == nil || store.saves != 1 || len(store.saved) != len(DefaultCatalog().ConfigurableCommands()) || !strings.Contains(stdout.String(), "コマンドの実行範囲を保存しました。") || stderr.Len() != 0 {
		t.Fatalf("save result: canceled=%v saves=%d saved=%d stdout=%q stderr=%q", ctx.Err(), store.saves, len(store.saved), stdout.String(), stderr.String())
	}
}

func TestTerminalRestoreFailurePreventsSave(t *testing.T) {
	h := newCommandSelectionHarness(t, strings.NewReader("\r"))
	h.terminal.closeErr = errors.New("restore failed")
	if code := runCLI(h.command, []string{"config"}); code != ExitInternal {
		t.Fatalf("exit=%d stdout=%q stderr=%q", code, h.stdout.String(), h.stderr.String())
	}
	if !strings.Contains(h.stderr.String(), "code: terminal_restore_failed") {
		t.Fatalf("restore fault=%q", h.stderr.String())
	}
	if _, configured, err := h.store.Load(context.Background()); err != nil || configured {
		t.Fatalf("restore failure saved profile: configured=%v err=%v", configured, err)
	}
}

func TestTerminalSetupRollbackFailureUsesNonRetryableRestoreRecovery(t *testing.T) {
	h := newCommandSelectionHarness(t, strings.NewReader(""))
	h.command.terminal = &fakeConfigTerminalOpener{openErr: errors.Join(errors.New("setup failed"), terminalui.ErrRestoreFailed)}
	if code := runCLI(h.command, []string{"config"}); code != ExitInternal {
		t.Fatalf("exit=%d stdout=%q stderr=%q", code, h.stdout.String(), h.stderr.String())
	}
	if !strings.Contains(h.stderr.String(), "code: terminal_restore_failed") || !strings.Contains(h.stderr.String(), "cwk doctor") {
		t.Fatalf("setup rollback fault=%q", h.stderr.String())
	}
	if strings.Contains(h.stderr.String(), "cwk config\n") {
		t.Fatalf("uncertain terminal state was presented as directly retryable: %q", h.stderr.String())
	}
	if _, configured, err := h.store.Load(context.Background()); err != nil || configured {
		t.Fatalf("setup rollback failure saved profile: configured=%v err=%v", configured, err)
	}
}

func TestTerminalSizeAndInputFailuresRestoreAndSaveNothing(t *testing.T) {
	for _, test := range []struct {
		name     string
		prepare  func(*fakeConfigTerminalOpener)
		wantCode string
	}{
		{name: "size", prepare: func(terminal *fakeConfigTerminalOpener) { terminal.sizeErr = errors.New("size failed") }, wantCode: "terminal_setup_failed"},
		{name: "input", prepare: func(terminal *fakeConfigTerminalOpener) { terminal.readErr = errors.New("read failed") }, wantCode: "configuration_input_failed"},
	} {
		t.Run(test.name, func(t *testing.T) {
			h := newCommandSelectionHarness(t, strings.NewReader("\r"))
			test.prepare(h.terminal)
			if code := runCLI(h.command, []string{"config"}); code != ExitInternal {
				t.Fatalf("exit=%d stdout=%q stderr=%q", code, h.stdout.String(), h.stderr.String())
			}
			if !strings.Contains(h.stderr.String(), "code: "+test.wantCode) {
				t.Fatalf("fault lacks %s: %q", test.wantCode, h.stderr.String())
			}
			if h.terminal.last == nil || !h.terminal.last.closed || h.terminal.last.closes != 1 {
				t.Fatalf("terminal was not restored exactly once: %+v", h.terminal.last)
			}
			if _, configured, err := h.store.Load(context.Background()); err != nil || configured {
				t.Fatalf("failure saved profile: configured=%v err=%v", configured, err)
			}
		})
	}
}

func TestHiddenSelectionCannotBeToggledOrSavedInAnUnusableTerminal(t *testing.T) {
	for _, test := range []struct {
		name          string
		width, height int
	}{
		{name: "exact command does not fit", width: 16, height: 12},
		{name: "no item row fits", width: 120, height: 3},
	} {
		t.Run(test.name, func(t *testing.T) {
			h := newCommandSelectionHarness(t, strings.NewReader(" \rq"))
			h.terminal.width = test.width
			h.terminal.height = test.height
			if code := runCLI(h.command, []string{"config"}); code != ExitOK {
				t.Fatalf("exit=%d stdout=%q stderr=%q", code, h.stdout.String(), h.stderr.String())
			}
			if !strings.Contains(h.stdout.String(), "端末を拡大") || !strings.Contains(h.stdout.String(), "config は変更されませんでした") || strings.Contains(h.stdout.String(), "コマンドの実行範囲を保存しました。") {
				t.Fatalf("unusable terminal result:\n%s", h.stdout.String())
			}
			if _, configured, err := h.store.Load(context.Background()); err != nil || configured {
				t.Fatalf("hidden selection was persisted: configured=%v err=%v", configured, err)
			}
		})
	}
}

func TestFirstActionAfterResizeOnlyFrameOnlyRedrawsTheSelection(t *testing.T) {
	catalog := DefaultCatalog()
	all := configurableCommandPaths(catalog)
	withoutFirst := append([]string(nil), all[1:]...)
	tests := []struct {
		name           string
		input          string
		wantConfigured bool
		wantPaths      []string
	}{
		{name: "first Enter only redraws", input: "\rq"},
		{name: "first Space only redraws before Enter saves", input: " \r", wantConfigured: true, wantPaths: all},
		{name: "second Enter may save", input: "\r\r", wantConfigured: true, wantPaths: all},
		{name: "second Space may toggle", input: "  \r", wantConfigured: true, wantPaths: withoutFirst},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			h := newCommandSelectionHarness(t, strings.NewReader(test.input))
			h.terminal.sizes = []fakeConfigTerminalSize{
				{width: 16, height: 12},
				{width: 120, height: 12},
			}
			if code := runCLI(h.command, []string{"config"}); code != ExitOK {
				t.Fatalf("exit=%d stdout=%q stderr=%q", code, h.stdout.String(), h.stderr.String())
			}
			profile, configured, err := h.store.Load(context.Background())
			if err != nil || configured != test.wantConfigured {
				t.Fatalf("configured=%v err=%v, want configured=%v", configured, err, test.wantConfigured)
			}
			if configured && !reflect.DeepEqual(profile.EnabledCommands(), test.wantPaths) {
				t.Fatalf("saved paths=%v want=%v", profile.EnabledCommands(), test.wantPaths)
			}
			if !strings.Contains(h.stdout.String(), "端末を拡大") || !strings.Contains(h.stdout.String(), all[0]) {
				t.Fatalf("resize transition did not repaint the exact current identity:\n%s", h.stdout.String())
			}
		})
	}
}

func TestInvalidViewNoticeMustFitCompletelyBeforeFurtherMutation(t *testing.T) {
	catalog := DefaultCatalog()
	before := configurableCommandPaths(catalog)
	target := []string{"messages mark-read"}
	for _, test := range []struct {
		name          string
		width, height int
	}{
		{name: "notice has no height", width: 120, height: 4},
		{name: "notice does not fit width", width: 48, height: 5},
	} {
		t.Run(test.name, func(t *testing.T) {
			input := configKeysForSelection(catalog, before, target) + "\rq"
			h := newCommandSelectionHarness(t, strings.NewReader(input))
			h.terminal.width = test.width
			h.terminal.height = test.height
			saveCommandSelection(t, h.store, before)
			if code := runCLI(h.command, []string{"config"}); code != ExitOK {
				t.Fatalf("exit=%d stdout=%q stderr=%q", code, h.stdout.String(), h.stderr.String())
			}
			if got := loadCommandSelection(t, h.store); !reflect.DeepEqual(got, before) {
				t.Fatalf("incomplete notice permitted a save: got=%v want=%v", got, before)
			}
			output := h.stdout.String()
			if !strings.Contains(output, "端末を拡大") || strings.Contains(output, "コマンドの実行範囲を保存しました。") {
				t.Fatalf("incomplete notice did not fail closed:\n%s", output)
			}
		})
	}
}

func TestLegacyDoctorAndVersionSelectionsLoadAndNormalizeOnEnter(t *testing.T) {
	h := newCommandSelectionHarness(t, strings.NewReader("\r"))
	saveCommandSelection(t, h.store, []string{"doctor", "rooms list", "version"})
	if code := runCLI(h.command, []string{"config"}); code != ExitOK {
		t.Fatalf("exit=%d stdout=%q stderr=%q", code, h.stdout.String(), h.stderr.String())
	}
	if got, want := loadCommandSelection(t, h.store), []string{"rooms list"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("normalized paths=%v want=%v", got, want)
	}
	if !strings.Contains(h.stdout.String(), "古い設定を2件整理しました。") {
		t.Fatalf("save lacks migration evidence:\n%s", h.stdout.String())
	}
}

func TestStaleAndLegacySelectionsAreCombinedAndCleanedOnEnter(t *testing.T) {
	h := newCommandSelectionHarness(t, strings.NewReader("\r"))
	saveCommandSelection(t, h.store, []string{"doctor", "rooms list", "retired command", "version"})
	if code := runCLI(h.command, []string{"config"}); code != ExitOK {
		t.Fatalf("exit=%d stdout=%q stderr=%q", code, h.stdout.String(), h.stderr.String())
	}
	if got, want := loadCommandSelection(t, h.store), []string{"rooms list"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("cleaned paths=%v want=%v", got, want)
	}
	if !strings.HasSuffix(h.stdout.String(), string(configSaveSuccessOutput(1, len(DefaultCatalog().ConfigurableCommands())-1, 0, 3))) {
		t.Fatalf("save lacks combined cleanup evidence:\n%s", h.stdout.String())
	}
}

func TestActiveCommandViewListsOnlyDisabledNamesAndRejectsDisabledExactHelp(t *testing.T) {
	h := newCommandSelectionHarness(t, strings.NewReader(""))
	enabled := withoutPrefix(configurableCommandPaths(DefaultCatalog()), "contact-requests ")
	saveCommandSelection(t, h.store, enabled)
	factoryCalls := 0
	h.command.chatworkFactory = func(context.Context) (*chatworkcmd.Service, *appauthn.Gate, error) {
		factoryCalls++
		return nil, nil, errors.New("namespace help must not initialize Chatwork")
	}

	for _, args := range [][]string{
		{"contact-requests", "list"},
		{"contact-requests", "list", "--help"},
		{"help", "contact-requests", "list"},
	} {
		h.reset(strings.NewReader(""))
		if code := runCLI(h.command, args); code != ExitRejected {
			t.Fatalf("disabled invocation %v exit=%d stderr=%q", args, code, h.stderr.String())
		}
		if h.stdout.Len() != 0 || !strings.Contains(h.stderr.String(), "code: command_disabled") || !strings.Contains(h.stderr.String(), "contact-requests list") {
			t.Fatalf("disabled invocation %v stdout=%q stderr=%q", args, h.stdout.String(), h.stderr.String())
		}
	}

	h.reset(strings.NewReader(""))
	if code := runCLI(h.command, []string{"help"}); code != ExitOK {
		t.Fatalf("root help exit=%d stderr=%q", code, h.stderr.String())
	}
	if !strings.Contains(h.stdout.String(), "contact-requests  無効なコマンドのみ") || strings.Contains(h.stdout.String(), "contact-requests list") {
		t.Fatalf("root help did not expose the disabled-only namespace safely: %s", h.stdout.String())
	}

	namespaces := make(map[string]struct{})
	for _, command := range h.command.catalog.Commands() {
		namespaces[commandNamespace(command.Path)] = struct{}{}
	}
	ordered := make([]string, 0, len(namespaces))
	for namespace := range namespaces {
		ordered = append(ordered, namespace)
	}
	sort.Strings(ordered)
	for _, namespace := range ordered {
		h.reset(strings.NewReader(""))
		args := []string{"help", namespace}
		if code := runCLI(h.command, args); code != ExitOK {
			t.Fatalf("scoped help %v exit=%d stderr=%q", args, code, h.stderr.String())
		}
		if namespace == "contact-requests" {
			if !strings.Contains(h.stdout.String(), "無効なコマンド:\n  contact-requests list（無効）") || strings.Contains(h.stdout.String(), "cwk contact-requests list") {
				t.Fatalf("disabled-only namespace did not expose names without usage:\n%s", h.stdout.String())
			}
		} else if strings.Contains(h.stdout.String(), "contact-requests") {
			t.Fatalf("scoped help %q leaked another disabled namespace:\n%s", namespace, h.stdout.String())
		}
	}

	for _, args := range [][]string{{"contact-requests", "--help"}, {"help", "contact-requests"}, {"contact-requests"}} {
		h.reset(strings.NewReader(""))
		if code := runCLI(h.command, args); code != ExitOK || !strings.Contains(h.stdout.String(), "contact-requests list（無効）") {
			t.Fatalf("namespace help %v exit=%d stdout=%q stderr=%q", args, code, h.stdout.String(), h.stderr.String())
		}
	}
	if factoryCalls != 0 {
		t.Fatalf("namespace help initialized Chatwork %d times", factoryCalls)
	}
}

func TestDisabledRouteIsRejectedBeforePATAndSameCLICanReenableIt(t *testing.T) {
	h := newCommandSelectionHarness(t, strings.NewReader(""))
	saveCommandSelection(t, h.store, []string{})
	factoryCalls := 0
	h.command.chatworkFactory = func(context.Context) (*chatworkcmd.Service, *appauthn.Gate, error) {
		factoryCalls++
		return nil, nil, fault.New(fault.KindAuthentication, "chatwork_token_missing", "A Chatwork API token is required.", false)
	}
	if code := runCLI(h.command, []string{"rooms", "list"}); code != ExitRejected {
		t.Fatalf("disabled route exit=%d stderr=%q", code, h.stderr.String())
	}
	if factoryCalls != 0 || !strings.Contains(h.stderr.String(), "code: command_disabled") || !strings.Contains(h.stderr.String(), "cwk config") || !strings.Contains(h.stderr.String(), "ユーザーに") {
		t.Fatalf("disabled route reached PAT: calls=%d stderr=%q", factoryCalls, h.stderr.String())
	}

	all := configurableCommandPaths(DefaultCatalog())
	h.reset(strings.NewReader(configKeysForSelection(DefaultCatalog(), []string{}, all)))
	if code := runCLI(h.command, []string{"config"}); code != ExitOK {
		t.Fatalf("reenable config exit=%d stdout=%q stderr=%q", code, h.stdout.String(), h.stderr.String())
	}
	h.reset(strings.NewReader(""))
	if code := runCLI(h.command, []string{"rooms", "list"}); code != ExitAuthentication {
		t.Fatalf("reenabled route exit=%d stderr=%q", code, h.stderr.String())
	}
	if factoryCalls != 1 {
		t.Fatalf("PAT calls=%d want=1", factoryCalls)
	}

	h.reset(strings.NewReader(""))
	if code := runCLI(h.command, []string{"contact-requests", "accept", "--request", "123"}); code != ExitRejected {
		t.Fatalf("unconfirmed mutation exit=%d stderr=%q", code, h.stderr.String())
	}
	if factoryCalls != 1 || !strings.Contains(h.stderr.String(), "code: mutation_rejected") {
		t.Fatalf("reenable bypassed confirmation: calls=%d stderr=%q", factoryCalls, h.stderr.String())
	}
}

func TestDisabledCommandsRejectReadCreateWriteAliasesAndExactHelpBeforeDispatch(t *testing.T) {
	commands := DefaultCatalog().Commands()
	handlerCalls := make(map[string]int)
	for index := range commands {
		path := commands[index].Path
		switch path {
		case "rooms list", "messages send", "messages mark-read", "messages show":
			commands[index].handler = func(context.Context, *CLI, CommandSpec, operation.Intent, []string) int {
				handlerCalls[path]++
				return ExitOK
			}
		}
	}
	catalog := NewCatalog(commands...)
	if err := catalog.Validate(); err != nil {
		t.Fatalf("wrapped catalog is invalid: %v", err)
	}
	base := t.TempDir()
	store := commandconfig.NewFileStoreAt(base)
	saveCommandSelection(t, store, []string{})
	var stdout, stderr bytes.Buffer
	command := newCLI(strings.NewReader(""), &stdout, &stderr, catalog, passingInspector("unused"))
	command.commandSelection = configcmd.New(store)
	factoryCalls := 0
	command.chatworkFactory = func(context.Context) (*chatworkcmd.Service, *appauthn.Gate, error) {
		factoryCalls++
		return nil, nil, fault.New(fault.KindAuthentication, "chatwork_token_missing", "token missing", false)
	}

	cases := []struct {
		name string
		args []string
		path string
	}{
		{name: "read", args: []string{"rooms", "list"}, path: "rooms list"},
		{name: "create", args: []string{"messages", "send"}, path: "messages send"},
		{name: "write", args: []string{"messages", "mark-read"}, path: "messages mark-read"},
		{name: "canonical alias", args: []string{"messages", "get"}, path: "messages show"},
		{name: "exact scoped help", args: []string{"help", "messages", "show"}, path: "messages show"},
		{name: "dotted scoped help", args: []string{"help", "messages.show"}, path: "messages show"},
		{name: "trailing help", args: []string{"messages", "show", "--help"}, path: "messages show"},
		{name: "alias scoped help", args: []string{"help", "messages", "get"}, path: "messages show"},
		{name: "alias trailing help", args: []string{"messages", "get", "--help"}, path: "messages show"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			stdout.Reset()
			stderr.Reset()
			if code := runCLI(command, test.args); code != ExitRejected {
				t.Fatalf("exit=%d stderr=%q", code, stderr.String())
			}
			for _, want := range []string{"code: command_disabled", test.path, "next_action: cwk config", "ユーザーに"} {
				if !strings.Contains(stderr.String(), want) {
					t.Errorf("stderr lacks %q: %s", want, stderr.String())
				}
			}
			if stdout.Len() != 0 {
				t.Errorf("stdout=%q", stdout.String())
			}
		})
	}
	if factoryCalls != 0 {
		t.Fatalf("disabled calls resolved PAT %d times", factoryCalls)
	}
	for path, calls := range handlerCalls {
		if calls != 0 {
			t.Errorf("disabled calls invoked %q handler %d times", path, calls)
		}
	}
}

func TestDisabledPathsDoNotMisclassifyUnknownOrIncompleteCommands(t *testing.T) {
	h := newCommandSelectionHarness(t, strings.NewReader(""))
	saveCommandSelection(t, h.store, []string{})
	for _, args := range [][]string{{"unknown"}, {"messages", "search"}, {"rooms", "members"}, {"rooms", "nonsense"}} {
		h.reset(strings.NewReader(""))
		if code := runCLI(h.command, args); code != ExitUsage || !strings.Contains(h.stderr.String(), "code: unknown_command") {
			t.Errorf("invocation %v exit=%d stderr=%q", args, code, h.stderr.String())
		}
	}
}

func TestDisabledCommandJSONFaultIsNonRetryableAndNamesConfigRecovery(t *testing.T) {
	h := newCommandSelectionHarness(t, strings.NewReader(""))
	saveCommandSelection(t, h.store, []string{})
	if code := runCLI(h.command, []string{"--error-format=json", "files", "upload"}); code != ExitRejected {
		t.Fatalf("exit=%d stderr=%q", code, h.stderr.String())
	}
	var document errorDocument
	if err := json.Unmarshal(h.stderr.Bytes(), &document); err != nil {
		t.Fatalf("disabled-command error JSON: %v\n%s", err, h.stderr.String())
	}
	if document.Error.Kind != fault.KindRejected || document.Error.Code != "command_disabled" || document.Error.Retryable ||
		!strings.Contains(document.Error.Message, "files upload") || len(document.Error.NextActions) != 1 ||
		document.Error.NextActions[0].Command != "config" || !strings.Contains(document.Error.NextActions[0].Reason, "ユーザーに") ||
		!strings.Contains(document.Error.NextActions[0].Reason, "files upload") {
		t.Fatalf("disabled-command error JSON=%+v", document.Error)
	}
}

func TestMixedNamespaceHelpKeepsDisabledTaskNameSeparateFromActiveDetails(t *testing.T) {
	h := newCommandSelectionHarness(t, strings.NewReader(""))
	enabled := withoutPrefix(configurableCommandPaths(DefaultCatalog()), "files upload")
	saveCommandSelection(t, h.store, enabled)
	factoryCalls := 0
	h.command.chatworkFactory = func(context.Context) (*chatworkcmd.Service, *appauthn.Gate, error) {
		factoryCalls++
		return nil, nil, errors.New("namespace help must not initialize Chatwork")
	}
	if code := runCLI(h.command, []string{"help", "files"}); code != ExitOK {
		t.Fatalf("namespace help exit=%d stderr=%q", code, h.stderr.String())
	}
	output := h.stdout.String()
	if !strings.Contains(output, "cwk files list") || !strings.Contains(output, "無効なコマンド:\n  files upload（無効）") {
		t.Fatalf("namespace help lacks active usage or disabled name:\n%s", output)
	}
	if strings.Contains(output, "cwk files upload") || strings.Contains(output, "ファイルをアップロード") {
		t.Fatalf("namespace help exposed disabled invocation details:\n%s", output)
	}
	h.reset(strings.NewReader(""))
	if code := runCLI(h.command, []string{"files"}); code != ExitOK || h.stdout.String() != output {
		t.Fatalf("bare namespace help exit=%d stdout=%q want=%q stderr=%q", code, h.stdout.String(), output, h.stderr.String())
	}
	if factoryCalls != 0 {
		t.Fatalf("namespace help initialized Chatwork %d times", factoryCalls)
	}
}

func TestDisabledCommandRecoveryToNonTTYConfigReportsTerminalRequirement(t *testing.T) {
	h := newCommandSelectionHarness(t, strings.NewReader(""))
	saveCommandSelection(t, h.store, []string{})
	if code := runCLI(h.command, []string{"files", "upload"}); code != ExitRejected {
		t.Fatalf("disabled call exit=%d stderr=%q", code, h.stderr.String())
	}
	if !strings.Contains(h.stderr.String(), "next_action: cwk config") || !strings.Contains(h.stderr.String(), "ユーザーに") {
		t.Fatalf("disabled recovery does not ask the user to enable the task: %q", h.stderr.String())
	}
	h.reset(strings.NewReader(""))
	h.command.terminal = &fakeConfigTerminalOpener{openErr: terminalui.ErrNotTerminal}
	if code := runCLI(h.command, []string{"config"}); code != ExitUnavailable {
		t.Fatalf("non-TTY recovery exit=%d stderr=%q", code, h.stderr.String())
	}
	if !strings.Contains(h.stderr.String(), "code: interactive_terminal_required") || !strings.Contains(h.stderr.String(), "cwk help config") {
		t.Fatalf("non-TTY config recovery=%q", h.stderr.String())
	}
}

func TestInvalidDependencyOrRecoverySelectionStaysInTUIAndDoesNotOverwrite(t *testing.T) {
	for _, test := range []struct {
		name   string
		target []string
		want   string
	}{
		{name: "missing producer", target: []string{"messages mark-read"}, want: "必要なコマンド間の依存関係を有効にしてください"},
		{name: "hidden recovery", target: []string{"rooms list", "messages send"}, want: "必要なコマンド間の依存関係を有効にしてください"},
	} {
		t.Run(test.name, func(t *testing.T) {
			catalog := DefaultCatalog()
			before := configurableCommandPaths(catalog)
			keys := configKeysForSelection(catalog, before, test.target)
			h := newCommandSelectionHarness(t, strings.NewReader(keys))
			saveCommandSelection(t, h.store, before)
			if code := runCLI(h.command, []string{"config"}); code != ExitOK {
				t.Fatalf("exit=%d stdout=%q stderr=%q", code, h.stdout.String(), h.stderr.String())
			}
			if !strings.Contains(h.stdout.String(), test.want) {
				t.Errorf("diagnostic lacks %q:\n%s", test.want, h.stdout.String())
			}
			if got := loadCommandSelection(t, h.store); !reflect.DeepEqual(got, before) {
				t.Fatalf("invalid view overwrote profile: got=%v want=%v", got, before)
			}
		})
	}
}

type uncertainCommandSelectionStore struct {
	profile commandselection.Profile
	saved   bool
	persist bool
}

func (s *uncertainCommandSelectionStore) Load(context.Context) (commandselection.Profile, bool, error) {
	return s.profile, s.saved, nil
}

func (s *uncertainCommandSelectionStore) Save(_ context.Context, profile commandselection.Profile) error {
	if s.persist {
		s.profile = profile
		s.saved = true
	}
	return errors.New("durability result unavailable")
}

func TestUnclassifiedSaveOutcomePointsToDoctorFingerprintReconciliation(t *testing.T) {
	store := &uncertainCommandSelectionStore{persist: true}
	var stdout, stderr bytes.Buffer
	command := newCLI(strings.NewReader("\r"), &stdout, &stderr, DefaultCatalog(), passingInspector("runtime"))
	command.commandSelection = configcmd.New(store)
	command.terminal = &fakeConfigTerminalOpener{}
	if code := command.RunContext(context.Background(), []string{"config"}); code != ExitContract {
		t.Fatalf("config exit=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stderr.String(), "code: unclassified_mutation_outcome") || !strings.Contains(stderr.String(), "cwk doctor") || !strings.Contains(stderr.String(), "expected-source=saved") {
		t.Fatalf("uncertain recovery=%q", stderr.String())
	}
	wantFingerprint := commandSelectionFingerprint(configurableCommandPaths(DefaultCatalog()))
	if !strings.Contains(stderr.String(), wantFingerprint) {
		t.Fatalf("uncertain fault lacks candidate fingerprint %s: %q", wantFingerprint, stderr.String())
	}
	stdout.Reset()
	stderr.Reset()
	if code := command.RunContext(context.Background(), []string{"doctor"}); code != ExitOK {
		t.Fatalf("doctor exit=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stdout.String(), wantFingerprint) || !strings.Contains(stdout.String(), "state=valid source=saved") {
		t.Fatalf("doctor lacks reconciled fingerprint %s:\n%s", wantFingerprint, stdout.String())
	}
}

func TestUnclassifiedSaveOutcomeDoesNotMistakeMissingProfileForPersistedCandidate(t *testing.T) {
	store := &uncertainCommandSelectionStore{persist: false}
	var stdout, stderr bytes.Buffer
	command := newCLI(strings.NewReader("\r"), &stdout, &stderr, DefaultCatalog(), passingInspector("runtime"))
	command.commandSelection = configcmd.New(store)
	command.terminal = &fakeConfigTerminalOpener{}
	if code := command.RunContext(context.Background(), []string{"config"}); code != ExitContract {
		t.Fatalf("config exit=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
	wantFingerprint := commandSelectionFingerprint(configurableCommandPaths(DefaultCatalog()))
	for _, want := range []string{"expected-source=saved", "candidate-fingerprint=" + wantFingerprint} {
		if !strings.Contains(stderr.String(), want) {
			t.Fatalf("uncertain fault lacks %q: %q", want, stderr.String())
		}
	}

	stdout.Reset()
	stderr.Reset()
	if code := command.RunContext(context.Background(), []string{"doctor"}); code != ExitOK {
		t.Fatalf("doctor exit=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stdout.String(), "state=unconfigured source=missing") || !strings.Contains(stdout.String(), commandSelectionFingerprint(nil)) {
		t.Fatalf("doctor did not expose the unconfigured non-persisted state:\n%s", stdout.String())
	}
	if strings.Contains(stdout.String(), "source=saved") {
		t.Fatalf("missing selection falsely reconciled as the saved candidate:\n%s", stdout.String())
	}
}

func TestUnclassifiedSaveOutcomePublishesAndFollowsItsMessageGrammar(t *testing.T) {
	config, found := DefaultCatalog().Lookup("config")
	if !found {
		t.Fatal("default catalog lacks config")
	}
	var declared *CommandError
	for index := range config.Agent.Errors {
		candidate := &config.Agent.Errors[index]
		if candidate.Code == "unclassified_mutation_outcome" {
			declared = candidate
			break
		}
	}
	if declared == nil || declared.MessageGrammar != commandSelectionUncertainMessageGrammar {
		t.Fatalf("uncertain message grammar = %+v", declared)
	}

	store := &uncertainCommandSelectionStore{persist: true}
	var stdout, stderr bytes.Buffer
	command := newCLI(strings.NewReader("\r"), &stdout, &stderr, DefaultCatalog(), passingInspector("runtime"))
	command.commandSelection = configcmd.New(store)
	command.terminal = &fakeConfigTerminalOpener{}
	if code := command.RunContext(context.Background(), []string{"--error-format=json", "config"}); code != ExitContract {
		t.Fatalf("config exit=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
	}
	var runtimeDocument errorDocument
	if err := json.Unmarshal(stderr.Bytes(), &runtimeDocument); err != nil {
		t.Fatalf("config JSON error: %v\n%s", err, stderr.String())
	}
	wantFingerprint := commandSelectionFingerprint(configurableCommandPaths(DefaultCatalog()))
	if got, want := runtimeDocument.Error.Message, commandSelectionUncertainMessage(wantFingerprint); got != want {
		t.Fatalf("uncertain message=%q want=%q", got, want)
	}
	if len(runtimeDocument.Error.NextActions) != 1 || runtimeDocument.Error.NextActions[0].Command != "doctor" {
		t.Fatalf("uncertain next actions=%+v", runtimeDocument.Error.NextActions)
	}
}

func TestCatalogRejectsUnsafeErrorMessageGrammar(t *testing.T) {
	commands := DefaultCatalog().Commands()
	for commandIndex := range commands {
		if commands[commandIndex].Path != "config" {
			continue
		}
		for errorIndex := range commands[commandIndex].Agent.Errors {
			if commands[commandIndex].Agent.Errors[errorIndex].Code == "unclassified_mutation_outcome" {
				commands[commandIndex].Agent.Errors[errorIndex].MessageGrammar = "unsafe\ngrammar"
			}
		}
	}
	if err := NewCatalog(commands...).Validate(); err == nil || !strings.Contains(err.Error(), "error message grammar") {
		t.Fatalf("unsafe message grammar validation error=%v", err)
	}
}

func writeMalformedCommandSelection(t *testing.T, base string, contents []byte) {
	t.Helper()
	app := filepath.Join(base, "cwk")
	if err := os.Mkdir(app, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(app, "command-selection.json"), contents, 0o600); err != nil {
		t.Fatal(err)
	}
}
