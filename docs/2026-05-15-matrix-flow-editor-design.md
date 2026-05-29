# Matrix Flow Editor Design

## Overview

Replace the current YAML text editor with a **graphical matrix (table) flow editor**. Each row is a step or control statement; columns represent page, control, action, condition, value, and optional error-handling parameters. Control flow (if/else, loops) uses **indentation-based nesting**, similar to Python.

## Architecture

```
┌─ MatrixEditor (QWidget) ────────────────────────────────┐
│  ┌─ Toolbar ──────────────────────────────────────────┐ │
│  │ [新建] [打开] [保存] [校验] [生成YAML] [运行]        │ │
│  └────────────────────────────────────────────────────┘ │
│  ┌─ MatrixTable (QTableView + custom model) ──────────┐ │
│  │  # | 页面 | 控件 | 动作 | 条件 | 值 | [超时|重试]   │ │
│  │  1 | ...  | ...  | ...  | ...  | ... | ...        │ │
│  │   2| ...  | ...  | ...  | ...  | ... | ...        │ │ (缩进) │
│  └────────────────────────────────────────────────────┘ │
│  ┌─ Status bar ───────────────────────────────────────┐ │
│  │ 校验通过 / 错误信息                                  │ │
│  └────────────────────────────────────────────────────┘ │
└──────────────────────────────────────────────────────────┘
```

**Delegate pattern**: Each column uses a custom delegate:
- `RowNumberDelegate` — auto-numbered, read-only
- `PageDelegate` — combo-box (URL bookmarks + `@页面标题`)
- `ControlDelegate` — combo-box (controls list from `elements/controls.json`)
- `ActionDelegate` — grouped combo-box (logic ops + control actions)
- `ConditionDelegate` — free text with suggested keywords
- `ValueDelegate` — free text with type hinting (`$A1`, `"str"`, `123`)

**Model**: `MatrixFlowModel(QAbstractTableModel)` — stores list of `MatrixRow` objects. Handles indentation, validation, row insert/delete/move.

## Data Model

### MatrixRow

```python
@dataclass
class MatrixRow:
    row_number: int          # auto-assigned
    indent: int              # 0=root, 1=child of if/loop, 2=grandchild
    page: str                # URL or @page_title
    control: str             # control name (from controls list)
    action: str              # action keyword or control statement (if/else/loop/end/endloop/break/continue)
    condition: str           # logical expression, supports () and operators
    value: str               # parameter: "str", $A1, ${var}, 123, true/false
    timeout: int             # seconds, default 30
    retry: int               # count, default 0
    retry_interval: int      # ms, default 1000
    on_error: str            # "stop" | "skip" | "goto N"
    screenshot: bool         # default False
```

## Column Definitions

| # | Column | Type | Source | Example |
|---|--------|------|--------|---------|
| 1 | **#** | auto-increment integer | — | `1`, `2` |
| 2 | **页面** | string (combo) | URL bookmarks + `@title` from controls | `https://xxx.com`, `@确认对话框` |
| 3 | **控件** | string (combo) | `elements/controls.json` | `确认按钮` |
| 4 | **动作** | string (grouped combo) | See action list below | `click`, `fill`, `if`, `loop` |
| 5 | **条件** | string (text) | free input, `()` supported | `(${a} == "ok") and (${b} > 0)` |
| 6 | **值** | string (text) | free input, type auto-detect | `"张三"`, `$A1`, `${var}` |
| 7 | **超时** | int | spin-box, hidden by default | `30` |
| 8 | **重试** | int | spin-box, hidden by default | `3` |
| 9 | **出错动作** | string (combo) | `stop`, `skip`, `goto N` | `goto 8` |

### Action Categories

**Logic operators** (used in `condition` column, also usable as action for `if`):
`==`, `!=`, `>`, `<`, `>=`, `<=`, `contains`, `not_contains`, `starts_with`, `ends_with`, `is_empty`, `not_empty`, `is_true`, `is_false`, `in_list`, `matches`

**Control actions**:
`click`, `dblclick`, `right_click`, `hover`, `fill`, `clear`, `select`, `copy`, `paste`, `extract_text`, `extract_attr`, `extract_table`, `scroll_to`, `drag_to`, `upload`, `press_key`, `check_visible`, `check_hidden`, `check_enabled`, `check_disabled`, `check_exists`, `wait_visible`, `wait_disappear`, `navigate`, `switch_frame`, `accept_alert`, `dismiss_alert`

**Control flow statements** (used in `action` column):
`if`, `else`, `end`, `loop`, `endloop`, `break`, `continue`

### Value Type Detection

