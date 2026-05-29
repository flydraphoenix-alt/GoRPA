// gorpa frontend app.js
'use strict';

// ── Tab navigation ──────────────────────────────────────────────
document.querySelectorAll('.nav-btn').forEach(btn => {
  btn.addEventListener('click', () => {
    document.querySelectorAll('.nav-btn').forEach(b => b.classList.remove('active'));
    document.querySelectorAll('.view').forEach(v => v.classList.remove('active'));
    btn.classList.add('active');
    document.getElementById('view-' + btn.dataset.view).classList.add('active');
  });
});

// ── Run Monitor ─────────────────────────────────────────────────
let stepRowMap = {};
let stepIndex = 0;
let flowRunning = false;

const stepTbody = document.getElementById('step-tbody');
const logOutput = document.getElementById('log-output');
const varsOutput = document.getElementById('vars-output');
const progressBar = document.getElementById('progress-bar');

window.runtime.EventsOn('rpa:step_logged', entry => {
  appendLog(entry);
  updateStepTable(entry);
});

window.runtime.EventsOn('rpa:flow_finished', result => {
  flowRunning = false;
  progressBar.style.display = 'none';
  document.getElementById('btn-start').disabled = false;
  document.getElementById('btn-pause').disabled = true;
  document.getElementById('btn-stop').disabled = true;
  const status = document.getElementById('status-text');
  if (result.success) {
    status.textContent = '执行完成 ✓';
    status.style.color = '#a6e3a1';
    appendLog({ action: '流程结束', status: 'success', detail: '执行成功' });
  } else {
    status.textContent = '执行失败 ✗';
    status.style.color = '#f38ba8';
    appendLog({ action: '流程结束', status: 'failed', detail: result.error });
  }
});

function appendLog(entry) {
  const ts = new Date().toLocaleTimeString();
  const icon = entry.status === 'success' ? '✅' : entry.status === 'failed' ? '❌' : entry.status === 'running' ? '▶' : '';
  const cls = entry.status === 'success' ? 'log-success' : entry.status === 'failed' ? 'log-failed' : '';
  const line = `[${ts}] ${icon} ${entry.action || ''} ${entry.detail || ''}`;
  logOutput.textContent += line + '\n';
  logOutput.scrollTop = logOutput.scrollHeight;
}

function updateStepTable(entry) {
  let row;
  if (stepRowMap[entry.step_id]) {
    row = stepTbody.children[stepRowMap[entry.step_id]];
  } else {
    stepRowMap[entry.step_id] = stepTbody.children.length;
    row = document.createElement('tr');
    stepTbody.appendChild(row);
  }

  const statusCls = entry.status === 'success' ? 'status-success' : entry.status === 'failed' ? 'status-failed' : 'status-running';
  row.innerHTML = `
    <td>${Object.keys(stepRowMap).length}</td>
    <td>${entry.step_id || ''}</td>
    <td>${entry.action || ''}</td>
    <td class="${statusCls}">${entry.status === 'running' ? '执行中' : entry.status === 'success' ? '成功' : entry.status === 'failed' ? '失败' : entry.status}</td>
    <td>${entry.detail || ''}</td>
  `;
}

// Flow file selection
let currentFlowPath = null;
document.getElementById('btn-select-flow').addEventListener('click', async () => {
  // Use a simple prompt for now (Wails dialogs need explicit import)
  const path = prompt('请输入流程 YAML 文件路径:');
  if (path) {
    currentFlowPath = path;
    const name = path.split(/[/\\]/).pop();
    document.getElementById('flow-name').textContent = name;
    document.getElementById('btn-start').disabled = false;
  }
});

