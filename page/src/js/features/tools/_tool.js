function toolError(text) {
  alert(text);
}

function toolAllowLabel(tool) {
  if (tool.always_allow) {
    return `${i18n("text_allow")} · tool.json`;
  }
  return tool.allowed ? i18n("text_allow") : i18n("label_ask_each_time");
}

async function toolList() {
  try {
    const response = await fetch(`${API}/v1/tools`);
    if (response.ok) {
      return ((await response.json()) || {}).tools || [];
    }
  } catch (err) {
    console.error("toolList", err);
  }
  return [];
}

function toolsInitData() {
  return {
    items: [],
    view: "config",
    editingFlag: "0",
    allowOpen: "1",
    allowEmpty: false,
    allow: [],
    name: "",
    path: "",
    files: [],
    contents: [],
    fileIndex: 0,
  };
}

function toolFileTabs(files, index) {
  return files.map((one, i) => ({ key: one.path, index: i, label: one.path, selected: i === index ? "1" : "0" }));
}

async function loadToolsPage(params) {
  const target = params.target || "";
  const detail = target ? toolDetail(target) : null;
  const tools = await toolList();
  const picked = tools.some((tool) => tool.name === target) ? target : "";
  if (picked) {
    pageApply(detail.then((result) => (result.error ? toolError(result.error) : result)));
  }
  return {
    items: tools.map((tool) => ({ name: tool.name, detail: toolAllowLabel(tool), selected: tool.name === picked ? "1" : "0" })),
    allowEmpty: tools.length === 0,
    allow: tools.map((tool) => ({
      name: tool.name,
      always: Boolean(tool.always_allow),
      checked: Boolean(tool.allowed),
      label: tool.always_allow ? `${tool.name} · ${i18n("hint_tool_always_allow")}` : tool.name,
    })),
  };
}

async function toolDetail(name) {
  try {
    const response = await fetch(`${API}/v1/tool/${encodeURIComponent(name)}`);
    if (!response.ok) {
      const detail = await response.json().catch(() => ({}));
      return { error: detail.error || `HTTP ${response.status}` };
    }
    const body = await response.json();
    const files = body.files || [];
    return {
      view: "",
      editingFlag: "1",
      allowOpen: "0",
      name: body.name || name,
      path: body.path || "",
      files: toolFileTabs(files, 0),
      contents: files.map((one) => one.content || ""),
      fileIndex: 0,
    };
  } catch (err) {
    console.error("toolDetail", err);
    return { error: err.message || i18n("text_failed") };
  }
}

function openTool(name) {
  window.location.href = getLink({ page: "features", tab: "Tools", target: name });
}

function selectToolFile(index) {
  const files = pageApp.data.files.map((one) => ({ key: one.key, index: one.index, label: one.label, selected: one.index === index ? "1" : "0" }));
  Object.assign(pageApp.data, { files: files, fileIndex: index });
}

function syncToolContent() {
  const box = $("#tool-content");
  const value = pageApp.data.contents[pageApp.data.fileIndex] || "";
  if (box && box.value !== value) {
    box.value = value;
  }
}

async function toggleToolAllow(box) {
  try {
    const response = await fetch(`${API}/v1/tool/allow`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ name: box.dataset.name }),
    });
    if (!response.ok) {
      const detail = await response.json().catch(() => ({}));
      toolError(detail.error || `HTTP ${response.status}`);
      box.checked = !box.checked;
      return;
    }
  } catch (err) {
    console.error("toggleToolAllow", err);
    toolError(err.message || i18n("text_failed"));
    box.checked = !box.checked;
    return;
  }
  const data = await loadToolsPage({});
  Object.assign(pageApp.data, { items: data.items, allow: data.allow });
}

async function openToolFolder() {
  const path = pageApp.data.path;
  if (!path) {
    return;
  }

  try {
    const response = await fetch(`${API}/v1/file/open?path=${encodeURIComponent(path)}`);
    if (!response.ok) {
      const detail = await response.json().catch(() => ({}));
      toolError(detail.error || `HTTP ${response.status}`);
    }
  } catch (err) {
    console.error("openToolFolder", err);
    toolError(err.message || i18n("text_failed"));
  }
}
