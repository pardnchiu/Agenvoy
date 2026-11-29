document.addEventListener("DOMContentLoaded", function () {
  bootPage({
    data: daemonInitData,
    load: loadDaemonPage,
    event: {
      daemon_range: function () {
        rangeSubmit("Daemon");
      },
      daemon_keydown: function (e) {
        if (e.key === "Enter") {
          e.preventDefault();
          rangeSubmit("Daemon");
        }
      },
      daemon_more: function () {
        loadMoreDaemon();
      },
    },
    daemonLog: appendDaemonLog,
    updated: scrollDaemonLog,
  });
});