document.getElementById('btn-start').addEventListener('click', () => {
  if (!currentFlowPath) return;
  flowRunning = true;
  stepRowMap = {};
  stepTbody.innerHTML = '';
  progressBar.style.display = 'block';
  document.getElementById('btn-start').disabled = true;
  document.getElementById('btn-pause').disabled = false;
  document.getElementById('btn-stop').disabled = false;
  document.getElementById('status-text').textContent = '执行中...';
  document.getElementById('status-text').style.color = '#f9e2af';
  window.go.main.App.RunFlow(currentFlowPath);
});

document.getElementById('btn-pause').addEventListener('click', () => {
  window.go.main.App.PauseFlow();
  document.getElementById('status-text').textContent = '已暂停';
  document.getElementById('status-text').style.color = '#f9e2af';
});

document.getElementById('btn-stop').addEventListener('click', () => {
  window.go.main.App.StopFlow();
  document.getElementById('status-text').textContent = '正在停止...';
  document.getElementById('status-text').style.color = '#f38ba8';
});

document.getElementById('btn-copy-log').addEventListener('click', () => {
  navigator.clipboard.writeText(logOutput.textContent);
});
document.getElementById('btn-clear-log').addEventListener('click', () => { logOutput.textContent = ''; });

document.getElementById('btn-refresh-vars').addEventListener('click', async () => {
  const logs = await window.go.main.App.GetLogs();
  const vars = {};
  for (const l of logs) {
    // collect variable snapshots from logs if present
  }
  varsOutput.textContent = JSON.stringify(vars, null, 2);
});

// ── Flow Editor ─────────────────────────────────────────────────
const actionOptions = `
  <option value="browser.navigate">browser.navigate</option>
  <option value="browser.click">browser.click</option>
  <option value="browser.fill">browser.fill</option>
  <option value="browser.extract">browser.extract</option>
  <option value="browser.wait">browser.wait</option>
  <option value="browser.press_key">browser.press_key</option>
  <option value="excel.open">excel.open</option>
  <option value="excel.write_cell">excel.write_cell</option>
  <option value="excel.save">excel.save</option>
  <option value="system.wait">system.wait</option>
  <option value="system.log">system.log</option>
  <option value="system.set_variable">system.set_variable</option>
`.trim();

let currentFlowDef = null;

document.getElementById('btn-new-flow').addEventListener('click', () => {
  currentFlowDef = { name: '新流程', steps: [] };
  renderMatrix();
  updateYamlPreview();
  document.getElementById('editor-flow-name').textContent = '新流程';
});

document.getElementById('btn-save-flow').addEventListener('click', async () => {
  if (!currentFlowDef) return;
  const path = prompt('保存路径:');
  if (path) {
    try {
      await window.go.main.App.SaveFlow(path, currentFlowDef);
      alert('保存成功');
    } catch(e) { alert('保存失败: ' + e); }
  }
});

document.getElementById('btn-export-yaml').addEventListener('click', async () => {
  if (!currentFlowDef) return;
  const yaml = await window.go.main.App.ToYAML(currentFlowDef);
  document.getElementById('yaml-text').textContent = yaml;
});

function renderMatrix() {
  const body = document.getElementById('matrix-body');
  body.innerHTML = '';
  if (!currentFlowDef || !currentFlowDef.steps.length) {
    body.innerHTML = '<tr class="matrix-row"><td colspan="6" class="hint">点击添加行，或使用右键菜单</td></tr>';
    return;
  }
  currentFlowDef.steps.forEach((step, i) => {
    const tr = document.createElement('tr');
    tr.className = 'matrix-row';
    tr.innerHTML = `
      <td>${i + 1}</td>
      <td><input class="step-id" value="${step.id || ''}" placeholder="步骤ID"></td>
      <td><select class="step-action">${actionOptions.replace(`value="${step.action}"`, `value="${step.action}" selected`)}</select></td>
      <td><textarea class="step-params" rows="2" placeholder="params JSON">${JSON.stringify(step.params || {}, null, 2)}</textarea></td>
      <td><input class="step-output" value="${JSON.stringify(step.output || {})}" placeholder="output JSON"></td>
      <td><button class="btn-del">&#10005;</button></td>
    `;
    tr.querySelector('.btn-del').addEventListener('click', () => {
      currentFlowDef.steps.splice(i, 1);
      renderMatrix();
    });
    tr.querySelectorAll('input, select, textarea').forEach(el => {
      el.addEventListener('input', () => syncFromMatrix());
    });
    body.appendChild(tr);
  });
}

