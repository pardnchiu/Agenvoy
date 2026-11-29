document.addEventListener("DOMContentLoaded", function () {
  bootPage({
    data: lessonInitData,
    load: loadLessonPage,
    event: {
      lesson_range: function () {
        rangeSubmit("Lessons");
      },
      lesson_keydown: function (e) {
        if (e.key === "Enter") {
          e.preventDefault();
          rangeSubmit("Lessons");
        }
      },
      lesson_edit: function () {
        editLesson(this.dataset.id);
      },
      lesson_cancel: function () {
        setLessonMode(this.dataset.id, "view");
      },
      lesson_save: function () {
        saveLesson(this.dataset.id);
      },
    },
    updated: focusLesson,
  });
});
