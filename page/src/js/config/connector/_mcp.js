let mcpStream = null;
let mcpAuthorized = false;
let mcpTools = [];
let mcpGrantedEntries = [];
let mcpStatusMap = null;

function mcpError(text) {
  alert(text);
}

function mcpLines(text) {
  return (text || "")
    .split("\n")
    .map((line) => line.trim())
    .filter((line) => line.length > 0);
}

function mcpPairs(text, separator) {
  const dic = {};
  for (const line of mcpLines(text)) {
    const at = line.indexOf(separator);
    if (at < 1) continue;
    const key = line.slice(0, at).trim();
    if (!key) continue;
    dic[key] = line.slice(at + separator.length).trim();
  }
  return dic;
}

function mcpPairText(dic, separator) {
  return Object.entries(dic || {})
    .map(([k, v]) => `${k}${separator}${v}`)
    .join("\n");
}

async function mcpServers() {
  const out = { servers: {}, oauth: {} };
  try {
    const response = await fetch(`${API}/v1/mcp`);
    if (response.ok) {
      const body = await response.json();
      out.servers = body.servers || {};
      out.oauth = body.oauth || {};
    }
  } catch (err) {
    console.error("mcpServers", err);
  }
  return out;
}

async function mcpStatus() {
  const out = {};
  try {
    const response = await fetch(`${API}/v1/mcp/status`);
    if (response.ok) {
      for (const item of (await response.json()).servers || []) {
        out[item.Name] = item;
      }
    }
  } catch (err) {
    console.error("mcpStatus", err);
  }
  return out;
}

function mcpServerCards(servers, oauth, status, picked) {
  return Object.keys(servers)
    .sort()
    .map((name) => {
      const server = servers[name] || {};
      const state = status ? status[name] : null;
      const detail = [server.url ? "http" : "stdio"];
      let flag = "none";
      if (state && state.Connected) {
        flag = "on";
      } else if (state && state.Error) {
        detail.push(state.Error);
        flag = "error";
      } else if (status) {
        detail.push(i18n("label_not_connected"));
      }
      if (server.auth === "oauth") {
        detail.push(oauth[name] ? i18n("label_oauth_authorized") : i18n("label_oauth_pending"));
      }
      return { name: name, detail: detail.join(" · "), state: flag, selected: name === picked ? "1" : "0" };
    });
}

function mcpOAuthState(editing, transport, auth) {
  if (!editing || transport !== "http" || auth !== "oauth") {
    return "";
  }
  return mcpStream ? "busy" : mcpAuthorized ? "done" : "pending";
}

function mcpClosedPanel() {
  return { open: "0", mode: "", note: "", url: "" };
}

function mcpEmptyForm() {
  return {
    editing: "",
    editingFlag: "0",
    name: "",
    transport: "stdio",
    transportStdio: "1",
    transportHttp: "0",
    auth: "",
    command: "",
    args: "",
    env: "",
    url: "",
    headers: "",
    callback: "",
    oauthState: "",
    oauthPanel: mcpClosedPanel(),
    submitLabel: i18n("text_add"),
    toolsOpen: "0",
    toolsAll: false,
    toolsEmpty: false,
    tools: [],
  };
}

function mcpInitData() {
  return Object.assign({ servers: [] }, mcpEmptyForm());
}

async function loadMcpPage(params) {
  const target = params.target || "";
  const listing = mcpServers();
  const tooling = target ? mcpToolsData(target) : null;
  pageApply(
    mcpStatus().then((status) => {
      mcpStatusMap = status;
      return listing.then(({ servers, oauth }) => ({ servers: mcpServerCards(servers, oauth, status, servers[target] ? target : "") }));
    }),
  );
  const { servers, oauth } = await listing;
  const picked = servers[target] ? target : "";
  const data = Object.assign(mcpEmptyForm(), { servers: mcpServerCards(servers, oauth, mcpStatusMap, picked) });
  if (!picked) {
    return data;
  }
  pageApply(tooling);
  for (const key of ["toolsOpen", "toolsAll", "toolsEmpty", "tools"]) {
    delete data[key];
  }

  const server = servers[picked];
  mcpAuthorized = oauth[picked] === true;
  Object.assign(data, mcpTransportFlags(server.url ? "http" : "stdio"), {
    editing: picked,
    editingFlag: "1",
    name: picked,
    auth: server.auth === "oauth" ? "oauth" : "",
    command: server.command || "",
    args: (server.args || []).join("\n"),
    env: mcpPairText(server.env, "="),
    url: server.url || "",
    headers: mcpPairText(server.headers, ": "),
    submitLabel: i18n("text_save"),
  });
  data.oauthState = mcpOAuthState(picked, data.transport, data.auth);
  return data;
}

