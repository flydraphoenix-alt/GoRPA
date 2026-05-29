package main

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"sync"

	"gorpa/internal/engine"
	"gorpa/internal/locator"
	"gorpa/internal/models"
	"gorpa/internal/parser"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

const (
	EventStepLogged   = "rpa:step_logged"
	EventFlowFinished = "rpa:flow_finished"
	EventFlowStopped  = "rpa:flow_stopped"
)

type App struct {
	ctx          context.Context
	engine       *engine.FlowEngine
	parser      *parser.FlowParser
	elementStore *locator.ElementStore
	mu           sync.Mutex
	logs         []models.LogEntry
}

func NewApp() *App {
	return &App{
		parser:        parser.NewFlowParser(),
		elementStore:  locator.NewElementStore("elements"),
		logs:           []models.LogEntry{},
	}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.engine = engine.NewFlowEngine()
	a.engine.SetLogHook(func(entry models.LogEntry) {
		a.mu.Lock()
		a.logs = append(a.logs, entry)
		a.mu.Unlock()
		runtime.EventsEmit(ctx, EventStepLogged, entry)
	})
	a.initHandlers()
}

func (a *App) initHandlers() {
	ba := &browserHandler{}
	sa := &systemHandler{}
	ea := &excelHandler{}

	for action, fn := range map[string]engine.ActionHandler{
		"browser.navigate":       ba.Navigate,
		"browser.click":         ba.Click,
		"browser.dblclick":      ba.DblClick,
		"browser.right_click":   ba.RightClick,
		"browser.hover":         ba.Hover,
		"browser.fill":          ba.Fill,
		"browser.clear":          ba.Clear,
		"browser.select":         ba.Select,
		"browser.extract":        ba.Extract,
		"browser.extract_text":  ba.ExtractText,
		"browser.extract_attr":  ba.ExtractAttr,
		"browser.check_exists":  ba.CheckExists,
		"browser.check_visible": ba.CheckVisible,
		"browser.check_enabled": ba.CheckEnabled,
		"browser.check_disabled":ba.CheckDisabled,
		"browser.check_state":   ba.CheckState,
		"browser.wait":          ba.Wait,
		"browser.wait_visible":   ba.WaitVisible,
		"browser.wait_disappear":ba.WaitDisappear,
		"browser.press_key":     ba.PressKey,
		"browser.take_screenshot":ba.TakeScreenshot,
		"browser.switch_frame":  ba.SwitchFrame,
		"browser.scroll_to":     ba.ScrollTo,
		"browser.upload":        ba.Upload,
		"browser.drag_to":       ba.DragTo,
		"browser.copy":          ba.Copy,
		"browser.paste":         ba.Paste,
		"excel.open":            ea.Open,
		"excel.activate_sheet":  ea.ActivateSheet,
		"excel.cell_read":       ea.CellRead,
		"excel.write_cell":      ea.WriteCell,
		"excel.read_row":        ea.ReadRow,
		"excel.write_row":       ea.WriteRow,
		"excel.read_range":      ea.ReadRange,
		"excel.write_range":     ea.WriteRange,
		"excel.get_row_count":   ea.GetRowCount,
		"excel.save":            ea.Save,
		"excel.close":           ea.Close,
		"system.wait":           sa.Wait,
		"system.log":            sa.Log,
		"system.set_variable":   sa.SetVariable,
	} {
		a.engine.RegisterHandler(action, fn)
	}
}

// --- Wails bindings (exported to JS) ---

func (a *App) RunFlow(path string) {
	go func() {
		result, err := a.engine.RunFlow(path)
		if err != nil {
			result = &models.FlowResult{Success: false, Error: err.Error()}
		}
		runtime.EventsEmit(a.ctx, EventFlowFinished, result)
	}()
}

func (a *App) RunFlowDef(flow *models.FlowDefinition) {
	go func() {
		result, err := a.engine.RunFlowDef(flow)
		if err != nil {
			result = &models.FlowResult{Success: false, Error: err.Error()}
		}
		runtime.EventsEmit(a.ctx, EventFlowFinished, result)
	}()
}

func (a *App) ParseFlow(path string) (*models.FlowDefinition, error) {
	return a.parser.ParseFile(path)
}

func (a *App) ParseFlowString(content string) (*models.FlowDefinition, error) {
	return a.parser.ParseString(content)
}

func (a *App) SaveFlow(path string, flow *models.FlowDefinition) error {
	yamlContent, err := a.parser.ToYAML(flow)
	if err != nil {
		return err
	}
	return os.WriteFile(path, []byte(yamlContent), 0644)
}

func (a *App) ValidateFlow(flow *models.FlowDefinition) []string {
	return a.parser.Validate(flow)
}

func (a *App) ToYAML(flow *models.FlowDefinition) (string, error) {
	return a.parser.ToYAML(flow)
}

func (a *App) PauseFlow()   { a.engine.Pause() }
func (a *App) ResumeFlow()  { a.engine.Resume() }
func (a *App) StopFlow()    { a.engine.Stop() }
func (a *App) GetFlowStatus() *models.FlowStatus { return a.engine.GetStatus() }
func (a *App) GetLogs() []models.LogEntry {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.logs
}
func (a *App) ClearLogs() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.logs = nil
}
func (a *App) GetFlowsDir() string {
	wd, _ := os.Getwd()
	return filepath.Join(wd, "flows")
}
func (a *App) GetElementsDir() string {
	wd, _ := os.Getwd()
	return filepath.Join(wd, "elements")
}

// Element store
func (a *App) SaveElement(site, name string, loc *models.Locator) error {
	return a.elementStore.Save(site, name, loc)
}
func (a *App) LoadElement(site, name string) (*models.Locator, error) {
	return a.elementStore.Load(site, name)
}
func (a *App) ListElements(site string) map[string]*models.Locator { return a.elementStore.List(site) }
func (a *App) DeleteElement(site, name string) error               { a.elementStore.Delete(site, name); return nil }

func main() {
	app := NewApp()

	// Serve frontend from local files
	err := wails.Run(&options.App{
		Title:  "gorpa — RPA 自动化",
		Width:  1200,
		Height: 800,
		AssetServer: &assetserver.Options{
			Assets: os.DirFS("frontend"),
		},
		BackgroundColour: &options.RGBA{R: 30, G: 30, B: 40, A: 255},
		OnStartup:        app.startup,
		Bind: []interface{}{
			app,
		},
		WindowStartState: options.Normal,
		Windows: &windows.Options{
			WebviewIsTransparent: false,
		},
	})
	if err != nil {
		log.Fatal("Wails startup error:", err)
	}
}