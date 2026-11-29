document.addEventListener("DOMContentLoaded", function () {
  bootPage({
    data: rolesInitData,
    load: loadRolesPage,
    event: {
      role_reset: function () {
        openRole("");
      },
      role_open: function () {
        openRole(this.dataset.name);
      },
      role_remove: function (e) {
        e.stopPropagation();
        deleteRole(this.dataset.name);
      },
      role_save: function () {
        saveRole();
      },
      role_delete: function () {
        deleteRole(pageApp.data.editing);
      },
    },
  });
});
