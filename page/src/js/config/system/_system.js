async function systemConfig() {
  try {
    const response = await fetch(`${API}/v1/config/system`);
    if (response.ok) {
      return await response.json();
    }
  } catch (err) {
    console.error("systemConfig", err);
  }
  return { reply_lang: "auto", languages: [] };
}

async function startupConfig() {
  try {
    const response = await fetch(`${API}/v1/config/startup`);
    if (response.ok) {
      return ((await response.json()) || {}).enabled === true;
    }
  } catch (err) {
    console.error("startupConfig", err);
  }
  return false;
}

async function officialGuideConfig() {
  try {
    const response = await fetch(`${API}/v1/config/official_guide`);
    if (response.ok) {
      return ((await response.json()) || {}).enabled === true;
    }
  } catch (err) {
    console.error("officialGuideConfig", err);
  }
  return false;
}

async function computerUseConfig() {
  try {
    const response = await fetch(`${API}/v1/config/computer_use`);
    if (response.ok) {
      return (await response.json()) || {};
    }
  } catch (err) {
    console.error("computerUseConfig", err);
  }
  return {};
}

async function securityConfig() {
  try {
    const response = await fetch(`${API}/v1/config/security`);
    if (response.ok) {
      return await response.json();
    }
  } catch (err) {
    console.error("securityConfig", err);
  }
  return null;
}

async function outputDirConfig() {
  try {
    const response = await fetch(`${API}/v1/config/output_dir`);
    if (response.ok) {
      return (await response.json()) || {};
    }
  } catch (err) {
    console.error("outputDirConfig", err);
  }
  return {};
}

async function openOutputDir() {
  const dir = await outputDirConfig();
  const path = (dir.resolved || dir.output_dir || "").trim();
  if (!path) {
    return;
  }

  try {
    const response = await fetch(`${API}/v1/file/open?path=${encodeURIComponent(path)}`);
    if (!response.ok) {
      const detail = await response.json().catch(() => ({}));
      alert(detail.error || `HTTP ${response.status}`);
    }
  } catch (err) {
    console.error("openOutputDir", err);
    alert(err.message || i18n("text_failed"));
  }
}

const SYSTEM_SELECTS = ["startup", "replyLang", "officialGuide", "computerUse", "commandNetwork", "hookNetwork", "lanAccess", "adminChannel"];

function systemInitData() {
  return {
    startup: "disabled",
    replyLang: "auto",
    languages: [],
    officialGuide: "disabled",
    computerUse: "disabled",
    computerSupported: false,
    computerBusy: false,
    commandNetwork: "enabled",
    hookNetwork: "enabled",
    lanAccess: "disabled",
    lanAllowlist: "",
    lanEnabled: false,
    outputDir: "",
    outputHint: "~/Downloads",
    telegram: { enabled: false, status: "" },
    discord: { enabled: false, status: "" },
    adminShow: false,
    adminChannel: "",
    adminOptions: [],
    update: { show: false, title: i18n("text_update"), version: "", release: "", available: false, busy: false },
  };
}

function flag(on) {
  return on ? "enabled" : "disabled";
}

async function updateData() {
  const detail = await systemUpdateInfo();
  const available = hasNewVersion(detail);
  renderUpdateEntry(available, detail.latest);
  return {
    update: {
      show: available,
      title: detail.ok && detail.latest ? i18n("title_update_version", detail.latest) : i18n("text_update"),
      version: detail.ok ? detail.version : i18n("label_latest_unavailable", detail.version || i18n("text_unknown")),
      release: detail.ok && detail.latest ? RELEASE_TAG_URL + encodeURIComponent(detail.latest) : "",
      available: detail.ok && available,
      busy: false,
    },
  };
}

async function loadSystemPage() {
  pageApply(systemConfig().then(languageData));
  pageApply(startupConfig().then((on) => ({ startup: flag(on) })));
  pageApply(officialGuideConfig().then((on) => ({ officialGuide: flag(on) })));
  pageApply(computerUseData());
  pageApply(
    securityConfig().then((security) => ({
      commandNetwork: flag(security && security.command_network),
      hookNetwork: flag(security && security.hook_network),
      lanAccess: flag(security && security.lan_access),
      lanAvailable: Boolean(security && security.lan_available),
      lanAllowlist: ((security && security.lan_allowlist) || []).join(", "),
      lanEnabled: Boolean(security && security.lan_access),
    })),
  );
  pageApply(outputDirConfig().then((dir) => ({ outputDir: dir.output_dir || "", outputHint: dir.resolved || "~/Downloads" })));
  pageApply(channelData());
  pageApply(updateData());
  return {};
}

async function computerUseData() {
  const detail = await computerUseConfig();
  return {
    computerUse: flag(detail.enabled === true),
    computerSupported: detail.supported === true,
    computerBusy: detail.busy === true,
  };
}

