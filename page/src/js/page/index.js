let pageApp = null;
let pageReadyResolve = null;
const pageReady = new Promise((resolve) => {
  pageReadyResolve = resolve;
});
let pageRenderedResolve = null;
const pageRendered = new Promise((resolve) => {
  pageRenderedResolve = resolve;
});

function pageApply(loading) {
  return Promise.all([loading, pageRendered]).then(([data]) => {
    if (data) {
      Object.assign(pageApp.data, data);
    }
  });
}

async function bootPage(page) {
  await loadI18n();
  revealIconsWhenReady();
  watchListSelection();
  watchServer();
  watchUpdate();

  const config = readConfig();
  const params = praseURL();
  const loading = page.load(params);

  const models = await fetchModels();
  if (hasRealModel(models)) {
    await prunePinChat(config);
  }
  setPinChats(hasRealModel(models) || models === null ? config.pin_chat.slice() : []);

  const app = new QUI({
    id: "app",
    i18n: { [I18N_LANG]: I18N },
    data: Object.assign(
      {
        collapsed: isWide() ? config.left_tab_collapsed : "1",
      },
      page.data(params),
    ),
    event: Object.assign(
      {
        show_tab: function () {
          toggleLeftTab(config);
        },
        chat_search: function () {
          filterChatList();
        },
        chat_mode: function () {
          setChatListMode(this.dataset.mode);
        },
      },
      page.event,
    ),
    when: {
      rendered: function () {
        setTimeout(() => {
          document.body.dataset.rendered = "1";
        }, 0);

        watchLeftTabResize();
        subscribeDaemonLog(page.daemonLog);
        renderChatList();
        markLeftTab(params);
        pageRenderedResolve();
        loading
          .then((data) => {
            Object.assign(app.data, data);
            pageReadyResolve();
          })
          .finally(() => {
            setTimeout(() => {
              document.body.dataset.loaded = "1";
            }, 0);
          });
      },
      updated: function () {
        if (page.updated) {
          page.updated();
        }
      },
    },
  });
  app.lang(I18N_LANG);
  pageApp = app;
}
