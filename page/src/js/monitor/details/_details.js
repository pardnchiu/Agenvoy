function historyText(text) {
  const raw = text || "";
  try {
    return JSON.stringify(JSON.parse(raw), null, 2);
  } catch (err) {
    return raw;
  }
}

async function historyDetail(sessionId, hash) {
  try {
    const response = await fetch(`${API}/v1/session/${encodeURIComponent(sessionId)}/task/${encodeURIComponent(hash)}/history`);
    if (!response.ok) {
      return null;
    }
    return JSON.parse((await response.json()).content || "{}");
  } catch (err) {
    console.error("historyDetail", err);
    return null;
  }
}

function detailsCard(label, hint, href, selected) {
  return { key: href, label: label, hint: hint, href: href, selected: selected ? "1" : "0" };
}

function detailsBlock(label, text) {
  return { key: label, label: label, text: text, icon: "content_copy" };
}

function detailsInitData(params) {
  return {
    backHref: historyLink(params.target || "", 0),
    state: params.target && params.hash ? "loading" : "none",
    sections: [],
    head: { title: "-", sub: "-" },
    todos: [],
    blocks: [],
    codes: [],
  };
}

async function loadDetailsPage(params) {
  const sessionId = params.target || "";
  const hash = params.hash || "";
  const item = params.item || "";
  if (!sessionId || !hash) {
    return {};
  }

  const detail = await historyDetail(sessionId, hash);
  if (!detail) {
    return { state: "failed" };
  }

  const tools = detail.tool_results || [];
  const at = Number(item);
  const picked = item !== "" && Number.isInteger(at) && tools[at] ? at : -1;
  const meta = `${detail.model || "auto"} · ${detail.reasoning || "medium"}`;
  const sections = [detailsCard(i18n("text_result"), meta, detailsLink(sessionId, hash, ""), picked < 0)].concat(
    tools.map((one, index) =>
      detailsCard(one.name || i18n("text_tool"), i18n("label_tool_call", index + 1), detailsLink(sessionId, hash, String(index)), picked === index),
    ),
  );

  if (picked >= 0) {
    const tool = tools[picked];
    return {
      state: "ready",
      sections: sections,
      head: { title: tool.name || i18n("text_tool"), sub: tool.id || "" },
      blocks: (tool.args ? [detailsBlock(i18n("text_args"), historyText(tool.args))] : []).concat([
        detailsBlock(i18n("text_result"), historyText(tool.result)),
      ]),
    };
  }

  return {
    state: "ready",
    sections: sections,
    head: { title: detail.objective || hash, sub: meta },
    todos: (detail.todos || []).map((one) => ({ status: one.status || "", content: one.content || "" })),
    codes: detail.reply ? [detailsBlock("reply", historyText(detail.reply))] : [],
  };
}

function copyDetails(kind, key) {
  const one = (pageApp.data[kind] || []).find((item) => item.key === key);
  if (!one || !navigator.clipboard) {
    return;
  }
  const mark = (icon) => {
    pageApp.data[kind] = pageApp.data[kind].map((item) => (item.key === key ? Object.assign({}, item, { icon: icon }) : item));
  };
  navigator.clipboard
    .writeText(one.text)
    .then(() => {
      mark("check_circle");
      setTimeout(() => mark("content_copy"), 1000);
    })
    .catch((err) => console.error("copyDetails", err));
}
