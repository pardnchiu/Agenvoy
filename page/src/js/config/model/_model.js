const providerProbe = {};
let providerQuota = null;
let providerQuotaLoading = null;
let modelFilterValue = "oauth";
let modelCatalog = [];
let modelAdded = [];
let modelProviderRender = null;
let modelAbort = null;
let modelStream = null;
const modelOAuth = { id: "", code: "", url: "" };

function modelError(text) {
  alert(text);
}


function providerConsoleLink(id, page) {
  return `${API}/v1/provider/${encodeURIComponent(id)}/console?page=${page}`;
}

function providerConsolePages(catalog, id) {
  return (catalog.find((item) => item.id === id) || {}).console || [];
}

function providerMethod(catalog, id) {
  const provider = catalog.find((item) => item.id === id);
  return Object.keys((provider || {}).methods || {})[0] || "api_key";
}

function providerFailure(id, method, error, pages) {
  const billing = pages.includes("billing") ? providerConsoleLink(id, "billing") : undefined;
  const status = (String(error).match(/HTTP (\d{3})/) || [])[1] || "";
  const text = String(error);

  if (/credit|spending limit|quota|insufficient|billing|payment/i.test(text)) {
    return {
      text: i18n("error_out_of_credits"),
      link: billing,
      linkLabel: i18n("label_open_billing"),
    };
  }
  if (method === "oauth") {
    return { text: i18n("error_login_expired"), login: true };
  }
  if (status === "401" || status === "403") {
    return {
      text: i18n("error_key_rejected"),
      remove: true,
      link: billing,
      linkLabel: i18n("label_open_console"),
    };
  }
  return {
    text: i18n("error_answered_error", status ? `HTTP ${status}` : i18n("error_an_error")),
    remove: true,
    link: billing,
    linkLabel: i18n("label_open_console"),
  };
}

let catalogIds = [];
let decisionIds = [];

function isCompatPrefix(id) {
  return id.startsWith("compat[") || (catalogIds.length > 0 && !catalogIds.includes(id));
}

function providerKeyName(id) {
  const compat = id.match(/^compat\[(.+)\]$/);
  if (compat) {
    return `COMPAT_${compat[1].toUpperCase()}_API_KEY`;
  }
  if (isCompatPrefix(id)) {
    return `COMPAT_${id.toUpperCase()}_API_KEY`;
  }
  return `${id.toUpperCase()}_API_KEY`;
}

function providerKeyNames(id) {
  if (id === "cloudflare") {
    return ["CLOUDFLARE_API_KEY", "CLOUDFLARE_ACCOUNT_ID", "CLOUDFLARE_GATEWAY_ID"];
  }
  return [providerKeyName(id)];
}

async function deleteKey(key) {
  try {
    const response = await fetch(`${API}/v1/key?key=${encodeURIComponent(key)}`, { method: "DELETE" });
    if (!response.ok && response.status !== 404) {
      const detail = await response.json().catch(() => ({}));
      console.error("deleteKey", key, detail.error || response.status);
    }
  } catch (err) {
    console.error("deleteKey", key, err);
  }
}

async function deleteProvider(prefix) {
  const catalog = await providerCatalog();
  const method = providerMethod(catalog, prefix);
  const target = method === "oauth" ? i18n("label_stored_login") : providerKeyNames(prefix).join(", ");
  if (!confirm(i18n("confirm_remove_model", prefix, target))) {
    return;
  }

  await saveProviderModels(prefix, []).catch((err) => console.error("deleteProvider models", err));

  if (method === "oauth") {
    try {
      const response = await fetch(`${API}/v1/provider/${encodeURIComponent(prefix)}/oauth`, { method: "DELETE" });
      if (!response.ok) {
        const detail = await response.json().catch(() => ({}));
        modelError(detail.error || `HTTP ${response.status}`);
      }
    } catch (err) {
      console.error("deleteProvider oauth", err);
    }
  } else {
    for (const key of providerKeyNames(prefix)) {
      await deleteKey(key);
    }
  }

  delete providerProbe[prefix];
  providerQuota = null;
  selectProviderAdd();
}

