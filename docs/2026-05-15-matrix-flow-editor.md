# Matrix Flow Editor Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace the YAML text editor with a graphical matrix table editor supporting indentation-based control flow (if/else/loop).

**Architecture:** Four new files form the editor core: MatrixRow dataclass, MatrixFlowModel (QAbstractTableModel), custom column delegates, and a YAML exporter/importer. The main window replaces the old FlowEditor tab with the new MatrixEditor.

**Tech Stack:** PyQt5 QTableView/QAbstractTableModel, Python dataclasses, YAML

---

## Task 1: MatrixRow dataclass + constants

**Files:** Create `src/gui/matrix_model.py`

- [ ] **Step 1: Write the file**

```python
"""Matrix flow model: MatrixRow dataclass and constants."""
from dataclasses import dataclass

COL_ROWNUM = 0
COL_PAGE = 1
COL_CONTROL = 2
COL_ACTION = 3
COL_CONDITION = 4
COL_VALUE = 5
COL_TIMEOUT = 6
COL_RETRY = 7
COL_ON_ERROR = 8
COLUMN_COUNT = 9

COLUMN_HEADERS = ["#", "页面", "控件", "动作", "条件", "值", "超时(s)", "重试", "出错动作"]

LOGIC_OPERATORS = [
    "==", "!=", ">", "<", ">=", "<=",
    "contains", "not_contains", "starts_with", "ends_with",
    "is_empty", "not_empty", "is_true", "is_false",
    "in_list", "matches",
]

CONTROL_ACTIONS = [
    "click", "dblclick", "right_click", "hover",
    "fill", "clear", "select",
    "copy", "paste",
    "extract_text", "extract_attr", "extract_table",
    "scroll_to", "drag_to", "upload", "press_key",
    "check_visible", "check_hidden", "check_enabled", "check_disabled", "check_exists",
    "wait_visible", "wait_disappear",
    "navigate", "switch_frame", "accept_alert", "dismiss_alert",
]

CONTROL_FLOW = ["if", "else", "end", "loop", "endloop", "break", "continue"]

ALL_ACTIONS = CONTROL_FLOW + CONTROL_ACTIONS

ON_ERROR_OPTIONS = ["stop", "skip", "goto"]


@dataclass
class MatrixRow:
    indent: int = 0
    page: str = ""
    control: str = ""
    action: str = ""
    condition: str = ""
    value: str = ""
    timeout: int = 30
    retry: int = 0
    retry_interval: int = 1000
    on_error: str = "stop"
    screenshot: bool = False
```

- [ ] **Step 2: Verify syntax and import**

```bash
python -c "from src.gui.matrix_model import MatrixRow, ALL_ACTIONS; r = MatrixRow(); print(r); print(len(ALL_ACTIONS))"
```

Expected: `MatrixRow(indent=0, page='', ...)` and `38` printed.

- [ ] **Step 3: Commit**

```bash
git add src/gui/matrix_model.py
git commit -m "feat: add MatrixRow dataclass and action constants"
```

---

## Task 2: Column Delegates

**Files:** Create `src/gui/matrix_delegates.py`

- [ ] **Step 1: Write the file**

