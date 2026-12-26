let computerTimer = 0;

function computerUseFields(detail) {
  return {
    computerUse: flag(detail.enabled === true),
    computerSupported: detail.supported === true,
    computerBusy: detail.busy === true,
    computerFailed: detail.busy !== true && Boolean(detail.error),
  };
}

function watchComputerUse() {
  if (!computerTimer) {
    computerTimer = setTimeout(pollComputerUse, 1000);
  }
}

async function pollComputerUse() {
  computerTimer = 0;
  const detail = await computerUseConfig();
  if (detail.supported === undefined) {
    watchComputerUse();
    return;
  }
  Object.assign(pageApp.data, computerUseFields(detail));
  renderComputerPopup(detail);
  if (detail.busy === true) {
    watchComputerUse();
  }
}

function computerStatusText(detail) {
  const elapsed = `${Math.floor(detail.elapsed / 60)}:${String(detail.elapsed % 60).padStart(2, "0")}`;
  if (detail.busy) {
    const step = { download: "label_downloading", install: "label_installing", connect: "label_connecting" }[detail.step];
    return [i18n(step || "label_computer_use_busy"), detail.detail, elapsed].filter(Boolean).join(" · ");
  }
  if (detail.error) {
    return `${i18n("text_failed")} · ${detail.error}`;
  }
  return detail.enabled ? `${i18n("text_enabled")} · ${elapsed}` : i18n("text_disabled");
}

function renderComputerPopup(detail) {
  const root = $("#computer-popup");
  if (!root) {
    return;
  }
  const status = root.querySelector("p.status");
  status.textContent = computerStatusText(detail);
  status.classList.toggle("error", !detail.busy && Boolean(detail.error));
  root.querySelector("p.background").hidden = detail.busy !== true;
  const grant = root.querySelector("p.grant");
  grant.hidden = detail.busy === true || Boolean(detail.error) || !detail.grant_command;
  grant.textContent = grant.hidden ? "" : i18n("hint_computer_use_grant", detail.grant_command);
  root.querySelector("pre.log").textContent = (detail.lines || []).join("\n");
}

async function openComputerPopup() {
  $("#computer-popup")?.remove();

  const close = _("button", { type: "button" }, i18n("text_close"));
  const root = _("div.popup", [
    _("div.panel", [
      _("strong", i18n("title_computer_use")),
      _("p.status", i18n("label_computer_use_busy")),
      _("p.grant"),
      _("pre.log"),
      _("p.background", i18n("hint_install_background")),
      _("footer", [close]),
    ]),
  ]);
  root.id = "computer-popup";

  close.addEventListener("click", () => root.remove());
  root.addEventListener("click", (e) => {
    if (e.target === root) root.remove();
  });
  document.body.appendChild(root);
  clearTimeout(computerTimer);
  await pollComputerUse();
}
