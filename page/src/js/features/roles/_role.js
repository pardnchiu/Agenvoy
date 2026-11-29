const RULE_TEMPLATE = `# Role

<one line: who this agent is and who it works for>

## Always

-

## Never

-

## Output

-
`;

function roleError(text) {
  alert(text);
}

function roleDate(seconds) {
  const date = new Date(seconds * 1000);
  const pad = (n) => String(n).padStart(2, "0");
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}`;
}

function rolesInitData() {
  return { items: [], editing: "", editingFlag: "0", name: "", content: RULE_TEMPLATE, submitLabel: i18n("text_add") };
}

async function loadRolesPage(params) {
  const target = params.target || "";
  const detail = target ? roleDetail(target) : null;
  let roles = [];
  try {
    const response = await fetch(`${API}/v1/roles`);
    if (response.ok) {
      roles = ((await response.json()).roles || []).filter((item) => item.name);
    }
  } catch (err) {
    console.error("loadRolesPage", err);
  }

  const picked = roles.some((item) => item.name === target) ? target : "";
  if (picked) {
    pageApply(detail.then((result) => (result.error ? roleError(result.error) : result)));
  }
  return {
    items: roles.map((item) => ({
      name: item.name,
      date: item.updated_at ? roleDate(item.updated_at) : "",
      selected: item.name === picked ? "1" : "0",
    })),
  };
}

async function roleDetail(name) {
  try {
    const response = await fetch(`${API}/v1/role/${encodeURIComponent(name)}`);
    if (!response.ok) {
      return { error: `HTTP ${response.status}` };
    }
    const body = await response.json();
    return {
      editing: body.name || name,
      editingFlag: "1",
      name: body.name || name,
      content: body.content || "",
      submitLabel: i18n("text_save"),
    };
  } catch (err) {
    console.error("roleDetail", err);
    return { error: err.message || i18n("text_failed") };
  }
}

function openRole(name) {
  window.location.href = getLink({ page: "features", tab: "Roles", target: name });
}

async function saveRole() {
  const name = pageApp.data.name.trim();
  if (!name) {
    roleError(i18n("error_name_required"));
    return;
  }

  const editing = pageApp.data.editing;
  const body = { name: name, content: pageApp.data.content };
  let method = "POST";
  if (editing) {
    method = "PATCH";
    if (editing !== name) {
      body.rename = name;
      body.name = editing;
    }
  }

  try {
    const response = await fetch(`${API}/v1/role`, {
      method: method,
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    });
    if (!response.ok) {
      const detail = await response.json().catch(() => ({}));
      roleError(detail.error || `HTTP ${response.status}`);
      return;
    }
    openRole(((await response.json()) || {}).name || name);
  } catch (err) {
    console.error("saveRole", err);
    roleError(err.message || i18n("text_failed"));
  }
}

async function deleteRole(name) {
  if (!name || !confirm(i18n("confirm_delete", name))) {
    return;
  }

  try {
    const response = await fetch(`${API}/v1/role?name=${encodeURIComponent(name)}`, { method: "DELETE" });
    if (!response.ok) {
      roleError(`HTTP ${response.status}`);
      return;
    }
  } catch (err) {
    console.error("deleteRole", err);
    roleError(err.message || i18n("text_failed"));
    return;
  }
  openRole("");
}
