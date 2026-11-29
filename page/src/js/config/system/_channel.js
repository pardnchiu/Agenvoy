const CHANNEL_SPEC = {
  telegram: { label: "Telegram", path: "/v1/channel/telegram", prefix: "tg" },
  discord: { label: "Discord", path: "/v1/channel/discord", prefix: "dc" },
  line: { label: "LINE", path: "/v1/channel/line", prefix: "ln", secret: true },
};

function channelError(text) {
  alert(text);
}

async function channelStatus() {
  try {
    const response = await fetch(`${API}/v1/channel`);
    if (response.ok) {
      return await response.json();
    }
  } catch (err) {
    console.error("channelStatus", err);
  }
  return {};
}

async function channelChats(kind) {
  try {
    const response = await fetch(`${API}/v1/channel/${encodeURIComponent(kind)}/chats`);
    if (response.ok) {
      return (await response.json()).chats || [];
    }
  } catch (err) {
    console.error("channelChats", err);
  }
  return [];
}

async function openChannelPopup(kind) {
  const spec = CHANNEL_SPEC[kind];
  if (!spec) {
    return;
  }

  const list = _("div.list");
  const disable = _("button.remove", { type: "button" }, i18n("text_disable"));
  const cancel = _("button", { type: "button" }, i18n("text_close"));
  const root = _("div.popup", [
    _("div.panel", [
      _("strong", i18n("label_authorized_chats", spec.label)),
      _("p", i18n("hint_verified")),
      list,
      _("footer", [cancel, disable]),
    ]),
  ]);
  root.id = "channel-popup";

  const close = () => root.remove();
  cancel.addEventListener("click", close);
  disable.addEventListener("click", () => {
    close();
    disableChannel(kind);
  });
  root.addEventListener("click", (e) => {
    if (e.target === root) close();
  });

  document.body.appendChild(root);

  const chats = await channelChats(kind);
  if (chats.length === 0) {
    list.appendChild(_("p.empty", i18n("label_chats_empty")));
    return;
  }

  for (const chat of chats) {
    const revoke = _("button.remove", { type: "button" }, i18n("text_revoke"));
    revoke.addEventListener("click", async () => {
      close();
      await revokeChannelChat(kind, chat);
    });
    list.appendChild(_("div.row", [_("p", `${chat.name || chat.id} · ${chat.id}`), revoke]));
  }
}

async function revokeChannelChat(kind, chat) {
  if (!confirm(i18n("confirm_revoke", chat.name || chat.id))) {
    return;
  }

  try {
    const response = await fetch(`${API}/v1/channel/${encodeURIComponent(kind)}/chat`, {
      method: "DELETE",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ id: chat.id }),
    });
    if (!response.ok) {
      const detail = await response.json().catch(() => ({}));
      channelError(detail.error || `HTTP ${response.status}`);
      return;
    }
  } catch (err) {
    console.error("revokeChannelChat", err);
    channelError(err.message || i18n("text_failed"));
    return;
  }
  refreshSystem();
}

async function sendChannel(kind, action, token, secret) {
  const spec = CHANNEL_SPEC[kind];
  if (!spec) {
    return;
  }

  const body = { action: action };
  if (token) {
    body.token = token;
  }
  if (secret) {
    body.secret = secret;
  }

  try {
    const response = await fetch(`${API}${spec.path}`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    });
    if (!response.ok) {
      const detail = await response.json().catch(() => ({}));
      channelError(detail.error || `HTTP ${response.status}`);
      return;
    }
  } catch (err) {
    console.error("sendChannel", err);
    channelError(err.message || i18n("text_failed"));
    return;
  }
  refreshSystem();
}

function enableChannel(kind, token, secret) {
  if (!token) {
    channelError(i18n("error_token_required"));
    return;
  }
  if (CHANNEL_SPEC[kind] && CHANNEL_SPEC[kind].secret && !secret) {
    channelError(i18n("error_secret_required"));
    return;
  }
  sendChannel(kind, "enable", token, secret);
}

function disableChannel(kind) {
  const spec = CHANNEL_SPEC[kind];
  if (!spec || !confirm(i18n("confirm_disable", spec.label))) {
    return;
  }
  sendChannel(kind, "disable", "");
}

function channelCard(kind, state, admin) {
  const prefix = CHANNEL_SPEC[kind].prefix;
  const count = (admin.chats || []).filter((chat) => chat.type === prefix).length;
  return {
    enabled: state.enabled === true,
    status: state.enabled ? i18n("label_status", state.username || i18n("label_connecting"), count) : "",
  };
}

async function channelData() {
  const status = await channelStatus();
  const admin = status.admin || {};
  const current = admin.channel || "";
  const options = (admin.chats || []).map((chat) => ({ value: chat.value, label: `${chat.name || chat.id} · ${chat.type} · ${chat.id}` }));
  if (current !== "" && !admin.authorized) {
    options.push({ value: current, label: i18n("label_not_authorized", current) });
  }
  return {
    telegram: channelCard("telegram", status.telegram || {}, admin),
    discord: channelCard("discord", status.discord || {}, admin),
    line: channelCard("line", status.line || {}, admin),
    adminShow: Object.keys(CHANNEL_SPEC).some((kind) => (status[kind] || {}).enabled === true),
    adminChannel: current,
    adminOptions: options,
  };
}

async function saveAdminChannel(value) {
  await postSystem("/v1/channel/admin", { value: value });
  refreshSystem();
}

function channelToken(button) {
  const input = button.closest("div.row").querySelector('input:not([data-field="secret"])');
  return input ? input.value.trim() : "";
}

function channelSecret(button) {
  const input = button.closest("div.row").querySelector('input[data-field="secret"]');
  return input ? input.value.trim() : "";
}
