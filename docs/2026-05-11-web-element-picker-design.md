# Web 元素拾取器 - 嵌入式网页检查与标签管理设计

**日期**：2026-05-11  
**作者**：GitHub Copilot  
**状态**：待审批

---

## 1. 概述

### 问题陈述
当前 RPA 流程编辑器中，用户选择网页控件时，需在独立的 Playwright 浏览器窗口和 GUI 之间切换。用户对着网页很难直观地选择和识别目标控件，尤其是当页面有大量相似元素时。

### 解决方案
将 Chromium 浏览器嵌入 GUI（使用 PyQt5 QWebEngineView），实现：
1. **实时网页渲染**：GUI 内显示网页，用户无需切换窗口
2. **悬停检测**：鼠标移动时，实时显示当前控件的属性和高亮框
3. **自定义标签**：为常用控件添加易记的标签名，便于流程引用和元素库管理
4. **格式化清理**：扫描结果自动清理文本和属性中的多余空白和换行
5. **自动流程生成**：用户依次点击多个控件时，系统推断操作类型并初步生成流程步骤

---

## 2. 设计 - 架构

### 分层架构
```
┌─────────────────────────────────────────┐
│         ElementPickerWeb (PyQt5 GUI)    │  ← 用户交互层
│  - 网页窗口（QWebEngineView）70%       │
│  - 属性/标签面板 30%                    │
│  - 表格浮窗（可选）                     │
└────────────┬────────────────────────────┘
             │
        ┌────┴────┬──────────────┬──────────────┐
        ▼         ▼              ▼              ▼
   WebViewBridge ElementInspector ElementLabelManager FlowGeneratorAuto
   (网页控制)    (属性提取+表格)  (标签管理)        (流程生成)
        │         |
        │      TableLocator
        │      (表格定位)
        │
   QWebEngineView + JavaScript 桥接层
        │
        ▼
   ┌─────────────────────────────┐
   │  目标网页（Chromium 渲染）   │
   │  - Table 元素               │
   │  - DataGrid 结构            │
   └─────────────────────────────┘
```

### 核心模块职责

#### 2.1 WebViewBridge（新增）
- **职责**：管理 QWebEngineView、JavaScript 注入、页面控制，追踪当前页面信息
- **主要接口**：
  ```python
  load_url(url: str) -> None
  get_current_url() -> str  # 返回当前页面 URL
  get_current_title() -> str  # 返回当前页面标题
  get_page_context() -> dict  # 返回 {"url": ..., "title": ..., "timestamp": ...}
  set_hover_listener(callback: callable) -> None  # JS→Python 事件桥接
  highlight_element(selector: str, color: str = "blue") -> None
  execute_script(code: str) -> Any
  close() -> None
  ```
- **内部 JS 注入**：
  - 监听 `mouseover` 事件，捕获当前元素
  - 生成该元素的选择器（XPath/CSS）
  - 实时高亮边框
  - 通过 JavaScript 通道回调给 Python

#### 2.2 ElementInspector（改进现有 PageScanner）
- **职责**：获取元素详细属性，清理格式化字符，支持表格元素特殊处理
- **主要接口**：
  ```python
  get_element_info(selector: str) -> dict
      # 返回: {
      #   "tag": "input",
      #   "id": "search-box",
      #   "class": "form-control",
      #   "text": "Click here",  # 已清理
      #   "placeholder": "Search",  # 已清理
      #   "xpath": "//input[@id='search-box']",
      #   "css_selector": "input#search-box",
      #   "visible": True,
      #   "disabled": False,
      #   "type": "text",  # 若为 input
      #   "parent_table": {...}  # 若在表格内
      # }
  scan_all_elements() -> list[dict]  # 扫描整个页面
  find_table_cell(table_selector: str, row_text: str, col_index: int) -> dict
      # 在指定表格中按行文本内容和列号定位单元格
      # 返回该单元格的完整选择器和信息
  find_table_by_header(headers: list[str]) -> list[dict]
      # 按表头内容查找表格，返回所有匹配的表格信息
  ```
