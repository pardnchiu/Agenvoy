const DAEMON_PAGE_LINES = 100;
const DAEMON_LEVELS = ["info", "debug", "warn", "error"];
const DAEMON_SLOG = /\blevel=([A-Z]+)/;
const DAEMON_STDLOG = /^\d{4}\/\d{2}\/\d{2} \d{2}:\d{2}:\d{2} ([A-Z]+)\b/;
const DAEMON_SLOG_LINE = /^time=(\S+) level=[A-Z]+ msg=("(?:[^"\\]|\\.)*"|\S*) ?(.*)$/;
const DAEMON_STDLOG_LEVEL = /^(\d{4}\/\d{2}\/\d{2} \d{2}:\d{2}:\d{2}) [A-Z]+\b ?/;
const DAEMON_SCOPE = ["keyword", "from", "to"];

let daemonStart = 0;
let daemonSeq = 0;
let daemonScroll = null;
let daemonLoading = false;

function daemonDom() {
  return $("#daemon-log");
}

function daemonScope() {
  const params = praseURL();
  const query = new URLSearchParams();
  for (const key of DAEMON_SCOPE) {
    if (params[key]) {
      query.set(key, params[key]);
    }
  }
  const text = query.toString();
  return text ? `?${text}` : "";
}


function daemonQuery(before) {
  const params = praseURL();
  const query = new URLSearchParams(daemonScope());
  if (DAEMON_LEVELS.includes(params.target)) {
    query.set("level", params.target);
  }
  query.set("limit", DAEMON_PAGE_LINES);
  if (before !== undefined) {
    query.set("before", before);
  }
  return `?${query.toString()}`;
}

async function fetchDaemonPage(before) {
  try {
    const response = await fetch(`${API}/v1/daemon${daemonQuery(before)}`);
    if (response.ok) {
      return await response.json();
    }
  } catch (err) {
    console.error("fetchDaemonPage", err);
  }
  return null;
}

function daemonLevel(text) {
  const matched = DAEMON_SLOG.exec(text) || DAEMON_STDLOG.exec(text);
  if (!matched) {
    return "";
  }
  const level = matched[1].toLowerCase();
  return DAEMON_LEVELS.includes(level) ? level : "";
}

function daemonText(text) {
  const slog = DAEMON_SLOG_LINE.exec(text);
  if (slog) {
    let msg = slog[2];
    if (msg.startsWith('"')) {
      try {
        msg = JSON.parse(msg);
      } catch {
        msg = msg.slice(1, -1);
      }
    }
    return [slog[1].slice(0, 19), msg, slog[3]].filter(Boolean).join(" ");
  }
  return text.replace(DAEMON_STDLOG_LEVEL, "$1 ");
}

function daemonEntry(line) {
  daemonSeq += 1;
  return { id: String(daemonSeq), level: daemonLevel(line), text: daemonText(line) + "\n" };
}

function daemonEntries(content) {
  content = (content || "").replace(/\n+$/, "");
  return content ? content.split("\n").map(daemonEntry) : [];
}

function daemonInitData(params) {
  const target = DAEMON_LEVELS.includes(params.target) ? params.target : "all";
  return {
    target: target,
    keyword: params.keyword || "",
    ago: "",
    span: "",
    levels: Object.fromEntries(["all"].concat(DAEMON_LEVELS).map((name) => [name, name === target ? "1" : "0"])),
    lines: [],
    more: false,
  };
}

async function loadDaemonPage() {
  const page = await fetchDaemonPage();
  daemonStart = page ? page.start || 0 : 0;
  daemonScroll = { bottom: true };
  return { lines: page ? daemonEntries(page.content) : [], more: page ? Boolean(page.more) : false };
}

async function loadMoreDaemon() {
  const dom = daemonDom();
  if (!dom || daemonStart <= 0 || daemonLoading) {
    return;
  }
  daemonLoading = true;
  const page = await fetchDaemonPage(daemonStart);
  daemonLoading = false;
  if (!page) {
    return;
  }
  daemonScroll = { keep: dom.scrollHeight - dom.scrollTop };
  daemonStart = page.start || 0;
  pageApp.data.lines = daemonEntries(page.content).concat(pageApp.data.lines);
  pageApp.data.more = Boolean(page.more);
}

function appendDaemonLog(level, text, time) {
  const dom = daemonDom();
  if (!dom || !text || !pageApp) {
    return false;
  }
  if (daemonScope()) {
    return true;
  }
  if (dom.scrollHeight - dom.scrollTop - dom.clientHeight < AUTO_SCROLL_SLACK) {
    daemonScroll = { bottom: true };
  }
  const line = `time=${time || new Date().toISOString()} level=${(level || "INFO").toUpperCase()} msg="${text}"`;
  pageApp.data.lines = pageApp.data.lines.concat([daemonEntry(line)]);
  return true;
}

function scrollDaemonLog() {
  const dom = daemonDom();
  if (!dom || !daemonScroll) {
    return;
  }
  dom.scrollTop = daemonScroll.bottom ? dom.scrollHeight : dom.scrollHeight - daemonScroll.keep;
  daemonScroll = null;
}