async function refreshMcp() {
  Object.assign(pageApp.data, await loadConnectorPage(praseURL()));
}

function openMcp(name) {
  window.location.href = getLink({ page: "config", tab: "Connector", target: name });
}

function mcpTransportFlags(value) {
  return { transport: value, transportStdio: value === "stdio" ? "1" : "0", transportHttp: value === "http" ? "1" : "0" };
}

function setMcpTransport(value) {
  Object.assign(pageApp.data, mcpTransportFlags(value));
  pageApp.data.oauthState = mcpOAuthState(pageApp.data.editing, value, pageApp.data.auth);
}

function setMcpAuth(value) {
  pageApp.data.auth = value;
  pageApp.data.oauthState = mcpOAuthState(pageApp.data.editing, pageApp.data.transport, value);
}

async function saveMcp() {
  const data = pageApp.data;
  const name = data.name.trim();
  if (!name) {
    mcpError(i18n("error_name_required"));
    return;
  }

  const server = {};
  if (data.transport === "http") {
    const url = data.url.trim();
    if (!url) {
      mcpError(i18n("error_url_required"));
      return;
    }
    server.url = url;
    const headers = mcpPairs(data.headers, ":");
    if (Object.keys(headers).length > 0) {
      server.headers = headers;
    }
    if (data.auth === "oauth") {
      server.auth = "oauth";
    }
  } else {
    const command = data.command.trim();
    if (!command) {
      mcpError(i18n("error_command_required"));
      return;
    }
    server.command = command;
    const args = mcpLines(data.args);
    if (args.length > 0) {
      server.args = args;
    }
    const env = mcpPairs(data.env, "=");
    if (Object.keys(env).length > 0) {
      server.env = env;
    }
  }

  try {
    const response = await fetch(`${API}/v1/mcp`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ name: name, server: server }),
    });
    if (!response.ok) {
      const detail = await response.json().catch(() => ({}));
      mcpError(detail.error || `HTTP ${response.status}`);
      return;
    }
  } catch (err) {
    console.error("saveMcp", err);
    mcpError(err.message || i18n("text_failed"));
    return;
  }

  openMcp(name);
}

async function removeMcpServer(name) {
  const response = await fetch(`${API}/v1/mcp/remove`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ name: name }),
  });
  if (!response.ok) {
    const detail = await response.json().catch(() => ({}));
    throw new Error(detail.error || `HTTP ${response.status}`);
  }
}

async function deleteMcp(name) {
  if (!name || !confirm(i18n("confirm_remove_mcp", name))) {
    return;
  }

  try {
    await removeMcpServer(name);
  } catch (err) {
    console.error("deleteMcp", err);
    mcpError(err.message || i18n("text_failed"));
    return;
  }

  openMcp("");
}

async function reconnectMcp() {
  try {
    const response = await fetch(`${API}/v1/mcp/reconnect`, { method: "POST" });
    if (!response.ok) {
      const detail = await response.json().catch(() => ({}));
      mcpError(detail.error || `HTTP ${response.status}`);
      return;
    }
  } catch (err) {
    console.error("reconnectMcp", err);
    mcpError(err.message || i18n("text_failed"));
    return;
  }
  refreshMcp();
}

function mcpToolPrefix(name) {
  return `mcp__${name}__`;
}

async function mcpToolList(prefix) {
  let tools = [];
  try {
    const response = await fetch(`${API}/v1/mcp/tools`);
    if (response.ok) {
      tools = (await response.json()).tools || [];
    }
  } catch (err) {
    console.error("mcpToolList", err);
  }

  return tools
    .filter((tool) => (tool.name || "").startsWith(prefix))
    .map((tool) => ({
      entry: tool.name,
      label: tool.name.slice(prefix.length),
      description: (tool.description || "").split("\n")[0],
    }))
    .sort((a, b) => a.label.localeCompare(b.label));
}

async function mcpGranted(prefix) {
  try {
    const response = await fetch(`${API}/v1/allowlist?prefix=${encodeURIComponent(prefix)}`);
    if (response.ok) {
      return (((await response.json()) || {}).tool || {}).entries || [];
    }
  } catch (err) {
    console.error("mcpGranted", err);
  }
  return [];
}

