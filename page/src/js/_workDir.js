async function openWorkDirPrompt() {
  const current = readChatConfig(currentSessionId).work_dir;
  const input = await workDirPopup(current);
  if (input === null) {
    return;
  }

  const path = input.trim();
  if (path === "" || path === "/") {
    writeChatConfig(currentSessionId, { work_dir: "" });
    renderWorkDirMark();
    markMessageDirs(currentSessionId);
    return;
  }
  if (!path.startsWith("/") && !path.startsWith("~/")) {
    alert(i18n("error_absolute_only"));
    return;
  }
  await switchWorkDir(currentSessionId, path);
}

async function switchWorkDir(sessionId, path) {
  let error = "";
  try {
    const response = await fetch(`${API}/v1/workdir?path=${encodeURIComponent(path)}`);
    if (!response.ok) {
      error = ((await response.json().catch(() => ({}))).error || `HTTP ${response.status}`).toString();
    }
  } catch (err) {
    error = err.message || i18n("error_unreachable");
  }
  if (error) {
    alert(error);
    return;
  }

  writeChatConfig(sessionId, { work_dir: path });
  renderWorkDirMark();
  markMessageDirs(sessionId);
}

const resolvedDirs = new Map();

async function resolveWorkDir(path) {
  if (resolvedDirs.has(path)) {
    return resolvedDirs.get(path);
  }
  try {
    const response = await fetch(`${API}/v1/workdir?path=${encodeURIComponent(path)}`);
    if (!response.ok) {
      return path;
    }
    const resolved = (await response.json()).path || path;
    resolvedDirs.set(path, resolved);
    return resolved;
  } catch (err) {
    console.error("resolveWorkDir", err);
    return path;
  }
}

function workDirTag(path) {
  const dom = _("button.message-dir", { type: "button" }, [_("span.material-symbols-outlined", "folder"), _("p")]);
  dom.hidden = true;
  dom.addEventListener("click", () => switchWorkDir(panelSession(dom) || currentSessionId, dom.dataset.path));
  setWorkDirTag(dom, path);
  return dom;
}

function setWorkDirTag(dom, path) {
  dom.dataset.path = path || "";
  dom.querySelector("p").textContent = path || "";
}

async function markMessageDirs(sessionId) {
  const current = await resolveWorkDir(readChatConfig(sessionId).work_dir);
  const dom = chatMessages(sessionId);
  if (!dom) {
    return;
  }
  const stick = atBottom(sessionId);
  for (const tag of dom.querySelectorAll("button.message-dir")) {
    tag.hidden = !current || !tag.dataset.path || tag.dataset.path === current;
  }
  if (stick) {
    scrollToBottom(true, sessionId);
  }
}

async function listWorkDir(path) {
  if (path && !path.startsWith("/") && !path.startsWith("~/")) {
    throw new Error(i18n("error_absolute_only"));
  }
  const response = await fetch(`${API}/v1/workdir/list?path=${encodeURIComponent(path)}`);
  if (response.status === 404) {
    throw new Error(i18n("error_folder_not_exist"));
  }
  const body = await response.json().catch(() => null);
  if (!response.ok) {
    throw new Error((body?.error?.message || body?.error || `HTTP ${response.status}`).toString());
  }
  return body || [];
}

function folderButton(name, onOpen) {
  const dom = _("button.folder", { type: "button" }, [_("div", [_("div")]), _("p", { textContent: name })]);
  dom.title = name;
  dom.addEventListener("dblclick", onOpen);
  return dom;
}

function workDirPopup(value) {
  return new Promise(function (resolve) {
    const box = _("textarea", { placeholder: i18n("placeholder_path") });
    box.value = value || "";

    const mirror = _("pre");
    mirror.textContent = box.value + "\n";

    const folders = _("div.folders");

    const home = _("button", { type: "button", class: "home" }, i18n("text_home"));
    const cancel = _("button", { type: "button" }, i18n("text_cancel"));
    const save = _("button", { type: "button", class: "submit" }, i18n("text_save"));

    const root = _("div.popup", [
      _("div.panel", [
        _("strong", i18n("tooltip_working_directory")),
        _("p", i18n("hint_work_dir")),
        _("label.input", [box, mirror]),
        folders,
        _("footer", [home, cancel, save]),
      ]),
    ]);
    root.id = "workdir-popup";

    let settled = false;
    const close = function (result) {
      if (settled) {
        return;
      }
      settled = true;
      document.removeEventListener("keydown", escape);
      root.remove();
      resolve(result);
    };
    const escape = function (e) {
      if (e.key === "Escape") {
        close(null);
      }
    };

    let loading = 0;
    const load = async function () {
      const turn = ++loading;
      const path = box.value.trim();
      let list = [];
      try {
        list = (await listWorkDir(path)).map((one) => folderButton(one.name, () => open((path === "" || path === "/" ? "~" : path.replace(/\/+$/, "")) + "/" + one.name)));
      } catch (err) {
        list = [_("p.error", { textContent: err.message })];
      }
      if (turn === loading) {
        folders.replaceChildren(...list);
        folders.scrollTop = 0;
      }
    };
    const open = function (path) {
      box.value = path;
      mirror.textContent = box.value + "\n";
      box.focus();
      load();
    };

    box.addEventListener("input", function () {
      mirror.textContent = box.value + "\n";
    });
    box.addEventListener("keydown", function (e) {
      if (e.key !== "Enter" || e.shiftKey || e.isComposing) {
        return;
      }
      e.preventDefault();
      load();
    });
    home.addEventListener("click", function () {
      open("");
    });
    cancel.addEventListener("click", function () {
      close(null);
    });
    save.addEventListener("click", function () {
      close(box.value);
    });
    root.addEventListener("click", function (e) {
      if (e.target === root) {
        close(null);
      }
    });
    document.addEventListener("keydown", escape);

    document.body.appendChild(root);
    box.focus();
    box.select();
    load();
  });
}

function markWorkDir(path) {
  const dom = $("section.chat button.work-dir");
  if (!dom) {
    return;
  }
  if (path) {
    dom.dataset.selected = "1";
    dom.title = path;
    return;
  }
  delete dom.dataset.selected;
  dom.removeAttribute("title");
}

function renderWorkDirMark() {
  markWorkDir(readChatConfig(currentSessionId).work_dir);
  renderSendMode(currentSessionId);
}