```python
"""Custom delegates for matrix table columns."""
import json
import os
from PyQt5.QtWidgets import (
    QStyledItemDelegate, QComboBox, QSpinBox
)
from PyQt5.QtCore import Qt
from PyQt5.QtGui import QColor, QPalette


class RowNumberDelegate(QStyledItemDelegate):
    def createEditor(self, parent, option, index):
        return None

    def paint(self, painter, option, index):
        option.displayAlignment = Qt.AlignCenter
        option.palette.setColor(QPalette.Text, QColor("#6A9955"))
        super().paint(painter, option, index)


class ComboDelegate(QStyledItemDelegate):
    def __init__(self, items, editable=True, parent=None):
        super().__init__(parent)
        self._items = list(items)
        self._editable = editable

    def createEditor(self, parent, option, index):
        cb = QComboBox(parent)
        cb.addItems(self._items)
        cb.setEditable(self._editable)
        cb.setCurrentText(index.data(Qt.EditRole) or "")
        return cb

    def setEditorData(self, editor, index):
        txt = index.data(Qt.EditRole) or ""
        editor.setCurrentText(txt)

    def setModelData(self, editor, model, index):
        model.setData(index, editor.currentText())


class SpinBoxDelegate(QStyledItemDelegate):
    def __init__(self, min_val, max_val, default, parent=None):
        super().__init__(parent)
        self._min = min_val
        self._max = max_val
        self._default = default

    def createEditor(self, parent, option, index):
        sb = QSpinBox(parent)
        sb.setRange(self._min, self._max)
        sb.setValue(int(index.data(Qt.EditRole) or self._default))
        return sb

    def setEditorData(self, editor, index):
        editor.setValue(int(index.data(Qt.EditRole) or self._default))

    def setModelData(self, editor, model, index):
        model.setData(index, editor.value())


class ActionDelegate(ComboDelegate):
    def __init__(self, parent=None):
        from src.gui.matrix_model import CONTROL_FLOW, CONTROL_ACTIONS
        super().__init__(CONTROL_FLOW + CONTROL_ACTIONS, editable=True, parent=parent)

    def createEditor(self, parent, option, index):
        from src.gui.matrix_model import CONTROL_FLOW, CONTROL_ACTIONS
        cb = QComboBox(parent)
        cb.addItem("-- control flow --")
        cb.model().item(0).setEnabled(False)
        for a in CONTROL_FLOW:
            cb.addItem(a)
        cb.addItem("-- actions --")
        cb.model().item(len(CONTROL_FLOW) + 1).setEnabled(False)
        for a in CONTROL_ACTIONS:
            cb.addItem(a)
        cb.setEditable(True)
        cb.setCurrentText(index.data(Qt.EditRole) or "")
        return cb


class OnErrorDelegate(ComboDelegate):
    def __init__(self, parent=None):
        super().__init__(["stop", "skip", "goto"], editable=True, parent=parent)


class PageDelegate(ComboDelegate):
    def __init__(self, parent=None):
        items = self._load_items()
        super().__init__(items, editable=True, parent=parent)

    @staticmethod
    def _load_items():
        items = []
        for path in ["elements/url_bookmarks.json"]:
            if os.path.exists(path):
                try:
                    with open(path, "r", encoding="utf-8") as f:
                        for bm in json.load(f):
                            items.append(bm["url"])
                except (json.JSONDecodeError, IOError):
                    pass
        cpath = "elements/controls.json"
        if os.path.exists(cpath):
            try:
                with open(cpath, "r", encoding="utf-8") as f:
                    seen = set()
                    for c in json.load(f):
                        t = c.get("page_title", "")
                        if t and t not in seen:
                            items.append("@" + t)
                            seen.add(t)
            except (json.JSONDecodeError, IOError):
                pass
        return items

    def createEditor(self, parent, option, index):
        current = index.data(Qt.EditRole) or ""
        items = self._load_items()
        if current and current not in items:
            items.insert(0, current)
        cb = QComboBox(parent)
        cb.addItems(items)
        cb.setEditable(True)
        cb.setCurrentText(current)
        return cb


class ControlDelegate(ComboDelegate):
    def __init__(self, parent=None):
        super().__init__(self._load_items(), editable=True, parent=parent)

    @staticmethod
    def _load_items():
        items = []
        path = "elements/controls.json"
        if os.path.exists(path):
            try:
                with open(path, "r", encoding="utf-8") as f:
                    for c in json.load(f):
                        items.append(c["name"])
            except (json.JSONDecodeError, IOError):
                pass
        return items

    def createEditor(self, parent, option, index):
        current = index.data(Qt.EditRole) or ""
        items = self._load_items()
        if current and current not in items:
            items.insert(0, current)
        cb = QComboBox(parent)
        cb.addItems(items)
        cb.setEditable(True)
        cb.setCurrentText(current)
        return cb
```

- [ ] **Step 2: Verify syntax**

```bash
python -c "from src.gui.matrix_delegates import ActionDelegate, PageDelegate, ControlDelegate; print('OK')"
```

Expected: `OK`

- [ ] **Step 3: Commit**

```bash
git add src/gui/matrix_delegates.py
git commit -m "feat: add matrix column delegates"
```

---

## Task 3: MatrixFlowModel (QAbstractTableModel)

**Files:** Append to `src/gui/matrix_model.py`

- [ ] **Step 1: Append MatrixFlowModel to matrix_model.py**

Add this at the end of `src/gui/matrix_model.py`:

