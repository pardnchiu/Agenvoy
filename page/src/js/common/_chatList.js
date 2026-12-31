let currentSessionId = "";

let chatListRetry = 0;

const CHAT_MODE_COOKIE = "agenvoy_chat_mode";
const SESSION_PROMPT = "session prompt session=";

const otherTags = {
  cli: "TUI",
  tg: "TG",
  dc: "DC",
  temp: "TEMP",
};

function retryChatList() {
  clearTimeout(chatListRetry);
  chatListRetry = setTimeout(renderChatList, 3000);
}

async function renderChatList() {
  const dom = $("#left-tab-chat-list");
  if (!dom) {
    return;
  }

  let list = [];
  try {
    const response = await fetch(`${API}/v1/sessions`);
    if (!response.ok) {
      throw new Error(`HTTP ${response.status}`);
    }
    list = (await response.json()).sessions || [];
  } catch (err) {
    console.error("loadChatList", err);
    retryChatList();
    return;
  }
  clearTimeout(chatListRetry);

  dom.innerHTML = "";

  const pinned = pinChats();
  const frameChat = _("temp");
  const pinRows = new Map();

  for (const e of list) {
    const panel = document.querySelector(`section.chat > section[data-id="${e.id}"]`);
    if (panel) {
      panel.dataset.hint = e.self_id || e.id;
    }

    if (pinned.includes(e.id)) {
      pinRows.set(e.id, pinListItem(e.id, e.name || e.id, e.id.startsWith("chat-") ? "" : otherTags[e.id.split("-")[0]] || ""));
      continue;
    }
    if (e.id.startsWith("chat-")) {
      frameChat.appendChild(chatListItem(e.id, e.name || e.id));
      continue;
    }
    const tag = otherTags[e.id.split("-")[0]];
    if (tag) {
      frameChat.appendChild(chatListItem(e.id, e.name || e.id, tag));
    }
  }

  for (const id of pinned.slice().reverse()) {
    const row = pinRows.get(id);
    if (row) {
      frameChat.prepend(row);
    }
  }

  dom.appendChild(frameChat);
  filterChatList();

  const active = currentSessionId
    ? document.querySelector(`section.chats [data-id="${currentSessionId}"]`)
    : null;
  if (active) {
    const group = active.closest("details");
    if (group) {
      group.open = true;
    }
  }
}

function placeChatFirst(dom, row) {
  const pins = dom.querySelectorAll(":scope > div[data-pin]");
  if (pins.length) {
    pins[pins.length - 1].after(row);
  } else {
    dom.prepend(row);
  }
}

function raiseChat(text) {
  const sessionId = String(text || "").split(SESSION_PROMPT)[1] || "";
  if (!sessionId) {
    return false;
  }

  const dom = $("#left-tab-chat-list");
  const row = dom ? dom.querySelector(`:scope > div[data-id="${CSS.escape(sessionId)}"]`) : null;
  if (!row) {
    renderChatList();
    return true;
  }
  if (row.dataset.pin === undefined) {
    placeChatFirst(dom, row);
  }
  return true;
}

function setChatListMode(mode) {
  writeCookie(CHAT_MODE_COOKIE, mode);
  filterChatList();
}

function filterChatList() {
  const input = $("#left-tab-chat-search");
  const keyword = input ? input.value.trim().toLowerCase() : "";
  const mode = readCookie(CHAT_MODE_COOKIE) === "all" ? "all" : "chat";
  for (const button of document.querySelectorAll("#left-tab-chat-mode > button")) {
    button.dataset.selected = button.dataset.mode === mode ? 1 : 0;
  }
  for (const row of document.querySelectorAll("#left-tab-chat-list > div")) {
    const hidden = (mode === "chat" && row.dataset.tag) || (keyword && !row.dataset.name.includes(keyword));
    row.style.display = hidden ? "none" : "";
  }
}

function rowActionItem(icon, label, style, action) {
  const props = { type: "button", title: label, "aria-label": label };
  if (style) {
    props.class = style;
  }

  const dom = _("button", props, [_("span.material-symbols-outlined", icon)]);
  dom.addEventListener("click", function (e) {
    e.preventDefault();
    e.stopPropagation();
    action();
  });
  return dom;
}

function pinListItem(sessionId, title, tag) {
  const standalone = Boolean(PAGE_GROUPS[praseURL().page]);
  const link = getLink(standalone && isWide() ? { page: "chat" } : { page: "chat", chat: sessionId });
  const body = [
    _("a", { href: link }, [_("span.tag.pin", "PIN"), _("span", title)]),
    _("div.actions", [
      rowActionItem("keep_off", i18n("text_unpin"), "", () => removePinChat(sessionId)),
      rowActionItem("delete", i18n("text_delete"), "remove", function () {
        if (confirm(i18n("confirm_delete", title))) {
          deleteChat(sessionId);
        }
      }),
    ]),
  ];

  return _(
    "div",
    {
      "data-id": sessionId,
      "data-name": title.toLowerCase(),
      "data-pin": standalone ? 0 : 1,
      "data-tag": tag,
      "data-selected": sessionId === currentSessionId ? 1 : 0,
    },
    body,
  );
}

function chatListItem(sessionId, title, tag) {
  const actions = _("div.actions", [
    rowActionItem("keep", i18n("text_pin"), "", () => addPinChat(sessionId)),
    rowActionItem("delete", i18n("text_delete"), "remove", function () {
      if (confirm(i18n("confirm_delete", title))) {
        deleteChat(sessionId);
      }
    }),
  ]);

  return _(
    "div",
    {
      "data-id": sessionId,
      "data-name": title.toLowerCase(),
      "data-tag": tag || "",
      "data-selected": sessionId === currentSessionId ? 1 : 0,
    },
    [
      _(
        "a",
        { href: getLink({ page: "chat", chat: sessionId }) },
        tag ? [_(`span.tag.${tag.toLowerCase()}`, tag), _("span", title)] : title,
      ),
      actions,
    ],
  );
}

async function deleteChat(sessionId) {
  try {
    const response = await fetch(`${API}/v1/session/${encodeURIComponent(sessionId)}`, {
      method: "DELETE",
    });
    if (!response.ok) {
      const detail = await response.json().catch(() => ({}));
      alert(detail.error || `HTTP ${response.status}`);
      return;
    }
  } catch (err) {
    console.error("deleteChat", err);
    alert(err.message || i18n("text_failed"));
    return;
  }

  const unpinned = unpinChat(sessionId);

  const row = document.querySelector(`section.chats [data-id="${sessionId}"]`);
  if (row) {
    row.remove();
  }

  const open = new URL(window.location.href).searchParams.get("chat") || "";
  if (sessionId === currentSessionId || sessionId === open) {
    window.location.href = getLink({ page: "chat" });
    return;
  }
  if (unpinned) {
    window.location.reload();
  }
}
