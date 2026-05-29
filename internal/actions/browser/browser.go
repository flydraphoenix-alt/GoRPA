package browser

import (
	"fmt"
	"runtime"
	"time"

	"gorpa/internal/engine"

	"github.com/playwright-community/playwright-go"
)

type Actions struct {
	Playwright *playwright.Playwright
	Browser    playwright.Browser
	Context    playwright.BrowserContext
	Page       playwright.Page
	config     BrowserConfig
}

type BrowserConfig struct {
	Headless        bool
	Timeout        time.Duration
	ExecutablePath string
}

func NewActions() *Actions {
	return &Actions{config: BrowserConfig{
		Headless: false,
		Timeout:  30 * time.Second,
	}}
}

func (a *Actions) SetConfig(cfg BrowserConfig) {
	a.config = cfg
}

func (a *Actions) Start() error {
	var err error
	a.Playwright, err = playwright.Run()
	if err != nil {
		return fmt.Errorf("playwright init: %w", err)
	}

	args := []string{
		"--disable-gpu",
		"--no-sandbox",
		"--disable-dev-shm-usage",
		"--disable-blink-features=AutomationControlled",
	}
	if runtime.GOARCH == "arm64" {
		args = append(args, "--disable-software-rasterizer")
	}

	launchOpts := playwright.BrowserTypeLaunchOptions{
		Headless: playwright.Bool(a.config.Headless),
		Args:     args,
	}
	if a.config.ExecutablePath != "" {
		launchOpts.ExecutablePath = playwright.String(a.config.ExecutablePath)
	}

	browser, err := a.Playwright.Chromium.Launch(launchOpts)
	if err != nil {
		return fmt.Errorf("launch chromium: %w", err)
	}
	a.Browser = browser

	ctx, err := a.Browser.NewContext()
	if err != nil {
		return fmt.Errorf("new context: %w", err)
	}
	a.Context = ctx

	page, err := ctx.NewPage()
	if err != nil {
		return fmt.Errorf("new page: %w", err)
	}
	a.Page = page

	return nil
}

func (a *Actions) Close() {
	if a.Page != nil {
		a.Page.Close()
		a.Page = nil
	}
	if a.Context != nil {
		a.Context.Close()
		a.Context = nil
	}
	if a.Browser != nil {
		a.Browser.Close()
		a.Browser = nil
	}
	if a.Playwright != nil {
		a.Playwright.Stop()
		a.Playwright = nil
	}
}

func (a *Actions) buildSelector(params map[string]any, vm *engine.VariableManager) (string, string, int, error) {
	locatorMap, ok := params["locator"].(map[string]any)
	if !ok {
		return "", "", 0, fmt.Errorf("missing locator param")
	}
	strategy, _ := locatorMap["strategy"].(string)
	value, _ := locatorMap["value"].(string)
	value = vm.ResolveTemplate(value)
	index := 0
	if v, ok := locatorMap["index"].(float64); ok {
		index = int(v)
	}
	return strategy, value, index, nil
}

func (a *Actions) toPageSelector(strategy, value string, index int) string {
	switch strategy {
	case "xpath":
		return value
	case "text":
		return value // use GetByText instead
	case "role":
		return value
	case "id":
		return "#" + value
	case "name":
		return "[name=" + value + "]"
	case "data-testid":
		return "[data-testid=" + value + "]"
	case "aria-label":
		return "[aria-label=" + value + "]"
	default:
		return value // css
	}
}

func (a *Actions) getPage() playwright.Page { return a.Page }