async function removeProviderKey(id) {
  const keys = providerKeyNames(id);
  if (!confirm(i18n("confirm_delete", keys.join(", ")))) {
    return;
  }

  for (const key of keys) {
    await deleteKey(key);
  }

  delete providerProbe[id];
  providerQuota = null;
  selectProviderAdd();
}

async function providerCatalog() {
  try {
    const response = await fetch(`${API}/v1/providers`);
    if (response.ok) {
      const list = (await response.json()).providers || [];
      catalogIds = list.map((provider) => provider.id);
      decisionIds = list.filter((provider) => provider.decision).map((provider) => provider.id);
      return list;
    }
  } catch (err) {
    console.error("providerCatalog", err);
  }
  return [];
}

async function registeredModels() {
  try {
    const response = await fetch(`${API}/v1/models`);
    if (response.ok) {
      return ((await response.json()).data || []).map((item) => item.id).filter((id) => id && id !== "auto");
    }
  } catch (err) {
    console.error("registeredModels", err);
  }
  return [];
}

function fetchProviderQuota() {
  if (providerQuota) {
    return Promise.resolve(providerQuota);
  }
  if (providerQuotaLoading) {
    return providerQuotaLoading;
  }

  providerQuotaLoading = fetch(`${API}/v1/providers/quota`)
    .then((response) => (response.ok ? response.json() : { quota: {} }))
    .then((body) => {
      providerQuota = body.quota || {};
      return providerQuota;
    })
    .catch((err) => {
      console.error("fetchProviderQuota", err);
      return {};
    })
    .finally(() => {
      providerQuotaLoading = null;
    });
  return providerQuotaLoading;
}

function quotaLabel(entry) {
  const remaining = entry?.remaining;
  if (!remaining) {
    return null;
  }
  if (remaining.balance !== undefined) {
    return { text: `$${remaining.balance.toFixed(2)}`, state: quotaLevel("balance", remaining.balance) };
  }
  const values = [remaining.five_hour, remaining.week, remaining.total].filter((value) => value !== undefined).map(Math.round);
  if (values.length === 0) {
    return null;
  }
  return { text: values.map((value) => `${value}%`).join("/"), state: quotaLevel("percent", Math.min(...values)) };
}

function quotaLevel(kind, value) {
  if (kind === "balance" || value >= 50) {
    return "okay";
  }
  return value >= 30 ? "caution" : "error";
}

async function storedKeys() {
  try {
    const response = await fetch(`${API}/v1/keys`);
    if (response.ok) {
      return (await response.json()).keys || [];
    }
  } catch (err) {
    console.error("storedKeys", err);
  }
  return [];
}

function modelPrefix(id) {
  const at = id.indexOf("@");
  return at < 0 ? "" : id.slice(0, at);
}

async function probeProvider(prefix) {
  if (providerProbe[prefix]) {
    return providerProbe[prefix];
  }
  const result = await providerModelList(prefix);
  if (result.aborted) {
    return { aborted: true };
  }
  providerProbe[prefix] = result.error
    ? { ok: false, error: result.error }
    : { ok: true, models: result.models, windows: result.windows };
  return providerProbe[prefix];
}

async function modelPriority() {
  try {
    const response = await fetch(`${API}/v1/model/priority`);
    if (response.ok) {
      const body = (await response.json()) || {};
      return { names: body.models || [], tiers: body.tiers || {}, tierOptions: body.tier_options || [] };
    }
  } catch (err) {
    console.error("modelPriority", err);
  }
  return { names: [], tiers: {}, tierOptions: [] };
}

