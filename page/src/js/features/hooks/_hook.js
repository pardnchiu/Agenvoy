function hookError(text) {
  alert(text);
}

function hookFileLabel(name, files, one) {
  let label = `${name}.${one.ext}`;
  if (one.primary && files.filter((file) => file.exists).length > 1) {
    label += i18n("label_file_primary_suffix");
  }
  if (!one.exists) {
    label += i18n("label_file_new_suffix");
  }
  return label;
}

function hookSummary(hook) {
  const installed = (hook.files || []).filter((one) => one.exists);
  if (installed.length === 0) {
    return i18n("label_not_added");
  }
  return installed.map((one) => (one.primary && installed.length > 1 ? i18n("label_ext_primary", one.ext) : one.ext)).join(" · ");
}

function hooksInitData() {
  return { items: [], name: "", label: "", hookFiles: [], files: [], drafts: [], fileIndex: 0, exists: false };
}

function hookFileTabs(name, hookFiles, index) {
  return hookFiles.map((one, i) => ({ key: one.ext, index: i, label: hookFileLabel(name, hookFiles, one), selected: i === index ? "1" : "0" }));
}

async function loadHooksPage(params) {
  const target = params.target || "";
  const detail = target ? hookDetail(target) : null;
  let hooks = [];
  try {
    const response = await fetch(`${API}/v1/hooks`);
    if (response.ok) {
      hooks = ((await response.json()) || {}).hooks || [];
    }
  } catch (err) {
    console.error("loadHooksPage", err);
  }

  const names = hooks.map((hook) => hook.name);
  const picked = names.includes(target) ? target : names[0] || "";
  if (picked) {
    pageApply((picked === target ? detail : hookDetail(picked)).then((result) => (result.error ? hookError(result.error) : result)));
  }
  return {
    items: hooks.map((hook) => ({ name: hook.name, label: hook.label || hook.name, detail: hookSummary(hook), selected: hook.name === picked ? "1" : "0" })),
  };
}

async function hookDetail(picked) {
  try {
    const response = await fetch(`${API}/v1/hook/${encodeURIComponent(picked)}`);
    if (!response.ok) {
      const detail = await response.json().catch(() => ({}));
      return { error: detail.error || `HTTP ${response.status}` };
    }
    const body = await response.json();
    const name = body.name || picked;
    const hookFiles = body.files || [];
    const index = Math.max(
      0,
      hookFiles.findIndex((one) => one.primary),
    );
    return {
      name: name,
      label: body.label || name,
      hookFiles: hookFiles,
      files: hookFileTabs(name, hookFiles, index),
      drafts: hookFiles.map((one) => one.content || ""),
      fileIndex: index,
      exists: Boolean(hookFiles[index] && hookFiles[index].exists),
    };
  } catch (err) {
    console.error("hookDetail", err);
    return { error: err.message || i18n("text_failed") };
  }
}

function openHook(name) {
  window.location.href = getLink({ page: "features", tab: "Hooks", target: name });
}

function selectHookFile(index) {
  const data = pageApp.data;
  Object.assign(data, {
    files: hookFileTabs(data.name, data.hookFiles, index),
    fileIndex: index,
    exists: Boolean(data.hookFiles[index] && data.hookFiles[index].exists),
  });
}

function writeHookDraft(value) {
  pageApp.data.drafts[pageApp.data.fileIndex] = value;
}

function syncHookContent() {
  const box = $("#hook-content");
  const value = pageApp.data.drafts[pageApp.data.fileIndex] || "";
  if (box && box.value !== value) {
    box.value = value;
  }
}

function currentHookFile() {
  return pageApp.data.hookFiles[pageApp.data.fileIndex] || null;
}

async function saveHook() {
  const one = currentHookFile();
  if (!pageApp.data.name || !one) {
    return;
  }

  try {
    const response = await fetch(`${API}/v1/hook`, {
      method: "PUT",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ name: pageApp.data.name, ext: one.ext, content: pageApp.data.drafts[pageApp.data.fileIndex] || "" }),
    });
    if (!response.ok) {
      const detail = await response.json().catch(() => ({}));
      hookError(detail.error || `HTTP ${response.status}`);
      return;
    }
  } catch (err) {
    console.error("saveHook", err);
    hookError(err.message || i18n("text_failed"));
    return;
  }
  openHook(pageApp.data.name);
}

async function deleteHook() {
  const name = pageApp.data.name;
  const one = currentHookFile();
  if (!one || !one.exists || !confirm(i18n("confirm_delete", `${name}.${one.ext}`))) {
    return;
  }

  try {
    const response = await fetch(`${API}/v1/hook`, {
      method: "DELETE",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ name: name, ext: one.ext }),
    });
    if (!response.ok) {
      const detail = await response.json().catch(() => ({}));
      hookError(detail.error || `HTTP ${response.status}`);
      return;
    }
  } catch (err) {
    console.error("deleteHook", err);
    hookError(err.message || i18n("text_failed"));
    return;
  }
  const left = pageApp.data.hookFiles.some((other) => other.ext !== one.ext && other.exists);
  openHook(left ? name : "");
}

async function openHookFile() {
  const one = currentHookFile();
  if (!one || !one.exists) {
    return;
  }

  try {
    const response = await fetch(`${API}/v1/file/open?path=${encodeURIComponent(one.path)}`);
    if (!response.ok) {
      const detail = await response.json().catch(() => ({}));
      hookError(detail.error || `HTTP ${response.status}`);
    }
  } catch (err) {
    console.error("openHookFile", err);
    hookError(err.message || i18n("text_failed"));
  }
}
