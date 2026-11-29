function renderUpdateEntry(available, latest) {
  const entry = $("#left-tab-update");
  if (!entry) {
    return;
  }

  entry.hidden = !available;
  entry.href = latest ? RELEASE_TAG_URL + encodeURIComponent(latest) : RELEASE_URL;
  const label = latest ? i18n("label_see_update_version", latest) : i18n("tooltip_see_update");
  const text = entry.querySelector("p");
  if (text) {
    text.textContent = label;
  }
  entry.setAttribute("name", label);
}

async function checkUpdate() {
  const detail = await systemUpdateInfo();
  const available = hasNewVersion(detail);
  renderUpdateEntry(available, detail.latest);
  const button = $("#system-update");
  if (button) {
    button.hidden = !available;
  }
  const card = $("#system-update-card");
  if (card) {
    card.hidden = !available;
  }
}

function watchUpdate() {
  checkUpdate();
  setInterval(checkUpdate, UPDATE_INTERVAL);
}

const RELEASE_URL = "https://github.com/agenvoy/Agenvoy/releases";

const RELEASE_TAG_URL = `${RELEASE_URL}/tag/`;

async function systemUpdateInfo() {
  try {
    const response = await fetch(`${API}/v1/system/update`);
    const detail = (await response.json().catch(() => ({}))) || {};
    return { ok: response.ok, ...detail };
  } catch (err) {
    console.error("systemUpdateInfo", err);
    return { ok: false };
  }
}

function hasNewVersion(detail) {
  return Boolean(detail.ok && detail.version && detail.latest && detail.version !== detail.latest);
}