function languageData(config) {
  const current = config.reply_lang || "auto";
  const languages = (config.languages || []).map((one) => ({ code: one.code, label: one.label || one.code }));
  if (!languages.some((one) => one.code === current)) {
    languages.push({ code: current, label: current });
  }
  return { replyLang: current, languages: languages };
}

async function refreshSystem() {
  Object.assign(pageApp.data, await loadSystemPage());
}

function syncSystemSelects() {
  for (const name of SYSTEM_SELECTS) {
    const select = document.querySelector(`#system-form select[data-bind="${name}"]`);
    if (select && select.value !== pageApp.data[name]) {
      select.value = pageApp.data[name];
      if (select.selectedIndex < 0) {
        select.selectedIndex = 0;
      }
    }
  }
}

async function postSystem(path, body) {
  try {
    const response = await fetch(`${API}${path}`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    });
    if (!response.ok) {
      const detail = await response.json().catch(() => ({}));
      alert(detail.error || `HTTP ${response.status}`);
      return false;
    }
    return true;
  } catch (err) {
    console.error("postSystem", path, err);
    alert(err.message || i18n("text_failed"));
    return false;
  }
}

async function saveSystemSelect(name, value) {
  if (name === "lanAccess" && value === "enabled") {
    openLanPopup();
    return;
  }
  const request = {
    startup: ["/v1/config/startup", { enable: value === "enabled" }],
    officialGuide: ["/v1/config/official_guide", { enable: value === "enabled" }],
    computerUse: ["/v1/config/computer_use", { enable: value === "enabled" }],
    commandNetwork: ["/v1/config/security", { command_network: value === "enabled" }],
    hookNetwork: ["/v1/config/security", { hook_network: value === "enabled" }],
    lanAccess: ["/v1/config/security", { lan_access: value === "enabled" }],
    replyLang: ["/v1/config/system", { reply_lang: value }],
  }[name];
  if (!request) {
    return;
  }
  if (name === "computerUse") {
    pageApp.data.computerBusy = true;
  }
  const ok = await postSystem(request[0], request[1]);
  if (ok && name === "replyLang") {
    window.location.reload();
    return;
  }
  refreshSystem();
}

async function saveSystemOutput() {
  await postSystem("/v1/config/output_dir", { output_dir: pageApp.data.outputDir.trim() });
  refreshSystem();
}

function splitLanAllowlist(text) {
  return text.split(/[\s,;，、]+/).filter(Boolean);
}

async function saveLanAllowlist() {
  if (await postSystem("/v1/config/security", { lan_allowlist: splitLanAllowlist(pageApp.data.lanAllowlist) })) {
    refreshSystem();
  }
}

function openLanPopup() {
  $("#lan-popup")?.remove();

  const field = _("input.code", {
    type: "text",
    autocomplete: "off",
    spellcheck: "false",
    placeholder: "192.168.1.20, 10.79.89.0/24",
  });
  field.value = pageApp.data.lanAllowlist;
  const cancel = _("button", { type: "button" }, i18n("text_cancel"));
  const enable = _("button.submit", { type: "button" }, i18n("text_enable"));
  const root = _("div.popup", [
    _("div.panel", [
      _("strong", i18n("title_lan_allowlist")),
      _("p", i18n("hint_lan_access")),
      _("p", i18n("hint_lan_allowlist")),
      field,
      _("footer", [cancel, enable]),
    ]),
  ]);
  root.id = "lan-popup";

  const close = () => {
    root.remove();
    syncSystemSelects();
  };
  const submit = async () => {
    enable.disabled = true;
    const ok = await postSystem("/v1/config/security", { lan_access: true, lan_allowlist: splitLanAllowlist(field.value) });
    enable.disabled = false;
    if (ok) {
      root.remove();
      refreshSystem();
    }
  };
  cancel.addEventListener("click", close);
  enable.addEventListener("click", submit);
  field.addEventListener("keydown", (e) => {
    if (e.key === "Enter" && !e.isComposing) {
      e.preventDefault();
      submit();
    }
  });
  root.addEventListener("click", (e) => {
    if (e.target === root) close();
  });

  document.body.appendChild(root);
  field.focus();
}

async function runSystemUpdate() {
  const detail = await systemUpdateInfo();
  if (detail.ok && !hasNewVersion(detail)) {
    Object.assign(pageApp.data, await updateData());
    return;
  }
  const target = detail.ok ? `${detail.version} → ${detail.latest}` : i18n("label_latest_release");
  if (!confirm(i18n("confirm_install", target))) {
    return;
  }
  pageApp.data.update = Object.assign({}, pageApp.data.update, { busy: true });
  try {
    const response = await fetch(`${API}/v1/cmd/update`, { method: "POST" });
    if (response.ok) {
      return;
    }
    const body = await response.json().catch(() => ({}));
    alert(body.error || `HTTP ${response.status}`);
  } catch (err) {
    console.error("runSystemUpdate", err);
    alert(err.message || i18n("text_failed"));
  }
  pageApp.data.update = Object.assign({}, pageApp.data.update, { busy: false });
}
