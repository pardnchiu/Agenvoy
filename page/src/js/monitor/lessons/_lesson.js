const LESSON_LIST_LIMIT = 200;
const LESSON_PAGE_SIZE = 10;

let lessonFocus = "";

function lessonLink(tool, offset) {
  const url = praseURL();
  const params = { page: "monitor", tab: "Lessons" };
  if (tool) {
    params.target = tool;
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

function lessonMatch(one, keyword, from, to) {
  if (keyword) {
    const text = [one.tool_name, one.symptom, one.cause, one.action, one.outcome, ...(one.keywords || [])]
      .join("\n")
      .toLowerCase();
    if (!text.includes(keyword)) {
      return false;
    }
  }
  if (!from && !to) {
    return true;
  }
  const stamp = daemonStamp(new Date(Number(one.timestamp) * 1000));
  return (!from || stamp >= from) && (!to || stamp < to);
}

async function fetchLessonRecords() {
  try {
    const response = await fetch(`${API}/v1/torii/error?limit=${LESSON_LIST_LIMIT}`);
    if (response.ok) {
      return (await response.json()).records || [];
    }
  } catch (err) {
    console.error("fetchLessonRecords", err);
  }
  return [];
}

function lessonClock(timestamp) {
  const at = Number(timestamp);
  if (!Number.isFinite(at) || at <= 0) {
    return "";
  }
  return historyClock(new Date(at * 1000));
}

function lessonGroups(records) {
  const dic = {};
  for (const one of records) {
    const tool = one.tool_name || "tool";
    if (!dic[tool]) {
      dic[tool] = [];
    }
    dic[tool].push(one);
  }

  return Object.keys(dic)
    .map((tool) => ({ tool: tool, records: dic[tool] }))
    .sort((a, b) => Number(b.records[0].timestamp) - Number(a.records[0].timestamp));
}

async function saveLessonAction(id, action) {
  try {
    const response = await fetch(`${API}/v1/torii/error`, {
      method: "PATCH",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ id: id, action: action }),
    });
    if (response.ok) {
      return true;
    }
    pushToast("ERROR", (await response.json()).error || i18n("error_update_failed"), nowClock());
  } catch (err) {
    console.error("saveLessonAction", err);
    pushToast("ERROR", i18n("error_update_failed"), nowClock());
  }
  return false;
}

function lessonRecord(one, index) {
  return {
    key: one.id || `#${index}`,
    id: one.id || "",
    clock: lessonClock(one.timestamp),
    cause: one.cause || "",
    hasCause: Boolean(one.cause),
    action: one.action || "",
    hasAction: Boolean(one.action),
    mode: one.id && one.action ? "view" : "none",
    keywords: one.keywords || [],
    hasKeywords: (one.keywords || []).length > 0,
  };
}

function lessonInitData(params) {
  const tool = params.target || "";
  return {
    keyword: params.keyword || "",
    ago: "",
    span: "",
    allHref: lessonLink("", 0),
    allSelected: tool === "" ? "1" : "0",
    tools: [],
    records: [],
    empty: false,
    emptyText: "",
    pager: pagerData(0, LESSON_PAGE_SIZE, 0, (at) => lessonLink(tool, at)),
  };
}

async function loadLessonPage(params) {
  const records = (await fetchLessonRecords()).sort((a, b) => Number(b.timestamp) - Number(a.timestamp));
  const groups = lessonGroups(records);
  const tool = groups.some((group) => group.tool === params.target) ? params.target : "";
  const keyword = (params.keyword || "").toLowerCase();
  const picked = records.filter(
    (one) => (!tool || (one.tool_name || "tool") === tool) && lessonMatch(one, keyword, params.from || "", params.to || ""),
  );
  const offset = Number(params.offset) || 0;
  const start = picked.length > 0 ? Math.min(Math.max(offset, 0), Math.floor((picked.length - 1) / LESSON_PAGE_SIZE) * LESSON_PAGE_SIZE) : 0;

  return {
    allSelected: tool === "" ? "1" : "0",
    tools: groups.map((group) => {
      const count = group.records.length;
      return {
        name: group.tool,
        href: lessonLink(group.tool, 0),
        meta: i18n(count === 1 ? "label_record_count_one" : "label_record_count", count, lessonClock(group.records[0].timestamp)),
        selected: group.tool === tool ? "1" : "0",
      };
    }),
    records: picked.slice(start, start + LESSON_PAGE_SIZE).map(lessonRecord),
    empty: picked.length === 0,
    emptyText: i18n(records.length === 0 ? "label_empty_lesson" : "label_no_match"),
    pager: pagerData(picked.length, LESSON_PAGE_SIZE, start, (at) => lessonLink(tool, at)),
  };
}

function setLessonMode(id, mode) {
  pageApp.data.records = pageApp.data.records.map((one) => (one.id === id ? Object.assign({}, one, { mode: mode }) : one));
}

function editLesson(id) {
  lessonFocus = id;
  setLessonMode(id, "edit");
}

async function saveLesson(id) {
  const box = document.querySelector(`#lesson-body textarea[data-id="${id}"]`);
  const record = pageApp.data.records.find((one) => one.id === id);
  if (!box || !record) {
    return;
  }
  const next = box.value.trim();
  if (!next || next === record.action) {
    setLessonMode(id, "view");
    return;
  }
  if (!(await saveLessonAction(id, next))) {
    return;
  }
  pageApp.data.records = pageApp.data.records.map((one) =>
    one.id === id ? Object.assign({}, one, { action: next, mode: "view" }) : one,
  );
}

function focusLesson() {
  if (!lessonFocus) {
    return;
  }
  const box = document.querySelector(`#lesson-body textarea[data-id="${lessonFocus}"]`);
  lessonFocus = "";
  if (box) {
    box.focus();
  }
}
