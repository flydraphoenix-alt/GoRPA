package main

import (
	browserpkg "gorpa/internal/actions/browser"
	excelpkg "gorpa/internal/actions/excel"
	systempkg "gorpa/internal/actions/system"
	"gorpa/internal/engine"
)

type systemHandler struct{}

func (h *systemHandler) Wait(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	return systempkg.New().Wait(params, vm)
}
func (h *systemHandler) Log(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	return systempkg.New().Log(params, vm)
}
func (h *systemHandler) SetVariable(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	return systempkg.New().SetVariable(params, vm)
}

type excelHandler struct{}

func (h *excelHandler) Open(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	return excelpkg.New().Open(params, vm)
}
func (h *excelHandler) ActivateSheet(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	return excelpkg.New().ActivateSheet(params, vm)
}
func (h *excelHandler) CellRead(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	return excelpkg.New().CellRead(params, vm)
}
func (h *excelHandler) WriteCell(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	return excelpkg.New().WriteCell(params, vm)
}
func (h *excelHandler) ReadRow(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	return excelpkg.New().ReadRow(params, vm)
}
func (h *excelHandler) WriteRow(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	return excelpkg.New().WriteRow(params, vm)
}
func (h *excelHandler) ReadRange(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	return excelpkg.New().ReadRange(params, vm)
}
func (h *excelHandler) WriteRange(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	return excelpkg.New().WriteRange(params, vm)
}
func (h *excelHandler) GetRowCount(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	return excelpkg.New().GetRowCount(params, vm)
}
func (h *excelHandler) Save(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	return excelpkg.New().Save(params, vm)
}
func (h *excelHandler) Close(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	return excelpkg.New().Close(params, vm)
}

type browserHandler struct{}

var browserInst = browserpkg.NewActions()

func (h *browserHandler) ensureBrowser() error {
	if browserInst.Page == nil {
		return browserInst.Start()
	}
	return nil
}

func (h *browserHandler) Navigate(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	if err := h.ensureBrowser(); err != nil {
		return nil, err
	}
	return browserInst.Navigate(params, vm)
}
func (h *browserHandler) Click(params map[string]any, vm *engine.VariableManager) (map[string]any, error)         { return browserInst.Click(params, vm) }
func (h *browserHandler) DblClick(params map[string]any, vm *engine.VariableManager) (map[string]any, error)        { return browserInst.DoubleClick(params, vm) }
func (h *browserHandler) RightClick(params map[string]any, vm *engine.VariableManager) (map[string]any, error)      { return browserInst.RightClick(params, vm) }
func (h *browserHandler) Hover(params map[string]any, vm *engine.VariableManager) (map[string]any, error)          { return browserInst.Hover(params, vm) }
func (h *browserHandler) Fill(params map[string]any, vm *engine.VariableManager) (map[string]any, error)           { return browserInst.Fill(params, vm) }
func (h *browserHandler) Clear(params map[string]any, vm *engine.VariableManager) (map[string]any, error)           { return browserInst.Clear(params, vm) }
func (h *browserHandler) Select(params map[string]any, vm *engine.VariableManager) (map[string]any, error)        { return browserInst.Select(params, vm) }
func (h *browserHandler) Extract(params map[string]any, vm *engine.VariableManager) (map[string]any, error)       { return browserInst.Extract(params, vm) }
func (h *browserHandler) ExtractText(params map[string]any, vm *engine.VariableManager) (map[string]any, error)   { return browserInst.ExtractText(params, vm) }
func (h *browserHandler) ExtractAttr(params map[string]any, vm *engine.VariableManager) (map[string]any, error)   { return browserInst.ExtractAttr(params, vm) }
func (h *browserHandler) CheckExists(params map[string]any, vm *engine.VariableManager) (map[string]any, error)   { return browserInst.CheckExists(params, vm) }
func (h *browserHandler) CheckVisible(params map[string]any, vm *engine.VariableManager) (map[string]any, error)  { return browserInst.CheckVisible(params, vm) }
func (h *browserHandler) CheckEnabled(params map[string]any, vm *engine.VariableManager) (map[string]any, error)  { return browserInst.CheckEnabled(params, vm) }
func (h *browserHandler) CheckDisabled(params map[string]any, vm *engine.VariableManager) (map[string]any, error)  { return browserInst.CheckDisabled(params, vm) }
func (h *browserHandler) CheckState(params map[string]any, vm *engine.VariableManager) (map[string]any, error)     { return browserInst.CheckState(params, vm) }
func (h *browserHandler) Wait(params map[string]any, vm *engine.VariableManager) (map[string]any, error)          { return browserInst.Wait(params, vm) }
func (h *browserHandler) WaitVisible(params map[string]any, vm *engine.VariableManager) (map[string]any, error)    { return browserInst.WaitVisible(params, vm) }
func (h *browserHandler) WaitDisappear(params map[string]any, vm *engine.VariableManager) (map[string]any, error) { return browserInst.WaitDisappear(params, vm) }
func (h *browserHandler) PressKey(params map[string]any, vm *engine.VariableManager) (map[string]any, error)       { return browserInst.PressKey(params, vm) }
func (h *browserHandler) TakeScreenshot(params map[string]any, vm *engine.VariableManager) (map[string]any, error) { return browserInst.TakeScreenshot(params, vm) }
func (h *browserHandler) SwitchFrame(params map[string]any, vm *engine.VariableManager) (map[string]any, error)   { return browserInst.SwitchFrame(params, vm) }
func (h *browserHandler) ScrollTo(params map[string]any, vm *engine.VariableManager) (map[string]any, error)      { return browserInst.ScrollTo(params, vm) }
func (h *browserHandler) Upload(params map[string]any, vm *engine.VariableManager) (map[string]any, error)        { return browserInst.Upload(params, vm) }
func (h *browserHandler) DragTo(params map[string]any, vm *engine.VariableManager) (map[string]any, error)      { return browserInst.DragTo(params, vm) }
func (h *browserHandler) Copy(params map[string]any, vm *engine.VariableManager) (map[string]any, error)          { return browserInst.Copy(params, vm) }
func (h *browserHandler) Paste(params map[string]any, vm *engine.VariableManager) (map[string]any, error)          { return browserInst.Paste(params, vm) }