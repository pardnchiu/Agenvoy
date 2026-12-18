async function connectorList() {
  try {
    const response = await fetch(`${API}/v1/mcp/connectors`);
    if (response.ok) {
      return (await response.json()).connectors || [];
    }
  } catch (err) {
    console.error("connectorList", err);
  }
  return [];
}

function connectorCards(list, status, picked) {
  const cards = list.map((one) => {
    const state = status[one.name];
    let flag = "none";
    let detail = one.description;
    if (one.added && state && state.Connected) {
      flag = "on";
    } else if (one.added && state && state.Error) {
      flag = "error";
      detail = state.Error;
    } else if (one.added) {
      detail = one.oauth ? i18n("label_not_connected") : i18n("label_oauth_pending");
    }
    return { name: one.name, label: one.label, detail: detail, state: flag, added: one.added, selected: one.name === picked ? "1" : "0" };
  });
  return cards.filter((card) => card.added).concat(cards.filter((card) => !card.added));
}

function connectorEmpty() {
  return {
    mode: "server",
    connectors: [],
    label: "",
    addedFlag: "0",
    secretFlag: "0",
    secretHint: "",
    secret: "",
  };
}

function connectorInitData() {
  return Object.assign(mcpInitData(), connectorEmpty());
}

async function loadConnectorPage(params) {
  const picked = params.item || "";
  const [list, status] = await Promise.all([connectorList(), mcpStatus()]);
  const one = list.find((item) => item.name === picked);
  const data = Object.assign(await loadMcpPage(one ? {} : params), connectorEmpty(), {
    connectors: connectorCards(list, status, one ? one.name : ""),
  });
  if (!one) {
    return data;
  }

  mcpAuthorized = one.oauth;
  Object.assign(data, mcpTransportFlags("http"), {
    mode: "connector",
    editing: one.name,
    editingFlag: "1",
    name: one.name,
    auth: "oauth",
    url: one.url,
    label: one.label,
    addedFlag: one.added ? "1" : "0",
    secretFlag: one.needs_secret ? "1" : "0",
    secretHint: i18n("hint_client_secret", one.label),
    oauthState: one.added ? mcpOAuthState(one.name, "http", "oauth") : "",
  });
  if (one.added) {
    Object.assign(data, await mcpToolsData(one.name));
  }
  return data;
}

function openConnector(name) {
  window.location.href = getLink({ page: "config", tab: "Connector", item: name });
}

async function connectorRequest(path, body) {
  const response = await fetch(`${API}${path}`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
  if (!response.ok) {
    const detail = await response.json().catch(() => ({}));
    throw new Error(detail.error || `HTTP ${response.status}`);
  }
}

async function addConnector(name) {
  try {
    await connectorRequest("/v1/mcp/connector", { name: name, client_secret: pageApp.data.secret.trim() });
  } catch (err) {
    console.error("addConnector", err);
    mcpError(err.message || i18n("text_failed"));
    return;
  }
  pageApp.data.secret = "";
  await refreshMcp();
  startMcpLogin(name);
}

async function deleteConnector(name) {
  if (!name || !confirm(i18n("confirm_remove_mcp", pageApp.data.label))) {
    return;
  }
  try {
    await connectorRequest("/v1/mcp/connector/remove", { name: name });
  } catch (err) {
    console.error("deleteConnector", err);
    mcpError(err.message || i18n("text_failed"));
    return;
  }
  refreshMcp();
}