async function saveModelTier(model, tier) {
  try {
    const response = await fetch(`${API}/v1/model/tier`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ model, tier }),
    });
    if (!response.ok) {
      const detail = await response.json().catch(() => ({}));
      modelError(detail.error || `HTTP ${response.status}`);
    }
  } catch (err) {
    console.error("saveModelTier", err);
    modelError(err.message || i18n("text_failed"));
  }
  refreshModel();
}

function tierLabel(tier) {
  if (!tier) {
    return i18n("text_none");
  }
  return tier === "pass" ? i18n("text_pass") : i18n("label_named", tier);
}

function openTierPicker(name, current, options) {
  const list = _("div.list");

  const cancel = _("button", { type: "button" }, i18n("text_cancel"));
  const root = _("div.popup", [_("div.panel", [_("strong", i18n("title_tier", name)), list, _("footer", [cancel])])]);
  root.id = "tier-popup";

  const close = () => root.remove();

  for (const option of [...options.filter((one) => !one.tier), ...options.filter((one) => one.tier)]) {
    const box = _("input", { type: "radio", name: "tier-pick", value: option.tier });
    box.checked = current === option.tier;
    box.addEventListener("change", () => {
      close();
      saveModelTier(name, option.tier);
    });
    list.appendChild(_("label", [box, _("div", [_("strong", tierLabel(option.tier)), _("p", option.detail.replaceAll("  ", " · "))])]));
  }

  cancel.addEventListener("click", close);
  root.addEventListener("click", (e) => {
    if (e.target === root) close();
  });

  document.body.appendChild(root);
}

async function saveModelPriority(names) {
  try {
    const response = await fetch(`${API}/v1/model/priority`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ models: names }),
    });
    if (!response.ok) {
      const detail = await response.json().catch(() => ({}));
      modelError(detail.error || `HTTP ${response.status}`);
    }
  } catch (err) {
    console.error("saveModelPriority", err);
    modelError(err.message || i18n("text_failed"));
  }
  refreshModel();
}

async function modelRouting() {
  try {
    const response = await fetch(`${API}/v1/model`);
    if (response.ok) {
      const body = (await response.json()) || {};
      return {
        dispatcher: body.dispatcher || "",
        summary: body.summary || "",
        image: body.image || "",
        imageOptions: body.image_options || [],
        decision: body.decision || "",
        decisionOptions: body.decision_options || [],
        stt: body.stt || "",
        tts: body.tts || "",
      };
    }
  } catch (err) {
    console.error("modelRouting", err);
  }
  return { dispatcher: "", summary: "", image: "", imageOptions: [], decision: "", decisionOptions: [], stt: "", tts: "" };
}

async function saveRouting(body) {
  try {
    const response = await fetch(`${API}/v1/model`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    });
    if (!response.ok) {
      const detail = await response.json().catch(() => ({}));
      modelError(detail.error || `HTTP ${response.status}`);
    }
  } catch (err) {
    console.error("saveRouting", err);
    modelError(err.message || i18n("text_failed"));
  }
  refreshModel();
}

function selectProvider(prefix) {
  window.location.href = getLink({ page: "config", tab: "Model", target: prefix });
}

function selectProviderAdd() {
  window.location.href = getLink({ page: "config", tab: "Model" });
}

const MODEL_CUSTOM = ["cloudflare", "compat"];

function matchModelFilter(provider, filter) {
  if (MODEL_CUSTOM.includes(provider.id)) {
    return filter === "custom";
  }
  return Object.keys(provider.methods || {}).includes(filter);
}

const MODEL_GROUPS = ["oauth", "api_key", "custom"];

function providerGroup(provider, method) {
  return MODEL_CUSTOM.includes(provider.id) ? "custom" : method;
}