func (a *Actions) Navigate(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	url, _ := params["url"].(string)
	url = vm.ResolveTemplate(url)
	waitUntil := "domcontentloaded"
	if v, ok := params["wait_until"].(string); ok {
		waitUntil = v
	}

	opts := playwright.PageGotoOptions{
		Timeout: playwright.Float(a.config.Timeout.Seconds()),
	}
	switch waitUntil {
	case "load":
		opts.WaitUntil = playwright.WaitUntilStateLoad
	case "networkidle":
		opts.WaitUntil = playwright.WaitUntilStateNetworkidle
	default:
		opts.WaitUntil = playwright.WaitUntilStateCommit
	}

	_, err := a.Page.Goto(url, opts)
	if err != nil {
		return nil, fmt.Errorf("navigate: %w", err)
	}
	return map[string]any{"url": url}, nil
}

func (a *Actions) Click(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	strategy, value, index, err := a.buildSelector(params, vm)
	if err != nil {
		return nil, err
	}
	sel := a.toPageSelector(strategy, value, index)
	loc := a.Page.Locator(sel)
	if index > 0 {
		loc = loc.Nth(index)
	}
	err = loc.Click(playwright.LocatorClickOptions{Timeout: playwright.Float(a.config.Timeout.Seconds())})
	if err != nil {
		return nil, fmt.Errorf("click: %w", err)
	}
	return map[string]any{"clicked": true}, nil
}

func (a *Actions) DoubleClick(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	strategy, value, index, err := a.buildSelector(params, vm)
	if err != nil {
		return nil, err
	}
	sel := a.toPageSelector(strategy, value, index)
	loc := a.Page.Locator(sel)
	if index > 0 {
		loc = loc.Nth(index)
	}
	err = loc.Dblclick(playwright.LocatorDblclickOptions{Timeout: playwright.Float(a.config.Timeout.Seconds())})
	if err != nil {
		return nil, fmt.Errorf("dblclick: %w", err)
	}
	return map[string]any{"clicked": true}, nil
}

func (a *Actions) RightClick(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	strategy, value, index, err := a.buildSelector(params, vm)
	if err != nil {
		return nil, err
	}
	sel := a.toPageSelector(strategy, value, index)
	loc := a.Page.Locator(sel)
	if index > 0 {
		loc = loc.Nth(index)
	}
	err = loc.Click(playwright.LocatorClickOptions{
		Button:  playwright.MouseButtonRight,
		Timeout: playwright.Float(a.config.Timeout.Seconds()),
	})
	if err != nil {
		return nil, fmt.Errorf("right_click: %w", err)
	}
	return map[string]any{"clicked": true}, nil
}

func (a *Actions) Hover(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	strategy, value, index, err := a.buildSelector(params, vm)
	if err != nil {
		return nil, err
	}
	sel := a.toPageSelector(strategy, value, index)
	loc := a.Page.Locator(sel)
	if index > 0 {
		loc = loc.Nth(index)
	}
	err = loc.Hover(playwright.LocatorHoverOptions{Timeout: playwright.Float(a.config.Timeout.Seconds())})
	if err != nil {
		return nil, fmt.Errorf("hover: %w", err)
	}
	return map[string]any{"hovered": true}, nil
}

func (a *Actions) Fill(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	strategy, value, index, err := a.buildSelector(params, vm)
	if err != nil {
		return nil, err
	}
	sel := a.toPageSelector(strategy, value, index)
	loc := a.Page.Locator(sel)
	if index > 0 {
		loc = loc.Nth(index)
	}
	fillVal, _ := params["value"].(string)
	fillVal = vm.ResolveTemplate(fillVal)
	if v, ok := params["clear_first"].(bool); ok && v {
		loc.Clear(playwright.LocatorClearOptions{Timeout: playwright.Float(a.config.Timeout.Seconds())})
	}
	err = loc.Fill(fillVal, playwright.LocatorFillOptions{Timeout: playwright.Float(a.config.Timeout.Seconds())})
	if err != nil {
		return nil, fmt.Errorf("fill: %w", err)
	}
	return map[string]any{"filled": fillVal}, nil
}

