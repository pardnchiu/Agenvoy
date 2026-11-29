function skillError(text) {
  alert(text);
}

async function skillState() {
  const out = { skills: [], allowed: {}, source: {} };
  try {
    const response = await fetch(`${API}/v1/allowlist?scope=global`);
    if (response.ok) {
      const body = ((await response.json()) || {}).skill || {};
      out.skills = body.skills || [];
      out.allowed = body.allowed || {};
      out.source = body.source || {};
    }
  } catch (err) {
    console.error("skillState", err);
  }
  return out;
}

function skillsInitData() {
  return {
    items: [],
    view: "config",
    editingFlag: "0",
    allowOpen: "1",
    allow: [],
    sourceOpen: "0",
    sources: [],
    name: "",
    label: "",
    path: "",
    deletable: false,
    files: [],
    contents: [],
    fileIndex: 0,
  };
}

function skillListData(state, picked) {
  return {
    items: state.skills.map((name) => ({
      name: name,
      detail: `${state.source[name] || i18n("text_unknown")} · ${state.allowed[name] ? i18n("text_trust") : i18n("label_ask_each_time")}`,
      selected: name === picked ? "1" : "0",
    })),
    allow: state.skills.map((name) => ({ name: name, checked: Boolean(state.allowed[name]) })),
  };
}

async function loadSkillsPage(params) {
  const target = params.target || "";
  const detail = target ? skillDetail(target) : null;
  const state = await skillState();
  const picked = state.skills.includes(target) ? target : "";
  if (picked) {
    pageApply(detail.then((result) => (result.error ? skillError(result.error) : result)));
  }
  return skillListData(state, picked);
}

async function skillDetail(picked) {
  try {
    const response = await fetch(`${API}/v1/skill/${encodeURIComponent(picked)}`);
    if (!response.ok) {
      const detail = await response.json().catch(() => ({}));
      return { error: detail.error || `HTTP ${response.status}` };
    }
    const body = await response.json();
    const name = body.name || picked;
    const files = [{ path: "SKILL.md", content: body.content || "" }].concat(body.files || []);
    return {
      view: "",
      editingFlag: "1",
      allowOpen: "0",
      name: name,
      label: body.source ? `${name} · ${body.source}` : name,
      path: body.path || "",
      deletable: Boolean(body.deletable),
      files: files.map((one, i) => ({ key: one.path, index: i, label: one.path, selected: i === 0 ? "1" : "0" })),
      contents: files.map((one) => one.content || ""),
      fileIndex: 0,
    };
  } catch (err) {
    console.error("skillDetail", err);
    return { error: err.message || i18n("text_failed") };
  }
}

function openSkill(name) {
  window.location.href = getLink({ page: "features", tab: "Skills", target: name });
}

function selectSkillFile(index) {
  const files = pageApp.data.files.map((one) => ({ key: one.key, index: one.index, label: one.label, selected: one.index === index ? "1" : "0" }));
  Object.assign(pageApp.data, { files: files, fileIndex: index });
}

function syncSkillContent() {
  const box = $("#skill-content");
  const value = pageApp.data.contents[pageApp.data.fileIndex] || "";
  if (box && box.value !== value) {
    box.value = value;
  }
}

async function openSkillSource() {
  let body = null;
  try {
    const response = await fetch(`${API}/v1/config/skill_source`);
    if (!response.ok) {
      const detail = await response.json().catch(() => ({}));
      skillError(detail.error || `HTTP ${response.status}`);
      return;
    }
    body = await response.json();
  } catch (err) {
    console.error("openSkillSource", err);
    skillError(err.message || i18n("text_failed"));
    return;
  }

  const disabled = body.disabled || [];
  Object.assign(pageApp.data, {
    view: "source",
    editingFlag: "0",
    allowOpen: "0",
    sourceOpen: "1",
    sources: (body.sources || []).map((name) => ({ name: name, checked: !disabled.includes(name) })),
    items: pageApp.data.items.map((one) => Object.assign({}, one, { selected: "0" })),
    files: [],
    contents: [],
    fileIndex: 0,
  });
}

function toggleSkillSource(name, checked) {
  pageApp.data.sources = pageApp.data.sources.map((one) => (one.name === name ? { name: one.name, checked: checked } : one));
}

async function saveSkillSource() {
  const disabled = pageApp.data.sources.filter((one) => !one.checked).map((one) => one.name);
  try {
    const response = await fetch(`${API}/v1/config/skill_source`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ disabled: disabled }),
    });
    if (!response.ok) {
      const detail = await response.json().catch(() => ({}));
      skillError(detail.error || `HTTP ${response.status}`);
      return;
    }
  } catch (err) {
    console.error("saveSkillSource", err);
    skillError(err.message || i18n("text_failed"));
    return;
  }
  Object.assign(pageApp.data, skillListData(await skillState(), ""));
}

async function toggleSkillAllow(box) {
  try {
    const response = await fetch(`${API}/v1/allowlist`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ skill: { scope: "global", name: box.dataset.name } }),
    });
    if (!response.ok) {
      const detail = await response.json().catch(() => ({}));
      skillError(detail.error || `HTTP ${response.status}`);
      box.checked = !box.checked;
      return;
    }
  } catch (err) {
    console.error("toggleSkillAllow", err);
    skillError(err.message || i18n("text_failed"));
    box.checked = !box.checked;
    return;
  }
  Object.assign(pageApp.data, skillListData(await skillState(), ""));
}

async function deleteSkill() {
  const name = pageApp.data.name;
  if (!name || !confirm(i18n("confirm_delete", name))) {
    return;
  }

  try {
    const response = await fetch(`${API}/v1/skill?name=${encodeURIComponent(name)}`, { method: "DELETE" });
    if (!response.ok) {
      const detail = await response.json().catch(() => ({}));
      skillError(detail.error || `HTTP ${response.status}`);
      return;
    }
  } catch (err) {
    console.error("deleteSkill", err);
    skillError(err.message || i18n("text_failed"));
    return;
  }
  openSkill("");
}

async function openSkillFolder() {
  const path = pageApp.data.path;
  const at = path.lastIndexOf("/");
  if (at < 1) {
    return;
  }

  try {
    const response = await fetch(`${API}/v1/file/open?path=${encodeURIComponent(path.slice(0, at))}`);
    if (!response.ok) {
      const detail = await response.json().catch(() => ({}));
      skillError(detail.error || `HTTP ${response.status}`);
    }
  } catch (err) {
    console.error("openSkillFolder", err);
    skillError(err.message || i18n("text_failed"));
  }
}