async function saveProviderKey(id, body) {
  if (!body.api_key && id !== "compat") {
    modelError(i18n("error_api_key_required"));
    return;
  }
  if (id === "compat" && (!body.name || !body.url)) {
    modelError(i18n("error_name_url_required"));
    return;
  }
  if (id === "cloudflare" && !body.account_id) {
    modelError(i18n("error_cloudflare_account_required"));
    return;
  }

  try {
    const response = await fetch(`${API}/v1/provider/${encodeURIComponent(id)}/key`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    });
    if (!response.ok) {
      const detail = await response.json().catch(() => ({}));
      modelError(detail.error || `HTTP ${response.status}`);
      return;
    }
  } catch (err) {
    console.error("saveProviderKey", err);
    modelError(err.message || i18n("text_failed"));
    return;
  }

  if (id === "openai") {
    alert(i18n("error_key_saved_restart", "agen stop && agen"));
  }

  const prefix = id === "compat" ? body.name.toLowerCase() : id;
  delete providerProbe[prefix];
  providerQuota = null;
  if (decisionIds.includes(prefix)) {
    selectProviderAdd();
    return;
  }
  selectProvider(prefix);
}

function codeButton(code) {
  const button = _("button.code", { type: "button" }, [
    _("span.material-symbols-outlined", "content_copy"),
    _("p", i18n("button_code", code)),
  ]);
  button.addEventListener("click", () => {
    navigator.clipboard.writeText(code).catch((err) => console.error("codeButton", err));
    const label = button.querySelector("p");
    label.textContent = i18n("text_copied");
    setTimeout(() => (label.textContent = i18n("button_code", code)), 1000);
  });
  return button;
}

function closeProviderOAuth() {
  if (modelStream) {
    modelStream.close();
    modelStream = null;
  }
  $("#oauth-popup")?.remove();
}

function openOAuthPopup(id, url = modelOAuth.url, hint = i18n("label_enter_code")) {
  $("#oauth-popup")?.remove();

  const cancel = _("button", { type: "button" }, i18n("text_cancel"));
  const open = _("button.submit", { type: "button" }, i18n("button_open_website"));
  const root = _("div.popup", [
    _("div.panel", [
      _("strong", i18n("title_sign_in", id)),
      _("p", hint),
      codeButton(modelOAuth.code),
      _("footer", [cancel, open]),
    ]),
  ]);
  root.id = "oauth-popup";

  open.addEventListener("click", () => window.open(url, "_blank", "noreferrer"));
  cancel.addEventListener("click", () => {
    closeProviderOAuth();
    modelOAuth.id = "";
    modelOAuth.code = "";
    refreshModel();
  });

  document.body.appendChild(root);
}

function openOAuthPastePopup(id) {
  $("#oauth-popup")?.remove();

  const field = _("input.code", {
    type: "text",
    autocomplete: "off",
    spellcheck: "false",
    placeholder: i18n("placeholder_paste"),
  });
  const status = _("p", i18n("hint_paste"));
  const cancel = _("button", { type: "button" }, i18n("text_cancel"));
  const open = _("button", { type: "button" }, i18n("button_open_website"));
  const send = _("button.submit", { type: "button" }, i18n("text_submit"));
  const root = _("div.popup", [
    _("div.panel", [
      _("strong", i18n("title_sign_in", id)),
      status,
      field,
      _("footer", [cancel, open, send]),
    ]),
  ]);
  root.id = "oauth-popup";

  const submit = async () => {
    const code = field.value.trim();
    if (!code) {
      return;
    }
    send.disabled = true;
    try {
      const response = await fetch(`${API}/v1/provider/${encodeURIComponent(id)}/oauth/code`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ code }),
      });
      const body = await response.json().catch(() => ({}));
      if (!response.ok) {
        status.textContent = body.error || i18n("error_code_rejected");
        send.disabled = false;
        return;
      }
      status.textContent = i18n("label_signing_in");
    } catch (err) {
      console.error("openOAuthPastePopup", err);
      status.textContent = i18n("text_failed");
      send.disabled = false;
    }
  };

  open.addEventListener("click", () => window.open(modelOAuth.url, "_blank", "noreferrer"));
  send.addEventListener("click", submit);
  field.addEventListener("keydown", (e) => {
    if (e.key === "Enter") {
      e.preventDefault();
      submit();
    }
  });
  cancel.addEventListener("click", () => {
    closeProviderOAuth();
    modelOAuth.id = "";
    modelOAuth.code = "";
    refreshModel();
  });

  document.body.appendChild(root);
  field.focus();
}

