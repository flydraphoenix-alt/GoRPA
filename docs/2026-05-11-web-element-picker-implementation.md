# Web 元素拾取器 - 实现计划

**日期**：2026-05-11  
**设计文档**：[2026-05-11-web-element-picker-design.md](../specs/2026-05-11-web-element-picker-design.md)  
**目标**：在 GUI 中嵌入 Chromium，支持实时悬停检测、自定义标签、表格定位、循环模式检测

---

## 文件结构与职责

### 新增文件

| 文件路径 | 职责 | 依赖 |
|---------|------|------|
| `src/gui/web_view_bridge.py` | QWebEngineView 管理、JS 注入、页面控制 | PyQt5, PyQtWebEngine |
| `src/locator/element_inspector.py` | 元素属性提取、格式清理、表格检测 | 现有 PageScanner |
| `src/locator/table_locator.py` | 表格识别、行列定位、单元格查询 | ElementInspector |
| `src/locator/element_label_manager.py` | 标签存储、多页面管理、持久化 | 无 |
| `src/flow/flow_generator_auto.py` | 操作序列记录、循环模式检测、步骤生成 | TableLocator |
| `src/flow/table_iterator.py` | 运行时表格行迭代、下一行选择 | 无 |
| `src/gui/element_picker_web.py` | GUI 整合、信息面板、交互逻辑 | 上述所有模块 |
| `elements/labels.json` | 标签存储文件（初始为空 `{}`) | — |

### 修改文件

| 文件路径 | 改动 |
|---------|------|
| `requirements.txt` | 新增 `PyQtWebEngine>=5.15.0` |
| `src/gui/main_window.py` | 将 ElementPicker 替换为 ElementPickerWeb（可选保留 ElementPicker 作为备选） |
| `src/core/flow_engine.py` | 集成 TableIterator，支持 loop 步骤执行 |

---

## 实现步骤

### 阶段 1：基础模块（第 1-10 步）

#### 步骤 1：更新 requirements.txt
- 添加 `PyQtWebEngine>=5.15.0`
- **验证**：运行 `pip list | grep PyQtWebEngine` 确认版本

#### 步骤 2：创建 ElementInspector（继承 PageScanner）
- **文件**：`src/locator/element_inspector.py`
- **职责**：
  - 继承现有 PageScanner 或创建新类
  - 添加 `clean_text(text: str) -> str` 方法：清理空白、换行
  - 实现 `get_element_info(selector: str) -> dict`
  - 实现 `is_table_element(element: dict) -> bool`
- **测试**：
  - 单元测试：测试文本清理逻辑（合并空白、去除换行符）
  - 验证命令：`python -m pytest tests/test_element_inspector.py -v`

#### 步骤 3：创建 TableLocator
- **文件**：`src/locator/table_locator.py`
- **职责**：
  - 实现 `detect_tables() -> list[dict]`：扫描 `<table>` 和 div-based
  - 实现 `get_table_info(selector: str) -> dict`
  - 实现 `find_row_by_content(table_selector, search_text, col_index) -> dict`
  - 实现 `get_cell_selector(table_selector, row_num, col_num) -> str`
- **依赖**：ElementInspector
- **测试**：
  - 单元测试：用 HTML fixture（`tests/fixtures/sample_table.html`）测试
  - 验证命令：`python -m pytest tests/test_table_locator.py -v`

#### 步骤 4：创建 ElementLabelManager
- **文件**：`src/locator/element_label_manager.py`
- **职责**：
  - 实现 `add_label(selector, label_name, page_url, page_title)`
  - 实现 `get_label_by_selector(selector, page_url)`
  - 实现 `list_labels_by_page(page_url) -> list[dict]`
  - JSON 持久化：`elements/labels.json`
- **测试**：
  - 单元测试：增删查、持久化、多页面隔离
  - 验证命令：`python -m pytest tests/test_element_label_manager.py -v`

#### 步骤 5：创建 WebViewBridge（基础版）
- **文件**：`src/gui/web_view_bridge.py`
- **职责**：
  - 实现 `__init__(parent=None)` 初始化 QWebEngineView
  - 实现 `load_url(url: str)`
  - 实现 `get_current_url() -> str`
  - 实现 `get_current_title() -> str`
  - 实现 `get_page_context() -> dict`
  - 实现 `close()`
- **JS 注入**：暂不实现悬停监听（步骤 8）
- **测试**：手动测试（启动 GUI）
  - 验证：打开 Google，检查 URL 和标题是否正确

