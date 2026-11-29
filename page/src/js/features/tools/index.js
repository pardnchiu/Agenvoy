document.addEventListener("DOMContentLoaded", function () {
  bootPage({
    data: toolsInitData,
    load: loadToolsPage,
    event: {
      tool_config: function () {
        openTool("");
      },
      tool_select: function () {
        openTool(this.dataset.name);
      },
      tool_file: function () {
        selectToolFile(Number(this.dataset.index));
      },
      tool_allow: function () {
        toggleToolAllow(this);
      },
      tool_folder: function () {
        openToolFolder();
      },
    },
    updated: syncToolContent,
  });
});
