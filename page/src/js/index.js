document.addEventListener("DOMContentLoaded", async function () {
  await loadI18n();
  localizeTabs();
  revealIconsWhenReady();
  watchListSelection();
  watchServer();
  watchUpdate();

  const config = readConfig();
  let params = praseURL();

  if (params.page == null) {
    params.page = "chat";
  }

  if (params.page == "monitor" || params.page == "config" || params.page == "features") {
    window.location.replace(getLink(params));
    return;
  }

  if (params.chat) {
    if (!SESSION_ID.test(params.chat) || !(await sessionExists(params.chat))) {
      window.location.href = getLink({ page: params.page, tab: params.tab });
      return;
    }
  }
  params.chat = params.chat || "";

  const models = await fetchModels();
  const hasModel = hasRealModel(models);
  if (hasModel) {
    await prunePinChat(config);
  }
  setPinChats(hasModel || models === null ? config.pin_chat.slice() : []);

  const pinnedChats = pinChats();
  if (isWide() && pinnedChats.includes(params.chat)) {
    window.location.href = getLink({ page: params.page });
    return;
  }
  const voiceDisabled = pinnedChats.length > 0;

  console.log("config", config);
  console.log("params", params);

  function submit(from) {
    const panel = from && from.closest ? from.closest("section.chat > *") : null;
    const dom = panel ? panel.querySelector("div.input textarea") : $("#chat-input");
    if (!dom) {
      return;
    }
    const content = dom.value;
    dom.value = "";
    dom.nextElementSibling.textContent = "\n";
    send(content, panelSession(dom));
  }

  function wheelDelta(e, target) {
    if (e.deltaMode === 1) return e.deltaY * 16;
    if (e.deltaMode === 2) return e.deltaY * target.clientHeight;
    return e.deltaY;
  }

  const app = new QUI({
    id: "app",
    i18n: { [I18N_LANG]: I18N },
    data: {
      params: params,
      pin: pinnedChats.map((id) => ({ id: id })),
      collapsed: isWide() ? config.left_tab_collapsed : "1",
      left_tab: leftTab,
    },
    event: {
      show_tab: function () {
        toggleLeftTab(config);
      },
      chat_input: function () {
        this.nextElementSibling.textContent = this.value + "\n";
        renderSendMode(panelSession(this));
      },
      chat_keydown: function (e) {
        if (e.key !== "Enter" || e.shiftKey || e.isComposing) {
          return;
        }
        e.preventDefault();
        submit(this);
      },
      send_click: function () {
        if (this.dataset.mode === "stop") {
          const sid = panelSession(this) || currentSessionId;
          if (pendingTask && pendingTask.sessionId === sid) {
            cancelPending(sid);
          } else {
            stopRunning(sid);
          }
          return;
        }
        submit(this);
      },
      mode_click: function () {
        cycleAgentMode(this);
      },
      harness_click: function (e) {
        if (voiceDisabled) return;

        const dom = e.target.closest("button");
        if (!dom) return;

        const on = dom.dataset.selected == null;
        const mark = function (state) {
          if (state) {
            dom.dataset.selected = "1";
          } else {
            delete dom.dataset.selected;
          }
          writeConfig(Object.assign(readConfig(), { harness_enable: state }));
        };

        mark(on);
        toggleVoice(on)
          .then(function () {
            if (on) trustAgentMode();
          })
          .catch(function () {
            mark(false);
          });
      },
      chat_wheel: function (e) {
        const dom = chatMessages();
        if (dom.contains(e.target) || dom.scrollHeight <= dom.clientHeight) {
          return;
        }

        const box = e.target.closest("textarea");
        if (box && box.scrollHeight > box.clientHeight) {
          return;
        }
        dom.scrollTop += wheelDelta(e, dom);
        e.preventDefault();
      },
      workdir_pick: function () {
        openWorkDirPrompt();
      },
      persona_edit: function () {
        openPersonaPopup(panelSession(this));
      },
      usage_open: function () {
        window.location.href = usageLink("24h", panelSession(this) || currentSessionId);
      },
      history_open: function () {
        window.location.href = historyLink(panelSession(this) || currentSessionId, 0);
      },
      chat_search: function () {
        filterChatList();
      },
      chat_mode: function () {
        setChatListMode(this.dataset.mode);
      },
      skill_pick: function () {
        openSkillPicker();
      },
      role_pick: function () {
        openRolePicker();
      },
      model_pick: function () {
        openModelPicker();
      },
      reasoning_pick: function () {
        openReasoningPicker();
      },
      memory_pick: function () {
        openMemoryPicker(panelSession(this) || currentSessionId);
      },
      task_pick: function () {
        openTaskPicker(panelSession(this) || currentSessionId);
      },
      pin_add: function () {
        addPinChat(panelSession(this));
      },
      pin_remove: function () {
        removePinChat(panelSession(this));
      },
    },
    when: {
      before_render: function () {
        // 停止渲染
      },
      rendered: function () {
        setTimeout(() => {
          document.body.dataset.rendered = "1";
        }, 0);

        watchLeftTabResize();

        if (!(params.page === "chat" && params.chat)) {
          subscribe("");
        }
        bindSelectPicker();
        bindFileLink();
        bindCodeCopy();
        bindInputDrop();
        renderChatList();
        markLeftTab(params);

        if (params.page === "chat") {
          if (!params.chat) {
            clearChatDraft();
          }
          setSession(params.chat);
          subscribe(params.chat);
          getModelList(params.chat, models);
          loadReasoning(params.chat);
          getRoleList();
          renderWorkDirMark();
          renderChat(params.chat);
          renderPendingHint(params.chat);
          renderTaskButton(params.chat);

          for (const pinned of pinnedChats) {
            if (pinned === params.chat) {
              continue;
            }
            renderChat(pinned);
            renderPendingHint(pinned);
            renderTaskButton(pinned);
          }

          if (!voiceDisabled && config.harness_enable) {
            const harness = $("section.chat button.harness");
            if (harness) {
              harness.dataset.selected = "1";
            }
            initVoice().then(trustAgentMode).catch(function (err) {
              console.error("voice: start deferred to the first gesture", err?.message || err);
              document.addEventListener(
                "pointerdown",
                function () {
                  initVoice().then(trustAgentMode).catch(function (retry) {
                    console.error("voice", retry?.message || retry);
                  });
                },
                { once: true },
              );
            });
          }
        }
      },
      before_update: function () {
        // 停止更新
      },
      updated: function () {
        // 已更新
      },
      before_destroy: function () {
        // 停止銷毀
      },
      destroyed: function () {
        // 已銷毀
      },
    },
  });
  app.lang(I18N_LANG);
});