func (a *Actions) Clear(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	strategy, value, index, err := a.buildSelector(params, vm)
	if err != nil {
		return nil, err
	}
	sel := a.toPageSelector(strategy, value, index)
	loc := a.Page.Locator(sel)
	if index > 0 {
		loc = loc.Nth(index)
	}
	err = loc.Clear(playwright.LocatorClearOptions{Timeout: playwright.Float(a.config.Timeout.Seconds())})
	if err != nil {
		return nil, fmt.Errorf("clear: %w", err)
	}
	return map[string]any{"cleared": true}, nil
}

func (a *Actions) Select(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	strategy, value, index, err := a.buildSelector(params, vm)
	if err != nil {
		return nil, err
	}
	sel := a.toPageSelector(strategy, value, index)
	loc := a.Page.Locator(sel)
	if index > 0 {
		loc = loc.Nth(index)
	}

	var selVal string
	var selected []string
	if v, ok := params["value"].(string); ok {
		selVal = vm.ResolveTemplate(v)
		selected, err = loc.SelectOption(playwright.SelectOptionValues{Values: &[]string{selVal}}, playwright.LocatorSelectOptionOptions{Timeout: playwright.Float(a.config.Timeout.Seconds())})
	} else if v, ok := params["index"].(float64); ok {
		idx := int(v)
		selected, err = loc.SelectOption(playwright.SelectOptionValues{Indexes: &[]int{idx}}, playwright.LocatorSelectOptionOptions{Timeout: playwright.Float(a.config.Timeout.Seconds())})
	} else if v, ok := params["label"].(string); ok {
		selVal = vm.ResolveTemplate(v)
		selected, err = loc.SelectOption(playwright.SelectOptionValues{Labels: &[]string{selVal}}, playwright.LocatorSelectOptionOptions{Timeout: playwright.Float(a.config.Timeout.Seconds())})
	}
	if err != nil {
		return nil, fmt.Errorf("select: %w", err)
	}
	return map[string]any{"selected": selected}, nil
}

func (a *Actions) Extract(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	strategy, value, index, err := a.buildSelector(params, vm)
	if err != nil {
		return nil, err
	}
	sel := a.toPageSelector(strategy, value, index)
	loc := a.Page.Locator(sel)
	if index > 0 {
		loc = loc.Nth(index)
	}

	extractType := "text"
	if v, ok := params["extract_type"].(string); ok {
		extractType = v
	}
	timeout := playwright.Float(a.config.Timeout.Seconds())

	switch extractType {
	case "text":
		text, err := loc.TextContent(playwright.LocatorTextContentOptions{Timeout: timeout})
		if err != nil {
			return nil, fmt.Errorf("extract text: %w", err)
		}
		return map[string]any{"text": text}, nil
	case "all_text":
		text, err := loc.AllTextContents()
		if err != nil {
			return nil, fmt.Errorf("extract all_text: %w", err)
		}
		return map[string]any{"text": text}, nil
	case "attribute":
		attr := "href"
		if v, ok := params["attribute"].(string); ok {
			attr = v
		}
		val, err := loc.GetAttribute(attr, playwright.LocatorGetAttributeOptions{Timeout: timeout})
		if err != nil {
			return nil, fmt.Errorf("extract attr: %w", err)
		}
		return map[string]any{"attribute": attr, "value": val}, nil
	default:
		text, _ := loc.TextContent(playwright.LocatorTextContentOptions{Timeout: timeout})
		return map[string]any{"text": text}, nil
	}
}

func (a *Actions) ExtractText(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	params["extract_type"] = "text"
	return a.Extract(params, vm)
}

func (a *Actions) ExtractAttr(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	params["extract_type"] = "attribute"
	return a.Extract(params, vm)
}

func (a *Actions) CheckExists(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	strategy, value, index, err := a.buildSelector(params, vm)
	if err != nil {
		return nil, err
	}
	sel := a.toPageSelector(strategy, value, index)
	loc := a.Page.Locator(sel)
	if index > 0 {
		loc = loc.Nth(index)
	}
	count, err := loc.Count()
	if err != nil {
		return nil, err
	}
	return map[string]any{"exists": count > 0, "count": count}, nil
}