function startProviderOAuth(id) {
  closeProviderOAuth();
  modelOAuth.id = id;
  modelOAuth.code = "";
  modelOAuth.url = "";
  refreshModel();

  modelStream = new EventSource(`${API}/v1/provider/${encodeURIComponent(id)}/oauth`);
  modelStream.onmessage = function (e) {
    let event = {};
    try {
      event = JSON.parse(e.data);
    } catch (err) {
      console.error("startProviderOAuth", err);
      return;
    }

    if (event.device_url) {
      modelOAuth.code = event.user_code || "";
      openOAuthPopup(id, event.device_url, i18n("hint_device"));
      return;
    }
    if (event.url) {
      modelOAuth.url = event.url;
      modelOAuth.code = event.user_code || "";
      refreshModel();
      if (modelOAuth.code) {
        openOAuthPopup(id);
      } else {
        window.open(event.url, "_blank", "noreferrer");
        if (id === "grok-oauth") {
          openOAuthPastePopup(id);
        }
      }
      return;
    }
    if (!event.done) {
      return;
    }

    closeProviderOAuth();
    modelOAuth.id = "";
    modelOAuth.code = "";
    if (!event.ok) {
      modelError(event.error || i18n("error_oauth_failed"));
      refreshModel();
      return;
    }
      delete providerProbe[id];
    providerQuota = null;
    selectProvider(id);
  };
  modelStream.onerror = function () {
    closeProviderOAuth();
    modelOAuth.id = "";
    modelOAuth.code = "";
    refreshModel();
  };
}

function cancelModelFetch() {
  if (modelAbort) {
    modelAbort.abort();
    modelAbort = null;
  }
}

async function providerModelList(prefix) {
  const controller = new AbortController();
  cancelModelFetch();
  modelAbort = controller;

  try {
    const response = await fetch(`${API}/v1/provider/${encodeURIComponent(prefix)}/models`, {
      signal: controller.signal,
    });
    if (response.ok) {
      const body = await response.json();
      return { models: body.models || [], windows: body.windows || {} };
    }
    const detail = await response.json().catch(() => ({}));
    return { error: detail.error || `HTTP ${response.status}` };
  } catch (err) {
    if (err.name === "AbortError") {
      return { aborted: true };
    }
    console.error("providerModelList", err);
    return { error: err.message || "failed" };
  } finally {
    if (modelAbort === controller) {
      modelAbort = null;
    }
  }
}

async function saveProviderModels(prefix, models) {
  try {
    const response = await fetch(`${API}/v1/models`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ prefix: prefix, models: models }),
    });
    if (!response.ok) {
      const detail = await response.json().catch(() => ({}));
      modelError(detail.error || `HTTP ${response.status}`);
    }
  } catch (err) {
    console.error("saveProviderModels", err);
    modelError(err.message || i18n("text_failed"));
  }
  refreshModel();
}

function tokenText(value) {
  if (value >= 1000000) {
    return `${Math.round(value / 1000000)}M`;
  }
  if (value >= 1000) {
    return `${Math.round(value / 1000)}K`;
  }
  return String(value);
}

function windowText(window) {
  if (!window) {
    return "";
  }
  const parts = [];
  if (window.in > 0) {
    parts.push(tokenText(window.in));
  }
  if (window.out > 0) {
    parts.push(tokenText(window.out));
  }
  return parts.join("/");
}

const ROUTING_KINDS = ["dispatcher", "summary", "decision", "image", "stt", "tts"];

let modelRouted = {};