| Pattern | Type | Meaning |
|---------|------|---------|
| `"..."` or `'...'` | string | Literal |
| `123` or `12.3` | number | Integer / float |
| `true` / `false` | boolean | — |
| `$A1` | excel_cell | Current sheet, A1 |
| `$Sheet1!B2` | excel_cell | Named sheet, B2 |
| `$A2:A` | excel_range | Column A from row 2 to end |
| `${var}` or `${var.path}` | variable | Flow variable reference |

## Control Flow (Indentation-Based)

```
#  缩进  页面    控件    动作      条件          值
1   0   @登录页  用户框  fill                     $A1
2   0          密码框  fill                     $A2
3   0          登录按钮 click
4   0                  if       ${ok}==true
5   1    @首页   欢迎文字 check_exists
6   1                                         ${username}
7   0                  else
8   1    @登录页  错误     check_exists
9   0                  end
10  0                  loop    3
11  1    @列表页  下一行   click
12  0                  endloop
```

### Indentation Rules

1. `if` / `loop` opens a new block; subsequent rows indented +1 are inside the block.
2. `else` is at the same indent as its matching `if`.
3. `end` / `endloop` closes the block, at same indent as its opener.
4. `break` / `continue` must be inside a `loop` block.
5. Empty lines and comment lines are ignored.

## Error Handling & Optional Columns

Each row has optional hidden columns (toggleable via toolbar):

| Field | Default | Description |
|-------|---------|-------------|
| timeout | 30 | Max wait seconds for this step |
| retry | 0 | Number of retries on failure |
| retry_interval | 1000 | Milliseconds between retries |
| on_error | "stop" | `stop`(halt flow), `skip`(skip row), `goto N`(jump to row N) |
| screenshot | false | Take screenshot on error |

## UI Layout

### Toolbar
- **新建** / **打开** / **保存** / **另存为** — file operations
- **添加行** — insert row below current
- **删除行** — delete selected row(s)
- **上移 / 下移** — reorder rows
- **增加缩进 / 减少缩进** — Tab / Shift+Tab
- **显示高级列** — toggle timeout/retry/on_error columns
- **校验** — validate syntax and structure
- **生成 YAML** — preview/export to YAML
- **运行** — execute flow

### Keyboard Shortcuts
- `Tab` — increase indent
- `Shift+Tab` — decrease indent
- `Enter` — next row
- `F2` — edit cell
- `Ctrl+Enter` — insert row below
- `Ctrl+D` — delete row

### Context Menu (right-click row)
- 插入行上方 / 插入行下方
- 删除行
- 复制行内容 / 粘贴值到当前行
- 跳转到行 (goto)

## YAML Output Format

```yaml
name: "示例流程"
description: ""
variables: {}
steps:
  - id: step_1
    action: browser.navigate
    params:
      url: "https://xxx.com/login"
  - id: step_2
    action: browser.fill
    params:
      locator: {strategy: css, value: "#username"}
      value: "$A1"                    # excel reference
  - id: step_3
    action: browser.click
    params:
      locator: {strategy: css, value: "#loginBtn"}
  - id: step_4
    if: "${login_ok} == true"
    steps:
      - id: step_5
        action: browser.check_exists
        params:
          locator: {strategy: css, value: ".welcome"}
  - id: step_6
    else: null
    steps:
      - id: step_7
        action: browser.check_exists
        params:
          locator: {strategy: css, value: ".error"}
  - id: step_8
    loop: 3
    steps:
      - id: step_9
        action: browser.click
        params:
          locator: {strategy: css, value: ".next-btn"}
```

## Files Changed / Created

| File | Action | Purpose |
|------|--------|---------|
| `src/gui/matrix_editor.py` | CREATE | MatrixFlowEditor widget (table + toolbar + model) |
| `src/gui/matrix_model.py` | CREATE | MatrixFlowModel (QAbstractTableModel), MatrixRow dataclass |
| `src/gui/matrix_delegates.py` | CREATE | Column delegates (combo, spinbox, row number) |
| `src/gui/matrix_export.py` | CREATE | Matrix → YAML converter |
| `src/core/flow_parser.py` | MODIFY | Support `if`/`else`/`loop` in step parsing |
| `src/core/step_runner.py` | MODIFY | Execute `if`/`else`/`loop` control flow |
| `src/gui/main_window.py` | MODIFY | Replace FlowEditor tab with MatrixEditor |
| `src/models/step.py` | MODIFY | Add `condition`, `loop_count`, `loop_excel_range` fields |

## Implementation Scope

Phase 1: Matrix UI with basic editing
- MatrixFlowModel + MatrixRow
- Table view with delegates
- Row insert/delete/indent
- Action/Page/Control combo boxes populated from stored data

Phase 2: Control flow & YAML export
- Indentation parser
- YAML export with if/else/loop nesting
- Flow parser support for control flow structures

Phase 3: Integration & execution
- Step runner support for if/else/loop
- Excel value resolution
- Page verification embedded in control lookup
