document.addEventListener("DOMContentLoaded", function () {
  bootPage({
    data: keychainInitData,
    load: loadKeychainPage,
    event: {
      keychain_reset: function () {
        openKeychain("");
      },
      keychain_open: function () {
        openKeychain(this.dataset.name);
      },
      keychain_remove: function (e) {
        e.stopPropagation();
        deleteKeychain(this.dataset.name);
      },
      keychain_save: function () {
        saveKeychain();
      },
      keychain_delete: function () {
        deleteKeychain(pageApp.data.editing);
      },
    },
  });
});