function filterFlags(filter) {
  return Object.fromEntries(MODEL_GROUPS.map((name) => [name, name === filter ? "1" : "0"]));
}

function providerCard(prefix, label, total, picked) {
  return Object.assign(
    {
      id: prefix,
      label: label || prefix,
      count: total === 1 ? i18n("label_count_one", total) : i18n("label_count", total),
      selected: prefix === picked ? "1" : "0",
    },
    quotaFields(prefix),
  );
}

function catalogCard(provider, added) {
  const method = Object.keys(provider.methods || {})[0] || "";
  const pages = provider.console || [];
  const submitLabel = added ? i18n("text_renew") : method === "oauth" ? i18n("text_login") : i18n("text_add");
  let hint = "";
  if (method !== "oauth" && pages.includes("key")) {
    hint = "key";
  } else if (method === "oauth" && pages.includes("plan")) {
    hint = "plan";
  } else if (method === "custom") {
    hint = "custom";
  }
  let form = method === "oauth" ? "oauth" : "api_key";
  if (provider.id === "claude-code") {
    form = "claude";
  } else if (method === "oauth" && modelOAuth.id === provider.id) {
    form = "waiting";
  } else if (method === "custom") {
    form = "custom";
  } else if (provider.id === "cloudflare") {
    form = "cloudflare";
  }
  return {
    id: provider.id,
    label: provider.label,
    added: added ? "1" : "0",
    hint: hint,
    keyPrefix: i18n("label_create_key_prefix", provider.label),
    keyUrl: providerConsoleLink(provider.id, "key"),
    planPrefix: i18n("label_subscribe_prefix", provider.label),
    planUrl: providerConsoleLink(provider.id, "plan"),
    form: form,
    submitLabel: submitLabel,
  };
}

function catalogData() {
  const visible = modelCatalog.filter((item) => !item.hidden && matchModelFilter(item, modelFilterValue));
  const cards = [];
  for (const group of MODEL_GROUPS) {
    for (const provider of visible.filter((item) => providerGroup(item, providerMethod(modelCatalog, item.id)) === group)) {
      cards.push(catalogCard(provider, modelAdded.includes(provider.id)));
    }
  }
  return { filters: filterFlags(modelFilterValue), catalog: cards };
}

function routingOptions(options) {
  return options.map((name) => ({ value: name }));
}

async function audioOptions() {
  try {
    const response = await fetch(`${API}/v1/model/audio`);
    if (response.ok) {
      return (await response.json()) || {};
    }
  } catch (err) {
    console.error("audioOptions", err);
  }
  return {};
}

function modelInitData(params) {
  const target = params.target || "";
  return {
    view: target ? "provider" : "add",
    addSelected: target ? "0" : "1",
    provider: target,
    pickLabel: i18n("label_pick_models", target),
    providers: [],
    emptyProviders: [],
    hasEmpty: false,
    filters: filterFlags(modelFilterValue),
    catalog: [],
    routing: Object.fromEntries(ROUTING_KINDS.map((kind) => [kind, []])),
    priority: [],
    pmState: "loading",
    pmFailure: { text: "", login: false, remove: false, link: "", linkLabel: "", actions: false },
    pmItems: [],
    pmFilterHint: "",
  };
}