async function saveMcpPermission(prefix, entries) {
  try {
    const response = await fetch(`${API}/v1/allowlist`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ tool: { prefix: prefix, entries: entries } }),
    });
    if (!response.ok) {
      const detail = await response.json().catch(() => ({}));
      mcpError(detail.error || `HTTP ${response.status}`);
    }
  } catch (err) {
    console.error("saveMcpPermission", err);
    mcpError(err.message || i18n("text_failed"));
  }
}

async function mcpToolsData(name) {
  const prefix = mcpToolPrefix(name);
  [mcpTools, mcpGrantedEntries] = await Promise.all([mcpToolList(prefix), mcpGranted(prefix)]);
  const all = mcpGrantedEntries.includes(`${prefix}*`);
  return {
    toolsOpen: "1",
    toolsAll: all,
    toolsEmpty: mcpTools.length === 0,
    tools: mcpTools.map((tool) => ({
      entry: tool.entry,
      label: tool.label,
      description: tool.description,
      checked: all || mcpGrantedEntries.includes(tool.entry),
    })),
  };
}

async function toggleMcpAll(checked) {
  const name = pageApp.data.editing;
  const prefix = mcpToolPrefix(name);
  await saveMcpPermission(prefix, checked ? [`${prefix}*`] : []);
  Object.assign(pageApp.data, await mcpToolsData(name));
}

async function toggleMcpTool(entry, on) {
  const name = pageApp.data.editing;
  const prefix = mcpToolPrefix(name);
  const all = mcpGrantedEntries.includes(`${prefix}*`);
  let next = mcpTools.filter((item) => (all || mcpGrantedEntries.includes(item.entry)) && item.entry !== entry);
  if (on) {
    next = next.concat(mcpTools.filter((item) => item.entry === entry));
  }
  const entries = next.map((item) => item.entry);
  await saveMcpPermission(prefix, entries.length === mcpTools.length ? [`${prefix}*`] : entries);
  Object.assign(pageApp.data, await mcpToolsData(name));
}

function closeMcpLogin() {
  if (mcpStream) {
    mcpStream.close();
    mcpStream = null;
  }
}

function setMcpPanel(panel) {
  pageApp.data.oauthPanel = Object.assign(mcpClosedPanel(), panel);
  pageApp.data.oauthState = mcpOAuthState(pageApp.data.editing, pageApp.data.transport, pageApp.data.auth);
}

function startMcpLogin(name) {
  closeMcpLogin();
  mcpStream = new EventSource(`${API}/v1/mcp/oauth?name=${encodeURIComponent(name)}`);
  setMcpPanel({ open: "1", mode: "note", note: i18n("label_waiting_provider") });

  mcpStream.onmessage = function (e) {
    let event = {};
    try {
      event = JSON.parse(e.data);
    } catch (err) {
      console.error("startMcpLogin", err);
      return;
    }

    if (event.url) {
      window.open(event.url, "_blank", "noreferrer");
      setMcpPanel({ open: "1", mode: "paste", url: event.url });
      return;
    }
    if (!event.done) {
      return;
    }

    closeMcpLogin();
    if (!event.ok) {
      mcpError(event.error || i18n("error_oauth_failed"));
    }
    refreshMcp();
  };
  mcpStream.onerror = function () {
    closeMcpLogin();
    setMcpPanel({ open: "1", mode: "note", note: i18n("label_stream_closed") });
  };
}

async function submitMcpCallback(name, url) {
  if (!url) {
    mcpError(i18n("error_redirect_required"));
    return;
  }

  try {
    const response = await fetch(`${API}/v1/mcp/oauth/callback`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ name: name, url: url }),
    });
    if (!response.ok) {
      const detail = await response.json().catch(() => ({}));
      mcpError(detail.error || `HTTP ${response.status}`);
    }
  } catch (err) {
    console.error("submitMcpCallback", err);
    mcpError(err.message || i18n("text_failed"));
  }
}

async function clearMcpOAuth(name) {
  if (!confirm(i18n("confirm_clear_oauth", name))) {
    return;
  }

  try {
    const response = await fetch(`${API}/v1/mcp/oauth`, {
      method: "DELETE",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ name: name }),
    });
    if (!response.ok) {
      const detail = await response.json().catch(() => ({}));
      mcpError(detail.error || `HTTP ${response.status}`);
      return;
    }
  } catch (err) {
    console.error("clearMcpOAuth", err);
    mcpError(err.message || i18n("text_failed"));
    return;
  }
  refreshMcp();
}