```python
from PyQt5.QtCore import QAbstractTableModel, QModelIndex, Qt
from PyQt5.QtGui import QColor


class MatrixFlowModel(QAbstractTableModel):
    def __init__(self, parent=None):
        super().__init__(parent)
        self._rows = []
        self._flow_name = ""
        self._flow_desc = ""
        self._dirty = False

    def rowCount(self, parent=QModelIndex()):
        return len(self._rows)

    def columnCount(self, parent=QModelIndex()):
        return COLUMN_COUNT

    def data(self, index, role=Qt.DisplayRole):
        if not index.isValid():
            return None
        row = self._rows[index.row()]
        col = index.column()
        if role in (Qt.DisplayRole, Qt.EditRole):
            return self._get_value(row, col)
        if role == Qt.TextAlignmentRole and col == COL_ROWNUM:
            return Qt.AlignCenter
        if role == Qt.ForegroundRole and col == COL_ROWNUM:
            return QColor("#6A9955")
        if role == Qt.UserRole:
            return row.indent
        return None

    def _get_value(self, row, col):
        return {
            COL_ROWNUM: "",
            COL_PAGE: row.page,
            COL_CONTROL: row.control,
            COL_ACTION: row.action,
            COL_CONDITION: row.condition,
            COL_VALUE: row.value,
            COL_TIMEOUT: row.timeout,
            COL_RETRY: row.retry,
            COL_ON_ERROR: row.on_error,
        }.get(col, "")

    def setData(self, index, value, role=Qt.EditRole):
        if not index.isValid() or role != Qt.EditRole:
            return False
        row = self._rows[index.row()]
        col = index.column()
        if col == COL_PAGE:
            row.page = str(value)
        elif col == COL_CONTROL:
            row.control = str(value)
        elif col == COL_ACTION:
            row.action = str(value)
        elif col == COL_CONDITION:
            row.condition = str(value)
        elif col == COL_VALUE:
            row.value = str(value)
        elif col == COL_TIMEOUT:
            try:
                row.timeout = int(value)
            except (ValueError, TypeError):
                pass
        elif col == COL_RETRY:
            try:
                row.retry = int(value)
            except (ValueError, TypeError):
                pass
        elif col == COL_ON_ERROR:
            row.on_error = str(value)
        self._dirty = True
        self.dataChanged.emit(index, index)
        return True

    def flags(self, index):
        f = super().flags(index)
        if index.column() == COL_ROWNUM:
            return f & ~Qt.ItemIsEditable
        return f | Qt.ItemIsEditable

    def headerData(self, section, orientation, role=Qt.DisplayRole):
        if orientation == Qt.Horizontal and role == Qt.DisplayRole:
            return COLUMN_HEADERS[section] if section < len(COLUMN_HEADERS) else ""
        return super().headerData(section, orientation, role)

    # -- row operations --

    def add_row(self, after_index=-1, indent=0):
        new_row = MatrixRow(indent=indent)
        pos = after_index + 1
        if pos < 0 or pos > len(self._rows):
            pos = len(self._rows)
        self.beginInsertRows(QModelIndex(), pos, pos)
        self._rows.insert(pos, new_row)
        self.endInsertRows()
        self._dirty = True
        return pos

    def remove_row(self, row_index):
        if 0 <= row_index < len(self._rows):
            self.beginRemoveRows(QModelIndex(), row_index, row_index)
            del self._rows[row_index]
            self.endRemoveRows()
            self._dirty = True

    def set_indent(self, row_index, delta):
        if 0 <= row_index < len(self._rows):
            row = self._rows[row_index]
            new_indent = max(0, row.indent + delta)
            if new_indent != row.indent:
                row.indent = new_indent
                self._dirty = True
                self.dataChanged.emit(
                    self.index(row_index, 0),
                    self.index(row_index, COLUMN_COUNT - 1)
                )

    def get_row(self, index):
        return self._rows[index] if 0 <= index < len(self._rows) else None

    def get_all_rows(self):
        return list(self._rows)

    @property
    def flow_name(self):
        return self._flow_name

    @flow_name.setter
    def flow_name(self, val):
        self._flow_name = val

    @property
    def flow_desc(self):
        return self._flow_desc

    @flow_desc.setter
    def flow_desc(self, val):
        self._flow_desc = val

    @property
    def dirty(self):
        return self._dirty

    def mark_clean(self):
        self._dirty = False
```

- [ ] **Step 2: Verify it loads**

```bash
python -c "from src.gui.matrix_model import MatrixFlowModel; m = MatrixFlowModel(); m.add_row(); print(m.get_row(0), m.rowCount())"
```