async function loadModelPage(params) {
  const registering = registeredModels();
  pageApply(loadModelSettings(registering));

  const [catalog, registered, keys] = await Promise.all([providerCatalog(), registering, storedKeys()]);

  const active = [];
  for (const provider of catalog) {
    if (provider.logged_in || keys.includes(providerKeyName(provider.id))) {
      active.push(provider.id);
    }
  }
  for (const id of registered) {
    const prefix = modelPrefix(id);
    if (prefix && !active.includes(prefix)) {
      active.push(prefix);
    }
  }
  const order = catalog.map((provider) => provider.id);
  const prefixes = order.filter((id) => active.includes(id)).concat(active.filter((id) => !order.includes(id)));
  const label = Object.fromEntries(catalog.map((provider) => [provider.id, provider.label]));
  const count = (prefix) => registered.filter((id) => modelPrefix(id) === prefix).length;
  const sideIds = prefixes.filter((id) => !decisionIds.includes(id));
  const picked = sideIds.includes(params.target || "") ? params.target : "";

  modelCatalog = catalog;
  modelAdded = prefixes;

  if (picked) {
    pageReady.then(() => loadProviderModels(picked, registered));
  }
  if (!providerQuota) {
    pageReady.then(fetchProviderQuota).then(() => {
      pageApp.data.providers = pageApp.data.providers.map((one) => Object.assign({}, one, quotaFields(one.id)));
      pageApp.data.emptyProviders = pageApp.data.emptyProviders.map((one) => Object.assign({}, one, quotaFields(one.id)));
    });
  }

  return Object.assign(catalogData(), {
    view: picked ? "provider" : "add",
    addSelected: picked ? "0" : "1",
    provider: picked,
    pickLabel: i18n("label_pick_models", picked),
    providers: sideIds.filter((id) => count(id) > 0).map((id) => providerCard(id, label[id], count(id), picked)),
    emptyProviders: sideIds.filter((id) => count(id) === 0).map((id) => providerCard(id, label[id], 0, picked)),
    hasEmpty: sideIds.some((id) => count(id) === 0),
  });
}

async function loadModelSettings(registering) {
  const [registered, routing, priority, audio] = await Promise.all([registering, modelRouting(), modelPriority(), audioOptions()]);

  modelRouted = {
    dispatcher: routing.dispatcher,
    summary: routing.summary,
    decision: routing.decision,
    image: routing.image,
    stt: routing.stt,
    tts: routing.tts,
  };

  return {
    routing: {
      dispatcher: routingOptions(registered),
      summary: routingOptions(registered),
      decision: routingOptions(routing.decisionOptions),
      image: routingOptions(routing.imageOptions),
      stt: routingOptions(audio.stt_options || []),
      tts: routingOptions(audio.tts_options || []),
    },
    priority: priority.names.map((name, rank) => ({
      name: name,
      rank: String(rank),
      rankText: rank === priority.names.length - 1 && priority.names.length > 1 ? i18n("label_final", `#${rank + 1}`) : `#${rank + 1}`,
      tier: priority.tiers[name] || "",
      tierText: tierLabel(priority.tiers[name] || ""),
    })),
  };
}

function quotaFields(prefix) {
  const quota = quotaLabel((providerQuota || {})[prefix]);
  return { quota: quota ? quota.text : "", quotaState: quota ? quota.state : "" };
}

async function refreshModel() {
  if (!pageApp) {
    return;
  }
  Object.assign(pageApp.data, await loadModelPage(praseURL()));
}

function setModelFilter(value) {
  if (!MODEL_GROUPS.includes(value)) {
    return;
  }
  modelFilterValue = value;
  Object.assign(pageApp.data, catalogData());
}

function syncRoutingSelects() {
  for (const kind of ROUTING_KINDS) {
    const select = document.querySelector(`#model-routing select[data-kind="${kind}"]`);
    if (!select) {
      continue;
    }
    const value = modelRouted[kind] || "";
    select.value = [...select.options].some((one) => one.value === value) ? value : "";
  }
}

let priorityDrag = -1;

function priorityRows() {
  return document.querySelectorAll("#model-priority div.routing");
}

function priorityDragStart(row, e) {
  priorityDrag = Number(row.dataset.rank);
  row.dataset.dragging = "1";
  e.dataTransfer.effectAllowed = "move";
  e.dataTransfer.setData("text/plain", row.dataset.rank);
}

function priorityDragEnd() {
  priorityDrag = -1;
  for (const one of priorityRows()) {
    delete one.dataset.dragging;
    delete one.dataset.drop;
  }
}

