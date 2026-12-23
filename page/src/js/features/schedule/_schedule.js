const SCHEDULE_TEMPLATE = `---
name: <name>
description: <what it does and when it fires>
---

# <title>

## Task

-

## Output

-
`;

const SCHEDULE_TYPES = {
  cron: { label: "text_cron", input: "text", hint: "hint_cron", placeholder: "*/5 * * * *", value: "*/5 * * * *", empty: "label_cron_empty" },
  task: { label: "text_task", input: "datetime-local", hint: "hint_task", placeholder: "2026-01-01 09:00", value: "", empty: "label_task_empty" },
};

const SCHEDULE_NAME = /^[A-Za-z0-9_-]{1,64}$/;

let scheduleEntryKey = 0;

function scheduleError(text) {
  alert(text);
}

function scheduleClock(text) {
  const date = new Date(text);
  if (Number.isNaN(date.getTime())) {
    return String(text || "");
  }
  const pad = (n) => String(n).padStart(2, "0");
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}`;
}

function scheduleValue(item) {
  return item.type === "cron" ? item.expression || "" : scheduleClock(item.at);
}

function scheduleTypeData(type) {
  const spec = SCHEDULE_TYPES[type];
  return {
    type: type,
    typeCron: type === "cron" ? "1" : "0",
    typeTask: type === "task" ? "1" : "0",
    typeHint: i18n(spec.hint),
    inputType: spec.input,
    placeholder: spec.placeholder,
    draft: spec.value,
  };
}

function scheduleEntryData(type, values) {
  const input = SCHEDULE_TYPES[type].input;
  return values.map((value, index) => ({
    key: `${++scheduleEntryKey}`,
    index: index,
    input: input,
    value: type === "task" ? value.replace(" ", "T") : value,
    raw: value,
  }));
}

function scheduleTestLabel(id) {
  return id ? i18n("label_test_in", id.slice(0, id.indexOf("-") + 9)) : i18n("text_test");
}

function scheduleFileTabs(paths, index) {
  return paths.map((path, i) => ({ key: path, index: i, label: path, selected: i === index ? "1" : "0" }));
}

function scheduleBlocked(entries, sessions) {
  return entries.length === 0 || sessions.length === 0;
}

function scheduleInitData() {
  return Object.assign(
    {
      items: [],
      view: "",
      allowOpen: "0",
      allow: [],
      editing: "",
      editingFlag: "0",
      name: "",
      submitLabel: i18n("text_add"),
      files: scheduleFileTabs(["SKILL.md"], 0),
      contents: [""],
      content: SCHEDULE_TEMPLATE,
      fileIndex: 0,
      sessions: [],
      sessionsEmpty: true,
      session: "",
      testLabel: i18n("text_test"),
      entries: [],
      blocked: true,
    },
    scheduleTypeData("cron"),
  );
}

async function scheduleSessions() {
  try {
    const response = await fetch(`${API}/v1/sessions`);
    if (response.ok) {
      return ((await response.json()).sessions || []).filter((one) => {
        const id = one.id || "";
        return SESSION_ID.test(id) && !id.startsWith("temp-");
      });
    }
  } catch (err) {
    console.error("scheduleSessions", err);
  }
  return [];
}

async function scheduleList() {
  try {
    const response = await fetch(`${API}/v1/schedule`);
    if (response.ok) {
      return (await response.json()).schedules || [];
    }
  } catch (err) {
    console.error("scheduleList", err);
  }
  return [];
}

async function loadSchedulePage(params) {
  const target = params.target || "";
  const listing = scheduleList().then(scheduleGroups);
  pageApply(scheduleContent(target, listing, scheduleSessions(), target ? scheduleDetail(target) : null));

  const group = await listing;
  const picked = group[target] ? target : "";
  return scheduleListData(group, picked);
}

function scheduleListData(group, picked) {
  const names = Object.keys(group);
  return {
    items: names.map((name) => ({
      name: name,
      detail: [i18n(SCHEDULE_TYPES[group[name].type].label)].concat(group[name].values, group[name].trusted ? i18n("text_trust") : []).join(" · "),
      selected: name === picked ? "1" : "0",
    })),
    allow: names.map((name) => ({ name: name, checked: group[name].trusted })),
  };
}

function openScheduleConfig() {
  Object.assign(pageApp.data, {
    view: "config",
    allowOpen: "1",
    items: pageApp.data.items.map((one) => Object.assign({}, one, { selected: "0" })),
  });
}

async function toggleScheduleAllow(box) {
  try {
    const response = await fetch(`${API}/v1/allowlist`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ schedule: { name: box.dataset.name } }),
    });
    if (!response.ok) {
      const detail = await response.json().catch(() => ({}));
      scheduleError(detail.error || `HTTP ${response.status}`);
      box.checked = !box.checked;
      return;
    }
  } catch (err) {
    console.error("toggleScheduleAllow", err);
    scheduleError(err.message || i18n("text_failed"));
    box.checked = !box.checked;
    return;
  }
  Object.assign(pageApp.data, scheduleListData(scheduleGroups(await scheduleList()), ""));
}

function scheduleGroups(schedules) {
  const group = {};
  for (const item of schedules) {
    if (!item.skill) continue;
    group[item.skill] = group[item.skill] || { type: item.type || "cron", session_id: item.session_id || "", trusted: Boolean(item.trusted), values: [] };
    group[item.skill].values.push(scheduleValue(item));
  }
  return group;
}

async function scheduleContent(target, listing, sessionsLoading, detailLoading) {
  const [group, sessions] = await Promise.all([listing, sessionsLoading]);
  const picked = group[target] ? target : "";
  const bound = picked ? group[picked].session_id : "";
  const options = sessions.map((one) => ({ id: one.id, label: one.name || one.id }));
  if (bound && !options.some((one) => one.id === bound)) {
    options.unshift({ id: bound, label: bound });
  }
  const session = bound || (options[0] ? options[0].id : "");

  const data = {
    sessions: options,
    sessionsEmpty: options.length === 0,
    session: session,
    testLabel: scheduleTestLabel(session),
    blocked: true,
  };
  if (!picked) {
    return data;
  }

  const detail = await detailLoading;
  if (detail.error) {
    scheduleError(detail.error);
    return data;
  }
  const files = detail.files || [];
  const entries = scheduleEntryData(group[picked].type, group[picked].values);
  return Object.assign(data, scheduleTypeData(group[picked].type), {
    editing: picked,
    editingFlag: "1",
    name: picked,
    submitLabel: i18n("text_save"),
    files: scheduleFileTabs(["SKILL.md"].concat(files.map((one) => one.path)), 0),
    contents: [""].concat(files.map((one) => one.content || "")),
    content: detail.body || "",
    fileIndex: 0,
    entries: entries,
    blocked: scheduleBlocked(entries, options),
  });
}

async function scheduleDetail(name) {
  try {
    const response = await fetch(`${API}/v1/schedule/${encodeURIComponent(name)}`);
    if (!response.ok) {
      const detail = await response.json().catch(() => ({}));
      return { error: detail.error || `HTTP ${response.status}` };
    }
    return await response.json();
  } catch (err) {
    console.error("scheduleDetail", err);
    return { error: err.message || i18n("text_failed") };
  }
}

function openSchedule(name) {
  window.location.href = getLink({ page: "features", tab: "Schedule", target: name });
}

function selectScheduleFile(index) {
  const paths = pageApp.data.files.map((one) => one.label);
  Object.assign(pageApp.data, { files: scheduleFileTabs(paths, index), fileIndex: index });
}

function writeScheduleContent(value) {
  if (pageApp.data.fileIndex === 0) {
    pageApp.data.content = value;
  }
}

function syncSchedule() {
  const data = pageApp.data;
  const box = $("#schedule-content");
  if (box) {
    const own = data.fileIndex === 0;
    const value = own ? data.content : data.contents[data.fileIndex] || "";
    box.readOnly = !own;
    if (box.value !== value) {
      box.value = value;
    }
  }
  const select = $("#schedule-session");
  if (select && select.value !== data.session) {
    select.value = data.session;
  }
  const draft = $("#schedule-draft");
  if (draft && draft.value !== data.draft) {
    draft.value = data.draft;
  }
}

function selectScheduleSession(id) {
  Object.assign(pageApp.data, { session: id, testLabel: scheduleTestLabel(id) });
}

function setScheduleEntries(type, values) {
  const entries = scheduleEntryData(type, values);
  Object.assign(pageApp.data, { entries: entries, blocked: scheduleBlocked(entries, pageApp.data.sessions) });
}

function switchScheduleType(type) {
  if (pageApp.data.type === type || !SCHEDULE_TYPES[type]) {
    return;
  }
  if (pageApp.data.entries.length > 0 && !confirm(i18n("confirm_switch", i18n(SCHEDULE_TYPES[type].label)))) {
    return;
  }
  Object.assign(pageApp.data, scheduleTypeData(type));
  setScheduleEntries(type, []);
}

function addScheduleEntry() {
  const data = pageApp.data;
  const value = data.type === "task" ? data.draft.trim().replace("T", " ") : data.draft.trim();
  if (!value) {
    return;
  }
  setScheduleEntries(data.type, data.entries.map((one) => one.raw).concat(value));
  data.draft = SCHEDULE_TYPES[data.type].value;
  const draft = $("#schedule-draft");
  if (draft) {
    draft.focus();
  }
}

function removeScheduleEntry(index) {
  const data = pageApp.data;
  setScheduleEntries(
    data.type,
    data.entries.filter((one) => one.index !== index).map((one) => one.raw),
  );
}

async function saveSchedule() {
  const data = pageApp.data;
  const spec = SCHEDULE_TYPES[data.type];
  const name = data.editing || data.name.trim();
  if (!name) {
    scheduleError(i18n("error_name_required"));
    return null;
  }
  if (!SCHEDULE_NAME.test(name)) {
    scheduleError(i18n("error_name_invalid"));
    return null;
  }
  if (data.entries.length === 0) {
    scheduleError(i18n(spec.empty));
    return null;
  }
  if (!data.session) {
    scheduleError(i18n("label_no_session"));
    return null;
  }

  try {
    const response = await fetch(`${API}/v1/schedule`, {
      method: data.editing ? "PATCH" : "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        type: data.type,
        name: name,
        content: data.content,
        session_id: data.session,
        expressions: data.entries.map((one) => one.raw),
      }),
    });
    if (!response.ok) {
      const detail = await response.json().catch(() => ({}));
      scheduleError(detail.error || `HTTP ${response.status}`);
      return null;
    }
    const saved = (await response.json()) || {};
    Object.assign(data, { editing: saved.name || name, editingFlag: "1", submitLabel: i18n("text_save") });
    return { name: saved.name || name, session_id: saved.session_id || "" };
  } catch (err) {
    console.error("saveSchedule", err);
    scheduleError(err.message || i18n("text_failed"));
    return null;
  }
}

async function commitSchedule() {
  const saved = await saveSchedule();
  if (saved) {
    openSchedule(saved.name);
  }
}

async function testSchedule() {
  const saved = await saveSchedule();
  if (!saved) {
    return;
  }
  if (!saved.session_id) {
    scheduleError(i18n("error_no_session_bound"));
    return;
  }

  try {
    const response = await fetch(`${API}/v1/schedule/run`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ session_id: saved.session_id, skill: saved.name }),
    });
    if (!response.ok) {
      const detail = await response.json().catch(() => ({}));
      scheduleError(detail.error || `HTTP ${response.status}`);
      return;
    }
  } catch (err) {
    console.error("testSchedule", err);
    scheduleError(err.message || i18n("text_failed"));
    return;
  }
  window.location.href = getLink({ page: "chat", chat: saved.session_id });
}

async function deleteSchedule(name) {
  if (!name || !confirm(i18n("confirm_delete", name))) {
    return;
  }

  try {
    const response = await fetch(`${API}/v1/schedule`, {
      method: "DELETE",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ skill: name }),
    });
    if (!response.ok) {
      const detail = await response.json().catch(() => ({}));
      scheduleError(detail.error || `HTTP ${response.status}`);
      return;
    }
  } catch (err) {
    console.error("deleteSchedule", err);
    scheduleError(err.message || i18n("text_failed"));
    return;
  }
  openSchedule("");
}
