const DAEMON_UNIT = { m: 60000, h: 3600000, d: 86400000, w: 604800000 };
const DAEMON_SPAN = /^(\d+)([mhdw])$/;

function daemonDuration(text) {
  const matched = DAEMON_SPAN.exec(text.toLowerCase());
  if (!matched) {
    return 0;
  }
  return Number(matched[1]) * DAEMON_UNIT[matched[2]];
}

function daemonStamp(at) {
  const pad = (n) => String(n).padStart(2, "0");
  return [
    at.getFullYear(),
    pad(at.getMonth() + 1),
    pad(at.getDate()),
    pad(at.getHours()),
    pad(at.getMinutes()),
  ].join("-");
}

function rangeSubmit(tab) {
  const url = praseURL();
  const params = { page: "monitor", tab: tab };
  if (url.target) {
    params.target = url.target;
  }

  const keyword = pageApp.data.keyword.trim();
  if (keyword) {
    params.keyword = keyword;
  }

  const agoText = pageApp.data.ago.trim();
  if (agoText) {
    const ago = daemonDuration(agoText);
    if (!ago) {
      pushToast("WARN", i18n("error_not_duration", agoText), nowClock());
      return;
    }

    let span = ago;
    const spanText = pageApp.data.span.trim();
    if (spanText) {
      span = daemonDuration(spanText);
      if (!span) {
        pushToast("WARN", i18n("error_not_duration", spanText), nowClock());
        return;
      }
      if (span > ago) {
        pushToast("WARN", i18n("error_span_too_wide", spanText, agoText), nowClock());
        return;
      }
    }

    const from = new Date(Date.now() - ago);
    params.from = daemonStamp(from);
    params.to = daemonStamp(new Date(from.getTime() + span));
  }

  window.location.href = getLink(params);
}

async function fetchUsageSessions() {
  try {
    const response = await fetch(`${API}/v1/sessions`);
    if (response.ok) {
      return (await response.json()).sessions || [];
    }
  } catch (err) {
    console.error("fetchUsageSessions", err);
  }
  return [];
}

function historyClock(text) {
  const at = new Date(text);
  if (Number.isNaN(at.getTime())) {
    return text || "";
  }
  const pad = (n) => String(n).padStart(2, "0");
  return `${at.getFullYear()}-${pad(at.getMonth() + 1)}-${pad(at.getDate())} ${pad(at.getHours())}:${pad(at.getMinutes())}`;
}

function sessionCards(sessions, link, selected) {
  return sessions
    .filter((one) => one && one.id)
    .map((one) => {
      const name = one.name || one.id;
      return {
        id: one.id,
        href: link(one.id),
        title: one.self_id ? `${name} (${one.self_id})` : name,
        subtitle: one.model || one.id,
        selected: one.id === selected ? "1" : "0",
      };
    });
}

function pagerData(total, size, offset, link) {
  if (total < 1) {
    return { prevHref: link(0), nextHref: link(0), prevDisabled: "1", nextDisabled: "1", text: "-" };
  }
  const last = Math.floor((total - 1) / size) * size;
  return {
    prevHref: link(Math.max(offset - size, 0)),
    nextHref: link(Math.min(offset + size, last)),
    prevDisabled: offset <= 0 ? "1" : "0",
    nextDisabled: offset >= last ? "1" : "0",
    text: `${offset + 1}-${Math.min(offset + size, total)} / ${total}`,
  };
}