#### 步骤 6：创建 TableIterator
- **文件**：`src/flow/table_iterator.py`
- **职责**：
  - 实现 `init_table_iteration(table_selector: str)`
  - 实现 `get_next_row_selector(current_row_num) -> str | None`
  - 实现 `has_more_rows() -> bool`
  - 实现 `reset_iteration()`
- **依赖**：TableLocator、WebViewBridge（通过 DI 注入）
- **测试**：单元测试，结合 HTML fixture

#### 步骤 7：创建 FlowGeneratorAuto（循环检测版）
- **文件**：`src/flow/flow_generator_auto.py`
- **职责**：
  - 实现 `record_click(element_info, page_url, page_title)`
  - 实现 `detect_loop_pattern() -> dict | None`
  - 实现 `generate_steps() -> list[dict]`
  - 循环检测逻辑：若返回相同 table selector 和 URL，标记为 `table_row_loop`
- **依赖**：TableLocator
- **测试**：
  - 单元测试：序列记录、循环检测、步骤生成
  - 验证命令：`python -m pytest tests/test_flow_generator_auto.py -v`

#### 步骤 8：集成 JS 悬停监听到 WebViewBridge
- **文件**：`src/gui/web_view_bridge.py`（修改步骤 5 的版本）
- **职责**：
  - 添加 `set_hover_listener(callback: callable)` 方法
  - 注入 JS，监听 `mouseover` 事件
  - 获取元素选择器、属性、位置
  - 通过 `QtCore.pyqtSignal` 或回调将信息推送给 Python
- **测试**：手动测试
  - 打开网页，移动鼠标，检查控制台输出

#### 步骤 9：添加 highlight_element 和 execute_script 到 WebViewBridge
- **职责**：
  - 实现 `highlight_element(selector, color='blue')`
  - 实现 `execute_script(code) -> Any`
- **测试**：手动测试
  - 打开网页，高亮某个元素，验证网页上出现边框

#### 步骤 10：创建 ElementPickerWeb（基础布局版）
- **文件**：`src/gui/element_picker_web.py`
- **职责**：
  - 实现 `__init__()` 布局：QWebEngineView（70%）+ 信息面板（30%）
  - 实现 `_on_open_page()` 打开页面按钮
  - 实现 `_on_close_browser()` 关闭按钮
  - 实现 `_update_info_panel(element_info)` 显示选中元素信息
  - 集成 WebViewBridge、ElementInspector、ElementLabelManager
- **UI 组件**：
  - QLineEdit：URL 输入框
  - QPushButton：打开、关闭、扫描元素、清空
  - QWebEngineView：网页显示
  - QTextEdit 或 QTableWidget：元素信息显示
  - QLineEdit + QPushButton：标签输入和保存
- **测试**：手动测试
  - 启动 GUI，打开 Google，移动鼠标，检查信息面板

---

### 阶段 2：完整交互（第 11-15 步）

#### 步骤 11：实现实时悬停反馈
- **文件**：`src/gui/element_picker_web.py`（修改）
- **职责**：
  - 连接 WebViewBridge 的悬停回调到 `_on_element_hover()`
  - 调用 ElementInspector.get_element_info()
  - 更新右侧信息面板
  - 调用 WebViewBridge.highlight_element() 绘制高亮框
- **测试**：手动测试
  - 打开网页，移动鼠标，验证信息面板和高亮框实时更新

#### 步骤 12：实现标签保存和查询功能
- **文件**：`src/gui/element_picker_web.py`（修改）
- **职责**：
  - "保存标签到此页"按钮 → 调用 ElementLabelManager.add_label()
  - "页面标签"标签页 → 调用 ElementLabelManager.list_labels_by_page()
  - 右侧面板显示已标记的控件列表
- **测试**：手动测试
  - 打开页面，标记若干元素，关闭重启，检查标签是否持久化

#### 步骤 13：实现自动流程生成模式
- **文件**：`src/gui/element_picker_web.py`（修改）
- **职责**：
  - 添加"自动流程"切换按钮
  - 打开自动流程模式后，每次点击元素时调用 FlowGeneratorAuto.record_click()
  - "生成流程"按钮 → 调用 FlowGeneratorAuto.detect_loop_pattern() 和 generate_steps()
  - 显示生成的流程步骤列表
- **测试**：手动测试
  - 打开页面，按顺序点击多个元素，生成流程，检查步骤是否正确

#### 步骤 14：集成循环检测到流程编辑器（可选预览）
- **文件**：`src/gui/flow_editor.py`（修改）或新增预览窗口
- **职责**：
  - 在流程编辑器中显示自动生成的 Loop 步骤
  - 用户可手动编辑 Loop 的 `body` 和 `next_row_strategy`
