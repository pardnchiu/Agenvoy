const LINK_QUERY = ["period", "chat", "target", "offset", "hash", "item", "keyword", "from", "to"];
const PAGE_GROUPS = {
  monitor: ["usage", "history", "lessons", "details", "daemon"],
  config: ["model", "connector", "keychain", "system"],
  features: ["roles", "schedule", "tools", "skills", "hooks"],
};

const leftTab = {
  "New Chat": {
    icon: "add_comment",
    href: getLink({ page: "chat" }),
  },
  Roles: {
    icon: "contract",
    href: getLink({ page: "features", tab: "Roles" }),
  },
  Schedule: {
    icon: "schedule",
    href: getLink({ page: "features", tab: "Schedule" }),
  },
};

function localizeTabs() {
  const labels = {
    "New Chat": i18n("label_new_chat"),
    Roles: i18n("text_roles"),
    Schedule: i18n("text_schedule"),
  };
  for (const name of Object.keys(leftTab)) {
    leftTab[name].label = labels[name] || name;
  }
}

function markLeftTab(params) {
  const name =
    params.page === "features" ? params.tab : params.page === "monitor" ? "Monitor" : params.page === "config" ? "Config" : "";
  document
    .querySelectorAll("section.left-tab > section:not(.chats) > a[name], section.left-tab > footer > a[name]")
    .forEach((link) => {
      link.dataset.selected = name && (link.dataset.tab || "").toLowerCase() === name.toLowerCase() ? "1" : "0";
    });
}

function getLink(params) {
  const tab = String(params.tab || "").toLowerCase();
  const group = PAGE_GROUPS[params.page];
  const standalone = Boolean(group);
  const query = [];
  if (!standalone && params.page) {
    query.push(`page=${params.page}`);
  }
  if (!standalone && params.tab) {
    query.push(`tab=${params.tab}`);
  }
  for (const key of LINK_QUERY) {
    if (params[key]) {
      query.push(`${key}=${encodeURIComponent(params[key])}`);
    }
  }
  const path = standalone ? `/${params.page}/${tab || group[0]}` : "/";
  return query.length ? `${path}?${query.join("&")}` : path;
}

function usageLink(period, id) {
  return getLink({ page: "monitor", tab: "Usage", period: period, chat: id });
}

function historyLink(sessionId, offset) {
  const url = praseURL();
  const params = { page: "monitor", tab: "History" };
  if (sessionId) {
    params.target = sessionId;
  }
  if (offset > 0) {
    params.offset = offset;
  }
  for (const key of ["keyword", "from", "to"]) {
    if (url[key]) {
      params[key] = url[key];
    }
  }
  return getLink(params);
}

function detailsLink(sessionId, hash, item) {
  return getLink({ page: "monitor", tab: "Details", target: sessionId, hash: hash, item: item });
}