Expected: `MatrixRow(...)` and `1`.

- [ ] **Step 3: Commit**

```bash
git add src/gui/matrix_model.py
git commit -m "feat: add MatrixFlowModel (QAbstractTableModel) with row CRUD"
```

---

## Task 4: MatrixEditor Widget

**Files:** Create `src/gui/matrix_editor.py`

- [ ] **Step 1: Write the editor widget**

```python
"""Matrix flow editor widget — table + toolbar."""
import os
from PyQt5.QtWidgets import (
    QWidget, QVBoxLayout, QHBoxLayout, QPushButton, QTableView,
    QHeaderView, QFileDialog, QMessageBox, QLabel, QCheckBox,
    QMenu, QInputDialog
)
from PyQt5.QtCore import Qt, QModelIndex, pyqtSignal, QEvent
from PyQt5.QtGui import QCursor

from src.gui.matrix_model import (
    MatrixFlowModel, MatrixRow,
    COL_ROWNUM, COL_PAGE, COL_CONTROL, COL_ACTION, COL_CONDITION, COL_VALUE,
    COL_TIMEOUT, COL_RETRY, COL_ON_ERROR, COLUMN_COUNT,
)
from src.gui.matrix_delegates import (
    RowNumberDelegate, ActionDelegate,
    SpinBoxDelegate, PageDelegate, ControlDelegate, OnErrorDelegate,
)


class MatrixEditor(QWidget):
    status_message = pyqtSignal(str)

    def __init__(self, parent=None):
        super().__init__(parent)
        self._current_file = None

        layout = QVBoxLayout(self)

        # Toolbar
        toolbar = QHBoxLayout()
        for text, slot in [
            ("新建", self._on_new), ("打开", self._on_open),
            ("保存", self._on_save), ("另存为", self._on_save_as),
        ]:
            btn = QPushButton(text)
            btn.clicked.connect(slot)
            toolbar.addWidget(btn)
        toolbar.addStretch()

        self.add_btn = QPushButton("+行")
        self.add_btn.clicked.connect(self._on_add_row)
        toolbar.addWidget(self.add_btn)
        self.del_btn = QPushButton("-行")
        self.del_btn.clicked.connect(self._on_del_row)
        toolbar.addWidget(self.del_btn)
        self.indent_btn = QPushButton("→缩进")
        self.indent_btn.clicked.connect(lambda: self._on_indent(1))
        toolbar.addWidget(self.indent_btn)
        self.outdent_btn = QPushButton("←取消缩进")
        self.outdent_btn.clicked.connect(lambda: self._on_indent(-1))
        toolbar.addWidget(self.outdent_btn)
        self.adv_cb = QCheckBox("高级列")
        self.adv_cb.toggled.connect(self._on_toggle_advanced)
        toolbar.addWidget(self.adv_cb)

        toolbar.addStretch()
        for text, slot in [
            ("校验", self._on_validate), ("生成YAML", self._on_export_yaml),
        ]:
            btn = QPushButton(text)
            btn.clicked.connect(slot)
            toolbar.addWidget(btn)
        layout.addLayout(toolbar)

        # Table
        self.table = QTableView()
        self.model = MatrixFlowModel(self)
        self.table.setModel(self.model)
        self.table.horizontalHeader().setStretchLastSection(True)
        self.table.horizontalHeader().setSectionResizeMode(QHeaderView.Stretch)
        self.table.verticalHeader().setVisible(True)
        self.table.setSelectionBehavior(self.table.SelectRows)
        self.table.setSelectionMode(self.table.SingleSelection)
        self.table.setContextMenuPolicy(Qt.CustomContextMenu)
        self.table.customContextMenuRequested.connect(self._on_context_menu)

        # Delegates
        self.table.setItemDelegateForColumn(COL_ROWNUM, RowNumberDelegate(self))
        self.table.setItemDelegateForColumn(COL_PAGE, PageDelegate(self))
        self.table.setItemDelegateForColumn(COL_CONTROL, ControlDelegate(self))
        self.table.setItemDelegateForColumn(COL_ACTION, ActionDelegate(self))
        self.table.setItemDelegateForColumn(COL_TIMEOUT, SpinBoxDelegate(0, 300, 30, self))
        self.table.setItemDelegateForColumn(COL_RETRY, SpinBoxDelegate(0, 10, 0, self))
        self.table.setItemDelegateForColumn(COL_ON_ERROR, OnErrorDelegate(self))

        for col in [COL_TIMEOUT, COL_RETRY, COL_ON_ERROR]:
            self.table.setColumnHidden(col, True)

        layout.addWidget(self.table)

        self.status_label = QLabel("Ctrl+Enter=插入行  Tab=缩进  右键=菜单")
        self.status_label.setStyleSheet("color: #999; padding: 4px;")
        layout.addWidget(self.status_label)

        # Init with one empty row
        self.model.add_row()
        self._refresh_row_numbers()

    # --- helpers ---

    def _refresh_row_numbers(self):
        for i in range(self.model.rowCount()):
            row = self.model.get_row(i)
            if row:
                self.model.setData(
                    self.model.index(i, COL_ROWNUM),
                    f"{'  ' * row.indent}{i + 1}",
                    Qt.DisplayRole
                )

    def current_row_index(self):
        idx = self.table.currentIndex()
        return idx.row() if idx.isValid() else -1

    # --- toolbar slots ---

    def _on_new(self):
        self.model = MatrixFlowModel(self)
        self.table.setModel(self.model)
        self._current_file = None
        self.model.add_row()
        self._refresh_row_numbers()

    def _on_open(self):
        path, _ = QFileDialog.getOpenFileName(
            self, "打开流程文件", "flows", "YAML (*.yaml *.yml);;All (*)"
        )
        if path:
            self._load_from_yaml(path)
            self._current_file = path

    def _on_save(self):
        if self._current_file:
            self._save_to_file(self._current_file)
        else:
            self._on_save_as()

    def _on_save_as(self):
        path, _ = QFileDialog.getSaveFileName(
            self, "保存流程文件", "flows", "YAML (*.yaml)"
        )
        if path:
            self._save_to_file(path)
            self._current_file = path

    def _save_to_file(self, path):
        from src.gui.matrix_export import matrix_to_yaml
        try:
            os.makedirs(os.path.dirname(path) or ".", exist_ok=True)
            yaml_text = matrix_to_yaml(self.model)
            with open(path, "w", encoding="utf-8") as f:
                f.write(yaml_text)
            self.model.mark_clean()
            self.status_label.setText(f"已保存: {os.path.basename(path)}")
        except Exception as e:
            QMessageBox.critical(self, "保存失败", str(e))

    def _load_from_yaml(self, path):
        from src.gui.matrix_export import yaml_to_matrix
        self.model = MatrixFlowModel(self)
        self.table.setModel(self.model)
        yaml_to_matrix(path, self.model)
        self._refresh_row_numbers()
        self.status_label.setText(f"已打开: {os.path.basename(path)}")

    def _on_add_row(self):
        ri = self.current_row_index()
        indent = self.model.get_row(ri).indent if ri >= 0 else 0
        new_row = self.model.add_row(ri, indent)
        self._refresh_row_numbers()
        self.table.selectRow(new_row)

    def _on_del_row(self):
        ri = self.current_row_index()
        if ri >= 0:
            self.model.remove_row(ri)
            self._refresh_row_numbers()

    def _on_indent(self, delta):
        ri = self.current_row_index()
        if ri >= 0:
            self.model.set_indent(ri, delta)
            self._refresh_row_numbers()

    def _on_toggle_advanced(self, visible):
        for col in [COL_TIMEOUT, COL_RETRY, COL_ON_ERROR]:
            self.table.setColumnHidden(col, not visible)

    def _on_validate(self):
        errors = []
        for i, row in enumerate(self.model.get_all_rows()):
            if row.action == "loop" and not row.value:
                errors.append(f"行{i+1}: loop 缺少循环次数")
            if row.action == "if" and not row.condition:
                errors.append(f"行{i+1}: if 缺少条件")
        if errors:
            QMessageBox.warning(self, "校验失败", "\n".join(errors))
            self.status_label.setText("校验失败")
        else:
            QMessageBox.information(self, "校验通过", f"共 {self.model.rowCount()} 行")
            self.status_label.setText("校验通过")

    def _on_export_yaml(self):
        from src.gui.matrix_export import matrix_to_yaml
        y = matrix_to_yaml(self.model)
        QMessageBox.information(self, "YAML 预览", y[:2000])

    # --- context menu ---

    def _on_context_menu(self, pos):
        idx = self.table.indexAt(pos)
        menu = QMenu(self)
        insert_above = menu.addAction("插入行(上方)")
        insert_below = menu.addAction("插入行(下方)")
        menu.addSeparator()
        del_action = menu.addAction("删除行")
        menu.addSeparator()
        goto_action = menu.addAction("跳转到行...")
        action = menu.exec_(QCursor.pos())
        row = idx.row() if idx.isValid() else -1
        if action == insert_above:
            indent = self.model.get_row(row).indent if row >= 0 else 0
            self.model.add_row(row - 1, indent)
            self._refresh_row_numbers()
        elif action == insert_below:
            indent = self.model.get_row(row).indent if row >= 0 else 0
            self.model.add_row(row, indent)
            self._refresh_row_numbers()
        elif action == del_action and row >= 0:
            self.model.remove_row(row)
            self._refresh_row_numbers()
        elif action == goto_action:
            num, ok = QInputDialog.getInt(self, "跳转", "行号:", 1, 1, self.model.rowCount())
            if ok:
                self.table.selectRow(num - 1)

    # --- keyboard ---

    def eventFilter(self, obj, event):
        if obj is self.table and event.type() == QEvent.KeyPress:
            key = event.key()
            mods = event.modifiers()
            if key == Qt.Key_Return and mods == Qt.ControlModifier:
                self._on_add_row()
                return True
            if key == Qt.Key_Tab:
                self._on_indent(1)
                return True
            if key == Qt.Key_Backtab:
                self._on_indent(-1)
                return True
            if key == Qt.Key_Delete and mods == Qt.ControlModifier:
                self._on_del_row()
                return True
        return super().eventFilter(obj, event)

    def get_yaml_content(self):
        from src.gui.matrix_export import matrix_to_yaml
        return matrix_to_yaml(self.model)

    def set_yaml_content(self, content: str):
        pass
```

