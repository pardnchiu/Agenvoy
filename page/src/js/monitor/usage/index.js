document.addEventListener("DOMContentLoaded", function () {
  bootPage({
    data: usageInitData,
    load: loadUsagePage,
    updated: showUsageChart,
  });
});