- **清理逻辑**：
  - 文本内容：`r"\s+"` → 单空格，`.strip()`
  - HTML 属性值（placeholder, title, aria-label 等）：同上
  - 移除 `\n`, `\r`, 制表符等非打印字符
- **表格特殊支持**：
  - 自动检测 `<table>` 和 div-based 表格结构
  - 提取表头信息（`<thead>` 或第一行）
  - 支持按行内容（正则或精确匹配）定位特定行
  - 生成行列坐标选择器：`//table[@id='...']//tr[N]//td[M]` 或精确内容路径
  - 返回表格上下文：表格 ID、表头名称、行号、列号、单元格内容

#### 2.3 ElementLabelManager（新增）
- **职责**：管理用户为控件添加的自定义标签，支持多页面查询和持久化
- **主要接口**：
  ```python
  add_label(selector: str, label_name: str, page_url: str, page_title: str = None) -> None
  get_label_by_selector(selector: str, page_url: str) -> str | None  # 查询特定页面
  get_selector_by_label(label_name: str, page_url: str = None) -> dict | None
      # 返回 {"selector": ..., "page_url": ..., "page_title": ...}
  delete_label(label_name: str, page_url: str = None) -> None
  list_all_labels() -> list[{"label": str, "selector": str, "page_url": str, "page_title": str}]
  list_labels_by_page(page_url: str) -> list[...]  # 查询特定页面的所有标签
  ```
- **存储格式**：JSON 文件 `elements/labels.json`，按页面组织
  ```json
  {
    "https://example.com": {
      "page_title": "Example Site",
      "labels": {
        "搜索框": {
          "selector": "input#search-box",
          "xpath": "//input[@id='search-box']",
          "created_at": "2026-05-11T10:00:00",
          "description": "主搜索输入框"  # 可选：用户备注
        },
        "搜索按钮": {
          "selector": "button#submit",
          "xpath": "//button[@id='submit']",
          "created_at": "2026-05-11T10:02:00"
        }
      }
    },
    "https://example.com/advanced-search": {
      "page_title": "Advanced Search",
      "labels": { ... }
    }
  }
  ```

#### 2.4 FlowGeneratorAuto（新增，可选）
- **职责**：根据用户点击序列推断操作类型，生成初步流程步骤；自动识别表格行循环模式
- **主要接口**：
  ```python
  record_click(element_info: dict, page_url: str, page_title: str = None) -> None
  record_action(action_type: str, element_info: dict, params: dict = None) -> None
      # 显式记录一个操作（fill/click/select/wait 等）
  detect_loop_pattern() -> dict | None
      # 检测是否存在循环模式
      # 返回 {"type": "table_row_loop", "table_selector": "...", "loop_start": 0, "loop_end": N}
      # 如果不是循环，返回 None
  generate_steps() -> list[dict]
      # 生成流程步骤，如检测到循环自动包装为 Loop 步骤
  clear_sequence() -> None
  get_page_transitions() -> list[str]
  ```
- **推断逻辑**：
  - `<input>` / `<textarea>` → "填充文本"步骤
  - `<button>` / `<a>` → "点击"步骤
  - `<select>` → "选择选项"步骤
  - **循环检测**（新增）：
    - 若多个操作后返回同一个 table（URL 和表格 selector 相同）
    - 系统推断为"表格行循环"模式
    - 自动生成 `{"type": "loop", "target": "table_rows", "body": [...]}`
- **生成的步骤格式**：
  ```python
  # 普通步骤
  {"type": "click", "selector": "...", "page_url": "...", "label": "..."}
  
  # 循环步骤（自动生成）
  {
    "type": "loop",
    "loop_type": "table_rows",  # 表示对表格行的循环
    "table_selector": "//table[@id='users']",
    "body": [  # 循环体内的步骤
      {"type": "click", "selector": "..."},
      {"type": "fill", "selector": "..."},
      {"type": "click", "selector": "submit_btn"}
    ],
    "next_row_strategy": "auto",  # 自动选择下一行
    "stop_condition": "no_more_rows"  # 停止条件
  }
  ```