- **测试**：手动测试
  - 打开流程编辑器，显示包含 Loop 步骤的流程

#### 步骤 15：集成 TableIterator 到 FlowEngine（运行时支持）
- **文件**：`src/core/flow_engine.py`（修改）
- **职责**：
  - 在 `run_flow()` 中识别 Loop 步骤
  - 调用 TableIterator.init_table_iteration()
  - 循环执行 body 步骤，检查 has_more_rows()
  - 自动跳转到下一行
- **测试**：
  - 单元测试：模拟表格循环执行
  - 手动测试：在 GUI 中执行包含 Loop 的流程

---

### 阶段 3：测试与优化（第 16-20 步）

#### 步骤 16：编写集成测试
- **文件**：`tests/test_web_element_picker_integration.py`
- **测试场景**：
  - 打开页面 → 悬停元素 → 标记标签 → 生成流程
  - 多页面标签管理
  - 表格循环检测和执行
- **验证命令**：`python -m pytest tests/test_web_element_picker_integration.py -v`

#### 步骤 17：处理错误和边界情况
- **修改文件**：各模块
- **场景**：
  - 页面加载失败 → 显示错误提示
  - JS 被禁用 → 提供手动扫描
  - 表格无更多行 → 循环停止
  - 选择器生成失败 → 提示用户
- **验证**：手动测试，运行集成测试

#### 步骤 18：性能优化
- **关注点**：
  - 悬停响应延迟（目标 ≤100ms）
  - 属性面板更新速度（≤50ms）
  - 标签查询速度（≤10ms）
- **测试**：使用 `timeit` 或 profiler

#### 步骤 19：更新 GUI 主窗口集成 ElementPickerWeb
- **文件**：`src/gui/main_window.py`（修改）
- **职责**：
  - 将"元素拾取"选项卡替换为 ElementPickerWeb
  - 或同时支持旧 ElementPicker 和新 ElementPickerWeb（用户可切换）
- **测试**：启动 GUI，验证导航和切换

#### 步骤 20：文档和提交
- **文件**：
  - 更新 `README.md` 或创建 `FEATURES.md` 文档
  - 添加使用说明和截图
- **提交**：
  - 按功能提交：`git add` 各模块，逐次 commit
  - commit message 示例：
    - `feat: Add WebViewBridge for embedded Chromium`
    - `feat: Add ElementLabelManager with multi-page support`
    - `feat: Add TableLocator and table row loop detection`
    - `feat: Integrate ElementPickerWeb into GUI`

---

## 测试策略

### 单元测试
- **ElementInspector**：文本清理、元素信息提取
- **TableLocator**：表格检测、行定位、选择器生成
- **ElementLabelManager**：增删查、持久化、多页面隔离
- **FlowGeneratorAuto**：序列记录、循环检测
- **TableIterator**：行迭代、停止条件

### 集成测试
- 从 WebViewBridge 加载页面 → ElementInspector 提取信息 → 显示到 GUI
- 用户点击 → 记录到 FlowGeneratorAuto → 检测循环 → 生成步骤
- FlowEngine 执行 Loop 步骤 → TableIterator 自动迭代行

### 手动测试（GUI）
- 打开 Google、GitHub、Amazon 等复杂页面
- 验证悬停检测和高亮
- 验证标签保存和持久化
- 验证自动流程生成
- 验证表格循环执行

---

## 依赖版本

- PyQt5 >= 5.15.0
- PyQtWebEngine >= 5.15.0
- Playwright >= 1.40.0（保留用于流程执行）

---

## 风险与缓解

| 风险 | 缓解措施 |
|------|--------|
| QWebEngineView 性能 | 用 profiler 测试；必要时限制 hover 事件频率 |
| 选择器生成不稳定 | 生成多个选择器（XPath + CSS）；用户可手动调整 |
| 多页面标签冲突 | 用 page_url 作为主键，避免跨页面混淆 |
| 循环检测误判 | 加入用户确认步骤；提供手动编辑 Loop 的能力 |

---

## 提交清单

- [ ] 步骤 1-5：基础模块已创建并通过单元测试
- [ ] 步骤 6-10：完整的 WebViewBridge 和基础 ElementPickerWeb
- [ ] 步骤 11-15：实时交互和循环检测完整
- [ ] 步骤 16-19：集成测试通过，GUI 集成完成
- [ ] 步骤 20：文档完善，所有代码已 commit