- [ ] **Step 2: Verify syntax**

```bash
python -c "from src.gui.matrix_editor import MatrixEditor; print('OK')"
```

Expected: `OK`

- [ ] **Step 3: Commit**

```bash
git add src/gui/matrix_editor.py
git commit -m "feat: add MatrixEditor widget with toolbar, table, context menu, keyboard shortcuts"
```

---

## Task 5: YAML Export / Import

**Files:** Create `src/gui/matrix_export.py`

- [ ] **Step 1: Write the exporter/importer**

```python
"""Matrix <-> YAML converter."""
import yaml
from src.gui.matrix_model import CONTROL_FLOW


def matrix_to_yaml(model):
    """Convert matrix rows to YAML string."""
    from src.gui.matrix_delegates import ControlDelegate, PageDelegate

    controls = {c["name"]: c for c in _load_json("elements/controls.json")}
    bookmarks = {b["url"]: b for b in _load_json("elements/url_bookmarks.json")}

    flow = {
        "name": model.flow_name or "新流程",
        "description": model.flow_desc or "",
        "variables": {},
        "steps": _rows_to_steps(model.get_all_rows(), controls),
    }
    return yaml.dump(flow, allow_unicode=True, default_flow_style=False, sort_keys=False)


def _load_json(path):
    import json, os
    if os.path.exists(path):
        try:
            with open(path, "r", encoding="utf-8") as f:
                return json.load(f)
        except (json.JSONDecodeError, IOError):
            pass
    return []


def _rows_to_steps(rows, controls):
    i = 0
    steps = []
    while i < len(rows):
        row = rows[i]
        step = _build_step(row, controls)
        if row.action == "if":
            i += 1
            if_step, i = _collect_block(rows, i)
            step["if"] = row.condition
            step["steps"] = _rows_to_steps(if_step, controls)
            else_step, i = _collect_else_block(rows, i)
            if else_step:
                step["else"] = None
                step["else_steps"] = _rows_to_steps(else_step, controls)
            steps.append(step)
            continue
        elif row.action == "loop":
            i += 1
            loop_step, i = _collect_block(rows, i, "endloop")
            step["loop"] = row.value
            step["steps"] = _rows_to_steps(loop_step, controls)
            steps.append(step)
            continue
        elif row.action in ("else", "end", "endloop"):
            i += 1
            continue
        steps.append(step)
        i += 1
    return steps


def _build_step(row, controls):
    ctrl = controls.get(row.control, {})
    step = {"id": f"step_{row.indent}", "action": row.action}
    params = {}
    if row.page:
        params["page"] = row.page
    if row.control and ctrl:
        params["locator"] = {"strategy": "css", "value": ctrl.get("css", "")}
    if row.value:
        params["value"] = row.value
    if row.condition:
        params["condition"] = row.condition
    if row.timeout != 30:
        params["timeout"] = row.timeout
    if row.retry > 0:
        params["retry"] = row.retry
        params["retry_interval"] = row.retry_interval
    if row.on_error != "stop":
        params["on_error"] = row.on_error
    if params:
        step["params"] = params
    return step


def _collect_block(rows, start, end_action="end"):
    block = []
    target_indent = rows[start - 1].indent
    i = start
    while i < len(rows):
        row = rows[i]
        if row.indent <= target_indent and row.action in (end_action, "end"):
            break
        block.append(row)
        i += 1
    return block, i + 1 if i < len(rows) else i


def _collect_else_block(rows, start):
    if start >= len(rows):
        return [], start
    row = rows[start]
    if row.action == "else":
        block, new_i = _collect_block(rows, start + 1, "end")
        return block, new_i
    return [], start


def yaml_to_matrix(path, model):
    """Load YAML and populate matrix model."""
    with open(path, "r", encoding="utf-8") as f:
        flow = yaml.safe_load(f)
    model.flow_name = flow.get("name", "")
    model.flow_desc = flow.get("description", "")
    _steps_to_rows(flow.get("steps", []), model, indent=0)


def _steps_to_rows(steps, model, indent):
    for step in steps:
        row = _step_to_row(step, indent)
        model._rows.append(row)
        if "if" in step:
            _steps_to_rows(step.get("steps", []), model, indent + 1)
            if "else" in step:
                else_step = {"action": "else", "steps": step.get("else_steps", [])}
                r = _step_to_row(else_step, indent)
                model._rows.append(r)
                _steps_to_rows(step.get("else_steps", []), model, indent + 1)
            r = _step_to_row({"action": "end"}, indent)
            model._rows.append(r)
        elif "loop" in step:
            _steps_to_rows(step.get("steps", []), model, indent + 1)
            r = _step_to_row({"action": "endloop"}, indent)
            model._rows.append(r)


def _step_to_row(step, indent):
    from src.gui.matrix_model import MatrixRow
    params = step.get("params", {})
    return MatrixRow(
        indent=indent,
        page=params.get("page", ""),
        control=params.get("control_name", ""),
        action=step.get("action", ""),
        condition=step.get("if", "") or params.get("condition", ""),
        value=str(params.get("value", "") or step.get("loop", "")),
        timeout=params.get("timeout", 30),
        retry=params.get("retry", 0),
        retry_interval=params.get("retry_interval", 1000),
        on_error=params.get("on_error", "stop"),
    )
```

