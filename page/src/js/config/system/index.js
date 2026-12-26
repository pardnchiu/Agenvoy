document.addEventListener("DOMContentLoaded", function () {
  bootPage({
    data: systemInitData,
    load: loadSystemPage,
    event: {
      system_select: function () {
        saveSystemSelect(this.dataset.bind, this.value);
      },
      admin_channel: function () {
        saveAdminChannel(this.value);
      },
      channel_enable: function () {
        enableChannel(this.dataset.kind, channelToken(this));
      },
      channel_keydown: function (e) {
        if (e.key === "Enter") {
          e.preventDefault();
          enableChannel(this.dataset.kind, this.value.trim());
        }
      },
      channel_manage: function () {
        openChannelPopup(this.dataset.kind);
      },
      system_output: function () {
        saveSystemOutput();
      },
      system_output_keydown: function (e) {
        if (e.key === "Enter") {
          e.preventDefault();
          saveSystemOutput();
        }
      },
      lan_allowlist: function () {
        saveLanAllowlist();
      },
      lan_allowlist_keydown: function (e) {
        if (e.key === "Enter") {
          e.preventDefault();
          saveLanAllowlist();
        }
      },
      computer_progress: function () {
        openComputerPopup();
      },
      system_output_open: function () {
        openOutputDir();
      },
      system_update: function () {
        runSystemUpdate();
      },
    },
    updated: syncSystemSelects,
  });
});
