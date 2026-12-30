const SESSION_ID = /^((chat|cli|temp)-[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}|(tg|dc)-[0-9a-f]{64})$/i;
const CONFIG_KEY = "webui_config";
const LEFT_TAB_WIDE = 1280;

function isWide() {
  return document.documentElement.clientWidth >= LEFT_TAB_WIDE;
}

const AUTO_SCROLL_SLACK = 64;
const PAGE_SIZE = 20;
const PIN_CHAT_MAX = 3;
const PIN_CHAT_SEED = [
  "cli-0ed57a60-d5b7-4fe4-bb14-939f91a8e185",
  "tg-83a827ab47b6551ec9b3ad721da92e7dc9676372f1406f2ae997677539c772d1",
  "chat-c09b3e4c-e66f-43fc-bc68-d5eae319ae5c",
];

function praseURL() {
  const url = new URL(window.location.href);
  const params = {};
  for (const [key, value] of url.searchParams) {
    params[key] = value;
  }
  const standalone = /^\/(monitor|config|features)(?:\/([^/]*))?\/?$/.exec(url.pathname);
  if (standalone) {
    params.page = standalone[1];
    params.tab = decodeURIComponent(standalone[2] || "");
  }
  return params;
}

function writeConfig(config) {
  try {
    localStorage.setItem(CONFIG_KEY, JSON.stringify(config));
  } catch (err) {
    console.error(err);
  }
}

function readConfig() {
  let config = null;

  try {
    config = JSON.parse(localStorage.getItem(CONFIG_KEY));
  } catch (err) {
    console.error(err);
    config = null;
  }

  if (typeof config !== "object" || config === null || Array.isArray(config)) {
    config = {};
  }

  if (config.left_tab_collapsed !== "1" && config.left_tab_collapsed !== "0") {
    config.left_tab_collapsed = "0";
    writeConfig(config);
  }

  if (typeof config.harness_enable !== "boolean") {
    config.harness_enable = false;
    writeConfig(config);
  }

  if (!Array.isArray(config.pin_chat)) {
    config.pin_chat = PIN_CHAT_SEED.slice();
    writeConfig(config);
  } else {
    const pinned = config.pin_chat.filter((id) => typeof id === "string" && id !== "").slice(0, PIN_CHAT_MAX);
    if (pinned.length !== config.pin_chat.length) {
      config.pin_chat = pinned;
      writeConfig(config);
    }
  }
  return config;
}

let activePins = [];

function setPinChats(list) {
  activePins = Array.isArray(list) ? list : [];
}

function pinChats() {
  return activePins;
}

async function prunePinChat(config) {
  if (!config.pin_chat.length) {
    return;
  }

  let list = [];
  try {
    const response = await fetch(`${API}/v1/sessions`);
    if (!response.ok) {
      return;
    }
    list = (await response.json()).sessions || [];
  } catch (err) {
    console.error("prunePinChat", err);
    return;
  }

  const alive = new Set(list.map((one) => one.id));
  const pinned = config.pin_chat.filter((id) => alive.has(id));
  if (pinned.length === config.pin_chat.length) {
    return;
  }

  config.pin_chat = pinned;
  writeConfig(config);
}

function addPinChat(sessionId) {
  if (!sessionId) {
    return;
  }

  const config = readConfig();
  if (config.pin_chat.includes(sessionId)) {
    return;
  }
  if (config.pin_chat.length >= PIN_CHAT_MAX) {
    alert(i18n("error_pin_limit", PIN_CHAT_MAX));
    return;
  }

  config.pin_chat.push(sessionId);
  writeConfig(config);
  window.location.reload();
}

function unpinChat(sessionId) {
  if (!sessionId) {
    return false;
  }

  const config = readConfig();
  const pinned = config.pin_chat.filter((id) => id !== sessionId);
  if (pinned.length === config.pin_chat.length) {
    return false;
  }

  config.pin_chat = pinned;
  writeConfig(config);
  return true;
}

function removePinChat(sessionId) {
  if (unpinChat(sessionId)) {
    window.location.href = getLink({ page: "chat", chat: sessionId });
  }
}

const listSelected = new WeakMap();

function scrollListSelection() {
  for (const list of document.querySelectorAll("div.list")) {
    const card = list.querySelector('[data-selected="1"]');
    if (!card || card.getClientRects().length === 0) {
      continue;
    }
    const key = card.dataset.name || card.getAttribute("name") || card.getAttribute("href") || card.textContent;
    if (listSelected.get(list) === key) {
      continue;
    }
    listSelected.set(list, key);
    card.scrollIntoView({ block: "center" });
  }
}

function watchListSelection() {
  let pending = false;
  new MutationObserver(() => {
    if (pending) {
      return;
    }
    pending = true;
    requestAnimationFrame(() => {
      pending = false;
      scrollListSelection();
    });
  }).observe(document.body, { subtree: true, childList: true, attributes: true, attributeFilter: ["data-selected"] });
}

const MODEL_AUTO = "auto";

function readCookie(key) {
  const hit = document.cookie.split("; ").find((one) => one.startsWith(key + "="));
  return hit ? decodeURIComponent(hit.slice(key.length + 1)) : "";
}

function writeCookie(key, value) {
  document.cookie = `${key}=${encodeURIComponent(value)}; path=/; max-age=31536000; samesite=lax`;
}

async function fetchModels() {
  try {
    const response = await fetch(`${API}/v1/models`);
    if (!response.ok) {
      return null;
    }
    return (await response.json()).models || [];
  } catch (err) {
    console.error("loadModelList", err);
    return null;
  }
}

function hasRealModel(list) {
  return Array.isArray(list) && list.some((name) => name !== MODEL_AUTO);
}

function compactToken(value) {
  if (value === null || value === undefined || value === "") {
    return "";
  }

  const number = Number(value);
  if (!Number.isFinite(number)) {
    return "";
  }

  if (number < 1_000) {
    return String(number);
  }
  if (number < 1_000_000) {
    return `${(number / 1_000).toFixed(1)}k`;
  }
  return `${(number / 1_000_000).toFixed(1)}m`;
}