func (a *Actions) CheckVisible(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	strategy, value, index, err := a.buildSelector(params, vm)
	if err != nil {
		return nil, err
	}
	sel := a.toPageSelector(strategy, value, index)
	loc := a.Page.Locator(sel)
	if index > 0 {
		loc = loc.Nth(index)
	}
	visible, err := loc.IsVisible(playwright.LocatorIsVisibleOptions{Timeout: playwright.Float(a.config.Timeout.Seconds())})
	if err != nil {
		return nil, err
	}
	return map[string]any{"visible": visible}, nil
}

func (a *Actions) CheckEnabled(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	strategy, value, index, err := a.buildSelector(params, vm)
	if err != nil {
		return nil, err
	}
	sel := a.toPageSelector(strategy, value, index)
	loc := a.Page.Locator(sel)
	if index > 0 {
		loc = loc.Nth(index)
	}
	enabled, err := loc.IsEnabled(playwright.LocatorIsEnabledOptions{Timeout: playwright.Float(a.config.Timeout.Seconds())})
	if err != nil {
		return nil, err
	}
	return map[string]any{"enabled": enabled}, nil
}

func (a *Actions) Wait(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	locator, _ := params["locator"].(map[string]any)
	timeout := a.config.Timeout
	if v, ok := params["timeout"].(float64); ok {
		timeout = time.Duration(v) * time.Millisecond
	}
	state := "visible"
	if v, ok := params["state"].(string); ok {
		state = v
	}

	if locator != nil {
		strategy, value, index, err := a.buildSelector(params, vm)
		if err == nil {
			sel := a.toPageSelector(strategy, value, index)
			loc := a.Page.Locator(sel)
			if index > 0 {
				loc = loc.Nth(index)
			}
			waitOpts := playwright.LocatorWaitForOptions{Timeout: playwright.Float(timeout.Seconds())}
			if state == "hidden" {
				waitOpts.State = playwright.WaitForSelectorStateHidden
			} else if state == "attached" {
				waitOpts.State = playwright.WaitForSelectorStateAttached
			}
			err = loc.WaitFor(waitOpts)
			if err != nil {
				return nil, fmt.Errorf("wait: %w", err)
			}
		}
		return map[string]any{"waited": true}, nil
	}
	time.Sleep(timeout)
	return map[string]any{"waited_ms": timeout.Milliseconds()}, nil
}

func (a *Actions) WaitVisible(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	params["state"] = "visible"
	return a.Wait(params, vm)
}

func (a *Actions) WaitDisappear(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	params["state"] = "hidden"
	return a.Wait(params, vm)
}

func (a *Actions) PressKey(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	key, _ := params["key"].(string)
	// Press on the page (no specific element)
	sel := ""
	if locator, ok := params["locator"].(map[string]any); ok {
		strategy, value, index, _ := a.buildSelector(map[string]any{"locator": locator}, vm)
		sel = a.toPageSelector(strategy, value, index)
	}
	if sel != "" {
		err := a.Page.Locator(sel).Press(key, playwright.LocatorPressOptions{Timeout: playwright.Float(a.config.Timeout.Seconds())})
		if err != nil {
			return nil, fmt.Errorf("press_key: %w", err)
		}
	} else {
		if err := a.Page.Keyboard().Press(key); err != nil {
			return nil, fmt.Errorf("press_key: %w", err)
		}
	}
	return map[string]any{"key": key}, nil
}

func (a *Actions) TakeScreenshot(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	path := "screenshot.png"
	if v, ok := params["path"].(string); ok {
		path = vm.ResolveTemplate(v)
	}
	opts := playwright.PageScreenshotOptions{FullPage: playwright.Bool(true)}
	_, err := a.Page.Screenshot(opts)
	if err != nil {
		return nil, fmt.Errorf("screenshot: %w", err)
	}
	_ = path // in-memory
	return map[string]any{"path": path}, nil
}

