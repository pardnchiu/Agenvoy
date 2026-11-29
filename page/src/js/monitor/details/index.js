document.addEventListener("DOMContentLoaded", function () {
  bootPage({
    data: detailsInitData,
    load: loadDetailsPage,
    event: {
      copy_block: function () {
        copyDetails(this.dataset.kind, this.dataset.key);
      },
    },
  });
});