#### 2.6 TableIterator（新增，辅助模块）
- **职责**：在流程执行时管理表格行迭代，支持动态行选择和循环控制
- **职责范围**：与 `flow_engine.py` 协作，在执行表格循环步骤时调用
- **主要接口**：
  ```python
  init_table_iteration(table_selector: str) -> None
      # 初始化迭代器，扫描表格行数
  get_next_row_selector(current_row_num: int = None) -> str | None
      # 获取下一行的选择器，若无更多行返回 None
  get_current_row_data() -> dict
      # 返回当前行的数据
  has_more_rows() -> bool
      # 检查是否还有未处理的行
  reset_iteration() -> None
      # 重置迭代器
  ```
- **与 FlowEngine 集成**：
  - 执行 `loop` 类型步骤时，FlowEngine 调用 TableIterator.init_table_iteration()
  - 循环体每次执行结束，检查 has_more_rows() 决定是否继续
  - 自动跳转到下一行（通过 navigate 或 click 第 N+1 行的第一个元素）

---

## 4. 表格循环执行流程
- **职责**：整合上述模块，提供统一的用户界面，支持多页面上下文
- **布局**：
  ```
  ┌──────────────────────────────────────────────────────────┐
  │ URL 输入框  [打开]  [关闭]  [自动流程: 开/关]  [清空]  │
  │ 当前页面: https://example.com | 页面标题: Example Site  │
  ├────────────────────────────────┬──────────────────────────┤
  │                                │  当前控件信息面板        │
  │                                │  ────────────────────    │
  │    QWebEngineView              │  [页面标签列表]         │
  │    (网页渲染 + 高亮框)          │  标签: [ 搜索框 ]        │
  │                                │  Tag: input              │
  │    (悬停显示边框和属性)          │  ID: search              │
  │                                │  Class: form-control    │
  │                                │  Text: [Clean text]     │
  │                                │  Placeholder: Search... │
  │                                │  XPath: [复制按钮]      │
  │                                │  CSS: [复制按钮]        │
  │                                │                         │
  │                                │  [+ 保存标签到此页]     │
  │                                │  [+ 添加到流程]         │
  │                                │  [手动扫描页面]         │
  └────────────────────────────────┴──────────────────────────┘
  ```
- **多页面管理**：
  - 顶部显示当前页面 URL 和标题，便于用户识别
  - 右侧标签面板可显示"当前页面标签"和"所有页面标签"两个标签页
  - 保存标签时自动记录当前页面信息
  - 流程生成时关联对应的页面上下文

#### 2.6 TableLocator（新增，辅助模块）
- **职责**：识别和定位网页上的表格，支持行列精确定位
- **主要接口**：
  ```python
  detect_tables() -> list[dict]  # 扫描页面所有表格，返回表格列表和基本信息
  get_table_info(table_selector: str) -> dict
      # 返回 {
      #   "selector": "//table[@id='users']",
      #   "headers": ["ID", "Name", "Email", "Action"],
      #   "row_count": 10,
      #   "rows": [{"cells": [...], "row_num": 1}, ...]
      # }
  find_row_by_content(table_selector: str, search_text: str, col_index: int = 0) -> dict
      # 在表格中按内容搜索行（可指定搜索的列）
      # 返回 {"row_num": N, "cells": [...], "xpath": "..."}
  get_cell_selector(table_selector: str, row_num: int, col_num: int) -> str
      # 生成表格内指定单元格的选择器（支持精确路径）
  get_cell_element(table_selector: str, row_num: int, col_num: int, target_tag: str = None) -> dict
      # 获取单元格内的特定元素（如按钮、链接），若有多个返回列表
      # 示例：获取第3行第4列（Action列）内的"编辑"按钮
  ```