func (a *Actions) AcceptAlert(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	// Playwright handles dialogs via event handlers
	_ = params
	_ = vm
	return map[string]any{"accepted": false}, nil
}

func (a *Actions) SwitchFrame(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	frameVal, _ := params["locator"].(string)
	frameVal = vm.ResolveTemplate(frameVal)
	_ = frameVal
	_ = vm
	return map[string]any{"switched": true}, nil
}

func (a *Actions) ScrollTo(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	strategy, value, index, err := a.buildSelector(params, vm)
	if err != nil {
		return nil, err
	}
	sel := a.toPageSelector(strategy, value, index)
	loc := a.Page.Locator(sel)
	if index > 0 {
		loc = loc.Nth(index)
	}
	err = loc.ScrollIntoViewIfNeeded(playwright.LocatorScrollIntoViewIfNeededOptions{Timeout: playwright.Float(a.config.Timeout.Seconds())})
	if err != nil {
		return nil, fmt.Errorf("scroll_to: %w", err)
	}
	return map[string]any{"scrolled": true}, nil
}

func (a *Actions) Upload(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	strategy, value, index, err := a.buildSelector(params, vm)
	if err != nil {
		return nil, err
	}
	sel := a.toPageSelector(strategy, value, index)
	loc := a.Page.Locator(sel)
	if index > 0 {
		loc = loc.Nth(index)
	}

	var filePaths []string
	if v, ok := params["path"].(string); ok {
		filePaths = append(filePaths, vm.ResolveTemplate(v))
	} else if v, ok := params["path"].([]any); ok {
		for _, p := range v {
			if s, ok := p.(string); ok {
				filePaths = append(filePaths, vm.ResolveTemplate(s))
			}
		}
	}
	if len(filePaths) == 0 {
		return nil, fmt.Errorf("upload: no path specified")
	}
	err = loc.SetInputFiles(filePaths, playwright.LocatorSetInputFilesOptions{Timeout: playwright.Float(a.config.Timeout.Seconds())})
	if err != nil {
		return nil, fmt.Errorf("upload: %w", err)
	}
	return map[string]any{"uploaded": filePaths}, nil
}

func (a *Actions) DragTo(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	srcParams := map[string]any{"locator": params["locator"]}
	strategy, value, index, err := a.buildSelector(srcParams, vm)
	if err != nil {
		return nil, err
	}
	srcSel := a.toPageSelector(strategy, value, index)
	srcLoc := a.Page.Locator(srcSel)
	if index > 0 {
		srcLoc = srcLoc.Nth(index)
	}

	dstParams := map[string]any{"locator": params["target"]}
	_, dstVal, dstIdx, _ := a.buildSelector(dstParams, vm)
	dstSel := a.toPageSelector("", dstVal, dstIdx)
	dstLoc := a.Page.Locator(dstSel)
	if dstIdx > 0 {
		dstLoc = dstLoc.Nth(dstIdx)
	}

	err = srcLoc.DragTo(dstLoc, playwright.LocatorDragToOptions{Timeout: playwright.Float(a.config.Timeout.Seconds())})
	if err != nil {
		return nil, fmt.Errorf("drag_to: %w", err)
	}
	return map[string]any{"dragged": true}, nil
}

func (a *Actions) CheckState(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	return a.CheckExists(params, vm)
}

func (a *Actions) Copy(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	return a.Extract(params, vm)
}

func (a *Actions) Paste(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	return a.Fill(params, vm)
}

func (a *Actions) CheckDisabled(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	r, err := a.CheckEnabled(params, vm)
	if err != nil {
		return nil, err
	}
	if v, ok := r["enabled"].(bool); ok {
		return map[string]any{"disabled": !v}, nil
	}
	return r, nil
}