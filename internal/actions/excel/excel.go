package excel

import (
	"fmt"
	"strconv"
	"strings"

	"gorpa/internal/engine"

	"github.com/xuri/excelize/v2"
)

type Actions struct {
	// State for stateful operations
	f          *excelize.File
	sheet      string
	curRow     int
	curCol     int
	currentPath string
}

func New() *Actions { return &Actions{} }

func (a *Actions) Open(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	path := ""
	if v, ok := params["path"].(string); ok {
		path = vm.ResolveTemplate(v)
	} else if v, ok := params["path"].(float64); ok {
		path = strconv.FormatFloat(v, 'f', -1, 64)
	}
	sheet := ""
	if v, ok := params["sheet"].(string); ok {
		sheet = v
	}

	f, err := excelize.OpenFile(path)
	if err != nil {
		return nil, fmt.Errorf("open excel: %w", err)
	}
	a.f = f
	a.currentPath = path

	if sheet == "" {
		a.sheet = f.GetSheetList()[0]
	} else {
		a.sheet = sheet
	}
	a.curRow = 1
	a.curCol = 1

	return map[string]any{"path": path, "sheet": a.sheet, "row_count": a.getRowCount()}, nil
}

func (a *Actions) ActivateSheet(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	name, _ := params["name"].(string)
	a.sheet = name
	a.curRow = 1
	a.curCol = 1
	return map[string]any{"sheet": name}, nil
}

func (a *Actions) CellRead(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	coord := ""
	if v, ok := params["cell"].(string); ok {
		coord = v
	}
	row := 0
	if v, ok := params["row"].(float64); ok {
		row = int(v)
	}
	col := 0
	if v, ok := params["column"].(float64); ok {
		col = int(v)
	}

	if coord != "" {
		cell, err := a.f.GetCellValue(a.sheet, coord)
		if err != nil {
			return nil, fmt.Errorf("cell read: %w", err)
		}
		return map[string]any{"cell": coord, "value": cell}, nil
	}
	if row > 0 && col > 0 {
		cell := toCellName(row, col)
		val, err := a.f.GetCellValue(a.sheet, cell)
		if err != nil {
			return nil, fmt.Errorf("cell read: %w", err)
		}
		return map[string]any{"cell": cell, "value": val}, nil
	}
	return nil, fmt.Errorf("cell_read requires cell or row+column")
}

func (a *Actions) WriteCell(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	cell, _ := params["cell"].(string)
	value := params["value"]
	if v, ok := value.(string); ok {
		value = vm.ResolveTemplate(v)
	}
	if err := a.f.SetCellValue(a.sheet, cell, value); err != nil {
		return nil, fmt.Errorf("write_cell: %w", err)
	}
	a.saveIfNeeded()
	return map[string]any{"cell": cell, "value": value}, nil
}

func (a *Actions) ReadRow(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	row := 1
	if v, ok := params["row"].(float64); ok {
		row = int(v)
	}
	cells, _ := a.f.GetCols(a.sheet)
	if row < 1 || row > len(cells) {
		return nil, fmt.Errorf("row out of range")
	}
	values := []any{}
	for _, rowCells := range cells {
		if len(values) < row {
			for i := len(values); i < row-1; i++ {
				values = append(values, "")
			}
		}
		if row-1 < len(rowCells) {
			values = append(values, rowCells[row-1])
		} else {
			values = append(values, "")
		}
	}
	_ = params
	return map[string]any{"row": row, "values": values}, nil
}

func (a *Actions) WriteRow(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	row := params["row"]
	values := params["values"]

	r := 1
	if v, ok := row.(float64); ok {
		r = int(v)
	}
	vals := []any{}
	if v, ok := values.([]any); ok {
		for _, x := range v {
			vals = append(vals, x)
		}
	}

	for colIdx, val := range vals {
		if v, ok := val.(string); ok {
			val = vm.ResolveTemplate(v)
		}
		cell := toCellName(r, colIdx+1)
		a.f.SetCellValue(a.sheet, cell, val)
	}
	a.saveIfNeeded()
	return map[string]any{"row": r, "written": len(vals)}, nil
}

func (a *Actions) ReadRange(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	start, _ := params["start"].(string)
	end, _ := params["end"].(string)
	rows, err := a.f.GetRows(a.sheet)
	if err != nil {
		return nil, fmt.Errorf("read_range: %w", err)
	}
	_ = start
	_ = end
	_ = vm
	return map[string]any{"rows": rows}, nil
}

func (a *Actions) WriteRange(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	start, _ := params["start"].(string)
	data, ok := params["data"].([]any)
	if !ok {
		return nil, fmt.Errorf("write_range requires data array")
	}
	resolved := make([]any, len(data))
	for i, v := range data {
		if s, ok := v.(string); ok {
			resolved[i] = vm.ResolveTemplate(s)
		} else {
			resolved[i] = v
		}
	}
	for i, val := range resolved {
		cell, err := excelize.CoordinatesToCellName(i+1, 1)
		if err != nil {
			return nil, err
		}
		a.f.SetCellValue(a.sheet, start+cell, val)
	}
	a.saveIfNeeded()
	return map[string]any{"written": len(resolved)}, nil
}

func (a *Actions) GetRowCount(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	return map[string]any{"count": a.getRowCount()}, nil
}

func (a *Actions) getRowCount() int {
	rows, _ := a.f.GetRows(a.sheet)
	return len(rows)
}

func (a *Actions) Save(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	path := a.currentPath
	if v, ok := params["path"].(string); ok && v != "" {
		path = v
	}
	if path == "" {
		return nil, fmt.Errorf("no path specified")
	}
	if err := a.f.SaveAs(path); err != nil {
		return nil, fmt.Errorf("save: %w", err)
	}
	a.currentPath = path
	return map[string]any{"path": path}, nil
}

func (a *Actions) Close(params map[string]any, vm *engine.VariableManager) (map[string]any, error) {
	if a.f != nil {
		a.f.Close()
		a.f = nil
	}
	_ = params
	_ = vm
	return map[string]any{}, nil
}

func (a *Actions) saveIfNeeded() {
	// Auto-save disabled by default to avoid excessive writes
}

func toCellName(row, col int) string {
	cell, _ := excelize.CoordinatesToCellName(col, row)
	return cell
}

func parseCellRef(ref string) (row, col int) {
	ref = strings.ToUpper(ref)
	i := 0
	for i < len(ref) && ref[i] >= 'A' && ref[i] <= 'Z' {
		i++
	}
	colStr := ref[:i]
	rowStr := ref[i:]
	col = 0
	for _, c := range colStr {
		col = col*26 + int(c-'A') + 1
	}
	if rowStr != "" {
		row, _ = strconv.Atoi(rowStr)
	}
	return
}