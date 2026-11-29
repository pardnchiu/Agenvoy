const HISTORY_PAGE_SIZE = 20;

function historyMatch(task, from, to) {
  if (!from && !to) {
    return true;
  }
  const at = new Date(task.end_at);
  if (Number.isNaN(at.getTime())) {
    return false;
  }
  const stamp = daemonStamp(at);
  return (!from || stamp >= from) && (!to || stamp < to);
}

async function historyTasks(sessionId, keyword) {
  const query = keyword ? `?keyword=${encodeURIComponent(keyword)}` : "";
  try {
    const response = await fetch(`${API}/v1/session/${encodeURIComponent(sessionId)}/task/history${query}`);
    if (response.ok) {
      const tasks = (await response.json()).tasks || [];
      for (const task of tasks) {
        task.session = sessionId;
      }
      return tasks;
    }
  } catch (err) {
    console.error("historyTasks", err);
  }
  return [];
}

async function historyAllTasks(sessions, keyword) {
  const groups = await Promise.all(sessions.filter((one) => one && one.id).map((one) => historyTasks(one.id, keyword)));
  return groups.flat().sort((a, b) => new Date(b.end_at) - new Date(a.end_at));
}

function historyInitData(params) {
  const sessionId = params.target || "";
  return {
    keyword: params.keyword || "",
    ago: "",
    span: "",
    allHref: historyLink("", 0),
    allSelected: sessionId === "" ? "1" : "0",
    sessions: [],
    entries: [],
    empty: false,
    pager: pagerData(0, HISTORY_PAGE_SIZE, 0, (at) => historyLink(sessionId, at)),
  };
}

async function loadHistoryPage(params) {
  const sessionId = params.target || "";
  const sessionsLoading = fetchUsageSessions();
  pageApply(historyContent(params, sessionsLoading));
  const sessions = await sessionsLoading;
  return { sessions: sessionCards(sessions, (id) => historyLink(id, 0), sessionId) };
}

async function historyContent(params, sessionsLoading) {
  const sessionId = params.target || "";
  const keyword = params.keyword || "";
  const [all, sessions] = await Promise.all([
    sessionId ? historyTasks(sessionId, keyword) : sessionsLoading.then((list) => historyAllTasks(list, keyword)),
    sessionsLoading,
  ]);
  const label = {};
  for (const one of sessions) {
    if (one && one.id) {
      label[one.id] = one.name || one.id;
    }
  }

  const tasks = all.filter((task) => historyMatch(task, params.from || "", params.to || ""));
  const offset = Number(params.offset) || 0;
  const start = tasks.length > 0 ? Math.min(Math.max(offset, 0), Math.floor((tasks.length - 1) / HISTORY_PAGE_SIZE) * HISTORY_PAGE_SIZE) : 0;

  return {
    entries: tasks.slice(start, start + HISTORY_PAGE_SIZE).map((task) => {
      const when = historyClock(task.end_at);
      return {
        key: `${task.session}/${task.task_hash}`,
        href: detailsLink(task.session, task.task_hash),
        title: task.objective || task.task_hash,
        meta: sessionId ? when : `${when} · ${label[task.session] || task.session}`,
      };
    }),
    empty: tasks.length === 0,
    pager: pagerData(tasks.length, HISTORY_PAGE_SIZE, start, (at) => historyLink(sessionId, at)),
  };
}
