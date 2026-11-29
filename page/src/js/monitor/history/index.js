document.addEventListener("DOMContentLoaded", function () {
  bootPage({
    data: historyInitData,
    event: {
      history_range: function () {
        rangeSubmit("History");
      },
      history_keydown: function (e) {
        if (e.key === "Enter") {
          e.preventDefault();
          rangeSubmit("History");
        }
      },
    },
    load: loadHistoryPage,
  });
});
