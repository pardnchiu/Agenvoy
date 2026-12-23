document.addEventListener("DOMContentLoaded", function () {
  bootPage({
    data: scheduleInitData,
    load: loadSchedulePage,
    event: {
      schedule_reset: function () {
        openSchedule("");
      },
      schedule_config: function () {
        openScheduleConfig();
      },
      schedule_allow: function () {
        toggleScheduleAllow(this);
      },
      schedule_open: function () {
        openSchedule(this.dataset.name);
      },
      schedule_remove: function (e) {
        e.stopPropagation();
        deleteSchedule(this.dataset.name);
      },
      schedule_file: function () {
        selectScheduleFile(Number(this.dataset.index));
      },
      schedule_content: function () {
        writeScheduleContent(this.value);
      },
      schedule_session: function () {
        selectScheduleSession(this.value);
      },
      schedule_type: function () {
        switchScheduleType(this.name);
      },
      schedule_entry_add: function () {
        addScheduleEntry();
      },
      schedule_entry_keydown: function (e) {
        if (e.key !== "Enter" || e.isComposing) {
          return;
        }
        e.preventDefault();
        addScheduleEntry();
      },
      schedule_entry_remove: function () {
        removeScheduleEntry(Number(this.dataset.index));
      },
      schedule_save: function () {
        commitSchedule();
      },
      schedule_test: function () {
        testSchedule();
      },
      schedule_delete: function () {
        deleteSchedule(pageApp.data.editing);
      },
    },
    updated: syncSchedule,
  });
});