- **表格识别逻辑**：
  - 支持标准 `<table>` 结构（`<thead>`, `<tbody>`, `<tr>`, `<td>`）
  - 支持 div-based 表格（class 包含 table、grid、data-table 等关键字）
  - 支持 `<tbody role="presentation">` 和 `role="grid"` 的现代表格框架
- **行定位策略**：
  - 精确匹配：单元格文本完全相等
  - 模糊匹配：包含关键字或正则表达式
  - 列号定位：支持按列位置或列标题名

---

## 3. 数据流

### 用户打开页面
```
用户输入 URL → 点击"打开" 
  → WebViewBridge.load_url()
  → QWebEngineView 加载并渲染
  → 注入悬停监听 JS
```

### 用户悬停网页元素
```
鼠标移入 → JS 检测 mouseover
  → 获取元素选择器、属性、位置
  → 通过 JS 桥接回调 Python
  → ElementInspector 整理属性信息（清理格式化字符）
  → WebViewBridge 绘制高亮框
  → ElementPickerWeb.info_panel 更新显示
```

### 用户添加标签
```
用户输入标签名 → 点击"保存标签到此页"
  → 获取当前页面 URL 和标题（来自 WebViewBridge.get_page_context()）
  → ElementLabelManager.add_label(selector, label_name, page_url, page_title)
  → 写入 elements/labels.json（按页面组织）
  → 右侧面板更新，显示该页面的所有标签
```

### 用户生成流程（自动模式）
```
打开"自动流程"模式 → 用户依次点击 N 个控件（可能跨越多个页面）
  → 每次点击时，FlowGeneratorAuto.record_click(
      element_info, page_url, page_title
    )
  → 用户点击"生成流程" → FlowGeneratorAuto.generate_steps()
  → 返回初步步骤列表（每个步骤包含 selector + page_url）
  → 用户在"流程编辑器"中审核、补充页面导航步骤、微调
```

---

## 4. 关键交互流程

### 流程 A：快速元素拾取
1. 用户输入 URL（如 https://www.google.com）
2. 点击"打开"按钮 → 网页加载到 QWebEngineView
3. 页面顶部实时显示当前页面 URL 和标题
4. 用户移动鼠标到网页内的任意控件
5. 右侧面板实时显示：标签、Tag、ID、Class、清理后的文本、选择器等
6. 网页上自动绘制高亮框标记当前控件
7. 用户可：
   - 点击"复制"复制选择器
   - 输入标签名并"保存标签到此页"（自动关联当前页面信息）
   - 查看右侧"页面标签"标签页中该页面的所有已标记控件
   - 点击"添加到流程"（手动方式）
8. 若用户跳转到另一个页面，顶部 URL 和标签列表自动更新

### 场景：表格行循环处理（新增）

```
用户在自动流程模式下依次操作：
1. 点击表格第 1 行的"编辑"按钮
   → 页面转到编辑页面
2. 填充表单字段
3. 点击"保存"按钮
   → 系统检测返回原表格页面（URL 和 table selector 相同）
   → 系统自动识别"循环模式"
4. 用户点击"生成流程"
   → FlowGeneratorAuto.detect_loop_pattern() → {"type": "table_row_loop", "table_selector": "..."}
   → 生成步骤：
      {
        "type": "loop",
        "loop_type": "table_rows",
        "table_selector": "//table[@id='data']",
        "body": [
          {"type": "click", "selector": "//tr[N]//button[text()='编辑']"},
          {"type": "fill", "selector": "#edit-form input", "text": "${ROW_DATA[0]}"},
          {"type": "click", "selector": "#save-btn"}
        ],
        "next_row_strategy": "auto",
        "stop_condition": "no_more_rows"
      }
5. 执行流程：
   - 第 1 次迭代：处理第 1 行
   - TableIterator.has_more_rows() → True
   - 第 2 次迭代：自动跳转到第 2 行
   - 继续处理...
   - 最后一行后，has_more_rows() → False，循环停止
```