function syncFromMatrix() {
  const rows = document.querySelectorAll('#matrix-body tr.matrix-row');
  currentFlowDef.steps = Array.from(rows).map((tr, i) => ({
    id: tr.querySelector('.step-id')?.value || `step_${i + 1}`,
    action: tr.querySelector('.step-action')?.value || 'browser.click',
    params: JSON.parse(tr.querySelector('.step-params')?.value || '{}'),
    output: JSON.parse(tr.querySelector('.step-output')?.value || '{}'),
  }));
  updateYamlPreview();
}

async function updateYamlPreview() {
  if (!currentFlowDef) return;
  const yaml = await window.go.main.App.ToYAML(currentFlowDef);
  document.getElementById('yaml-text').textContent = yaml;
}

// ── Element Picker ──────────────────────────────────────────────
document.getElementById('btn-pick').addEventListener('click', () => {
  const iframe = document.getElementById('picker-iframe');
  iframe.contentWindow.postMessage({ type: 'gorpa:start-pick' }, '*');
});

window.addEventListener('message', e => {
  if (e.data && e.data.type === 'gorpa:element-hovered') {
    showCandidates(e.data.element);
  }
  if (e.data && e.data.type === 'gorpa:element-picked') {
    showCandidates(e.data.element);
  }
});

function showCandidates(element) {
  const list = document.getElementById('candidates-list');
  list.innerHTML = '';
  const candidates = buildCandidates(element);
  candidates.forEach(c => {
    const div = document.createElement('div');
    div.className = 'candidate-item';
    div.innerHTML = `<span class="candidate-score">${c.score}分</span><span class="candidate-strategy">${c.strategy}</span><span class="candidate-value">${c.value}</span>`;
    div.addEventListener('click', () => {
      document.getElementById('btn-save-element').disabled = false;
    });
    list.appendChild(div);
  });
}

function buildCandidates(el) {
  const candidates = [];
  if (el.id) candidates.push({ strategy: 'id', value: '#' + el.id, score: 100 });
  if (el.name) candidates.push({ strategy: 'name', value: '[name=' + el.name + ']', score: 90 });
  if (el.class && !el.class.includes(' ')) candidates.push({ strategy: 'css', value: '.' + el.class, score: 80 });
  if (el.placeholder) candidates.push({ strategy: 'aria-label', value: el.placeholder, score: 75 });
  if (el.text) candidates.push({ strategy: 'text', value: el.text.substring(0, 40), score: 70 });
  candidates.push({ strategy: 'css', value: el.tag, score: 30 });
  return candidates;
}

// ── Logs view ───────────────────────────────────────────────────
document.getElementById('btn-reload-logs').addEventListener('click', async () => {
  const logs = await window.go.main.App.GetLogs();
  renderLogs(logs);
});
document.getElementById('btn-clear-all-logs').addEventListener('click', async () => {
  await window.go.main.App.ClearLogs();
  document.getElementById('log-entries').innerHTML = '';
});

function renderLogs(logs) {
  const el = document.getElementById('log-entries');
  el.innerHTML = '';
  logs.forEach(l => {
    const div = document.createElement('div');
    div.className = 'log-entry';
    const ts = new Date(l.timestamp).toLocaleTimeString();
    div.innerHTML = `<span class="log-ts">${ts}</span><span class="log-action">${l.action || ''}</span><span class="${l.status === 'success' ? 'log-success' : l.status === 'failed' ? 'log-failed' : ''}">${l.detail || ''}</span>`;
    el.appendChild(div);
  });
}