function priorityDragOver(row, e) {
  const rank = Number(row.dataset.rank);
  if (priorityDrag === -1 || priorityDrag === rank) {
    return;
  }
  e.preventDefault();
  e.stopPropagation();
  e.dataTransfer.dropEffect = "move";
  row.dataset.drop = priorityDrag < rank ? "below" : "above";
}

function priorityDrop(row, e) {
  e.preventDefault();
  e.stopPropagation();
  const rank = Number(row.dataset.rank);
  const from = priorityDrag === -1 ? Number(e.dataTransfer.getData("text/plain")) : priorityDrag;
  delete row.dataset.drop;
  if (Number.isNaN(from) || from === rank) {
    return;
  }
  const next = pageApp.data.priority.map((one) => one.name);
  const [one] = next.splice(from, 1);
  next.splice(rank, 0, one);
  saveModelPriority(next);
}

async function pickModelTier(name) {
  const { tiers, tierOptions } = await modelPriority();
  openTierPicker(name, tiers[name] || "", tierOptions);
}

let providerModelNames = [];
let providerModelActive = [];
let providerModelWindows = {};
let providerModelQuery = "";

function providerModelItems() {
  return providerModelNames
    .filter((name) => name.toLowerCase().includes(providerModelQuery))
    .map((name) => ({
      name: name,
      checked: providerModelActive.includes(name),
      window: windowText(providerModelWindows[name]),
    }));
}

async function loadProviderModels(prefix, registered) {
  const probe = await probeProvider(prefix);
  if (probe.aborted) {
    return;
  }
  if (!probe.ok) {
    const failure = providerFailure(prefix, providerMethod(modelCatalog, prefix), probe.error, providerConsolePages(modelCatalog, prefix));
    pageApp.data.pmFailure = {
      text: failure.text,
      login: Boolean(failure.login),
      remove: Boolean(failure.remove),
      link: failure.link || "",
      linkLabel: failure.linkLabel || "",
      actions: Boolean(failure.login || failure.remove || failure.link),
    };
    pageApp.data.pmState = "failed";
    return;
  }

  providerModelActive = (registered || []).filter((id) => modelPrefix(id) === prefix).map((id) => id.slice(prefix.length + 1));
  providerModelNames = probe.models.slice().sort();
  for (const name of providerModelActive) {
    if (!providerModelNames.includes(name)) {
      providerModelNames.push(name);
    }
  }
  providerModelWindows = probe.windows || {};
  pageApp.data.pmFilterHint = i18n("placeholder_filter_models", providerModelNames.length);
  pageApp.data.pmItems = providerModelItems();
  pageApp.data.pmState = providerModelNames.length === 0 ? "empty" : "list";
}

function filterProviderModels(query) {
  providerModelQuery = query.trim().toLowerCase();
  pageApp.data.pmItems = providerModelItems();
}

function toggleProviderModel(name, on) {
  const prefix = pageApp.data.provider;
  const next = on ? providerModelActive.concat([name]) : providerModelActive.filter((item) => item !== name);
  saveProviderModels(prefix, next);
}

function providerCredentials(button) {
  const card = button.closest("section.provider");
  const read = (name) => ((card && card.querySelector(`input[name="${name}"]`)) || { value: "" }).value.trim();
  const id = button.dataset.id;
  if (id === "compat") {
    return { name: read("name"), url: read("url"), api_key: read("api_key") };
  }
  if (id === "cloudflare") {
    return { api_key: read("api_key"), account_id: read("account_id"), gateway_id: read("gateway_id") };
  }
  return { api_key: read("api_key") };
}

async function claudeLogin() {
  try {
    const response = await fetch(`${API}/v1/cmd/claude/login`, { method: "POST" });
    if (!response.ok) {
      const detail = await response.json().catch(() => ({}));
      alert(detail.error || `HTTP ${response.status}`);
    }
  } catch (err) {
    console.error("claudeLogin", err);
    alert(err.message || i18n("text_failed"));
  }
}