### 用户生成流程（自动模式，支持表格循环）


---

## 5. 实现范围

### 第一阶段（核心功能，本次设计范围）
- [x] WebViewBridge：加载 URL、JS 悬停监听、高亮框
- [x] ElementInspector：属性提取与格式化清理
- [x] TableLocator：表格识别与行列定位
- [x] ElementLabelManager：标签保存和查询（支持多页面）
- [x] ElementPickerWeb：UI 整合与实时显示（多页面上下文）
- [ ] FlowGeneratorAuto：自动流程生成（可选，可后续迭代）

### 第二阶段（增强功能，后续迭代）
- 页面截图与标注
- 高级选择器生成（更稳定的 XPath）
- 标签分类和搜索
- 与现有"流程编辑器"更深度的集成

---

## 6. 错误处理与边界情况

| 场景 | 处理方式 |
|------|--------|
| 页面加载失败 | 显示错误提示，保持打开状态便于用户重试 |
| JavaScript 被禁用 | 降级：提供手动"扫描页面"按钮 |
| 选择器生成失败 | 显示"无法生成"，提供手动编辑选项 |
| 标签重复 | 提示用户标签已存在，询问是否覆盖 |
| 网页崩溃 | 尝试重新加载；若失败，提示用户 |
| 表格行不存在 | 提示"未找到匹配行"，显示当前表格内容便于用户调整搜索条件 |
| 表格结构无法识别 | 降级为普通元素选择；提示"此表格结构不标准，请手动定位" |
| 动态加载表格行 | 提示用户等待数据加载，或手动滚动/翻页后重新定位 |

---

## 7. 依赖与配置

### 新增依赖
```
PyQtWebEngine>=5.15.0
```

### 配置更新
- `requirements.txt` 添加 PyQtWebEngine
- 元素标签存储路径：`elements/labels.json`

---

## 8. 测试策略

### 单元测试
- ElementInspector 格式化清理逻辑
- ElementLabelManager 增删查
- FlowGeneratorAuto 步骤生成逻辑

### 集成测试
- WebViewBridge 加载和 JS 注入
- 悬停事件端到端流程
- 标签保存与流程生成的协作

### 手动测试场景
1. 打开 Google、GitHub、Amazon 等不同结构的页面
2. 验证悬停信息准确性
3. 验证格式化清理效果
4. 验证标签保存和查询
5. 验证自动流程生成的准确度

---

## 9. 性能考虑

| 指标 | 目标 |
|------|------|
| 页面加载时间 | ≤ 5 秒 |
| 悬停响应延迟 | ≤ 100 ms |
| 属性面板更新 | ≤ 50 ms |
| 标签查询 | ≤ 10 ms |

---

## 10. 后续工作

- 与现有 Playwright 浏览器控制的关系确认（是否替代或共存）
- 与"流程编辑器"的深度集成（从标签直接引用控件）
- 页面多版本管理（同一页面不同 URL 版本的选择器映射）

---

## 附录：文件清单

### 新增文件
- `src/gui/web_view_bridge.py` — WebViewBridge 类
- `src/locator/element_inspector.py` — ElementInspector 类（扩展 PageScanner）
- `src/locator/table_locator.py` — TableLocator 类（新增表格定位）
- `src/locator/element_label_manager.py` — ElementLabelManager 类
- `src/flow/flow_generator_auto.py` — FlowGeneratorAuto 类
- `src/gui/element_picker_web.py` — ElementPickerWeb 改进版
- `src/gui/table_picker_widget.py` — TablePickerWidget（表格定位辅助 UI，可选）

### 修改文件
- `src/gui/element_picker.py` — 逐步迁移到 ElementPickerWeb
- `requirements.txt` — 新增 PyQtWebEngine 依赖
- `src/gui/main_window.py` — 更新导入和引用

### 配置文件
- `elements/labels.json` — 标签存储（初始为空）

---

**设计文档审批状态**：待用户审核