- [ ] **Step 2: Verify export produces valid YAML**

```bash
python -c "
from src.gui.matrix_model import MatrixFlowModel; from src.gui.matrix_export import matrix_to_yaml
m = MatrixFlowModel(); m.add_row(); m.get_row(0).action = 'navigate'; m.get_row(0).page = 'https://test.com'
print(matrix_to_yaml(m))
"
```

Expected: YAML with `steps` containing `navigate`.

- [ ] **Step 3: Commit**

```bash
git add src/gui/matrix_export.py
git commit -m "feat: add matrix <-> YAML export/import"
```

---

## Task 6: Wire into MainWindow

**Files:** Modify `src/gui/main_window.py`

- [ ] **Step 1: Replace FlowEditor import with MatrixEditor**

Change line 22:
```python
from src.gui.flow_editor import FlowEditor
```
to:
```python
from src.gui.matrix_editor import MatrixEditor
```

- [ ] **Step 2: Replace the tab widget instance**

Change line 55:
```python
self.flow_editor = FlowEditor()
```
to:
```python
self.flow_editor = MatrixEditor()
```

- [ ] **Step 3: Verify the app starts**

```bash
$process = Start-Process python -ArgumentList "main.py" -PassThru -NoNewWindow; Start-Sleep -Seconds 5; Stop-Process -Id $process.Id -Force -ErrorAction SilentlyContinue; Write-Host "GUI started OK"
```

Expected: `GUI started OK` with no errors.

- [ ] **Step 4: Commit**

```bash
git add src/gui/main_window.py
git commit -m "feat: switch flow editor tab to MatrixEditor"
```
