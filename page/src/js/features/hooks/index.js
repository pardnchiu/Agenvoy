document.addEventListener("DOMContentLoaded", function () {
  bootPage({
    data: hooksInitData,
    load: loadHooksPage,
    event: {
      hook_select: function () {
        openHook(this.dataset.name);
      },
      hook_file: function () {
        selectHookFile(Number(this.dataset.index));
      },
      hook_content: function () {
        writeHookDraft(this.value);
      },
      hook_save: function () {
        saveHook();
      },
      hook_delete: function () {
        deleteHook();
      },
      hook_folder: function () {
        openHookFile();
      },
    },
    updated: syncHookContent,
  });
});
