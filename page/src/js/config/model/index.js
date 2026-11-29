document.addEventListener("DOMContentLoaded", function () {
  bootPage({
    data: modelInitData,
    load: loadModelPage,
    event: {
      model_add: function () {
        selectProviderAdd();
      },
      model_filter: function () {
        setModelFilter(this.name);
      },
      provider_open: function () {
        selectProvider(this.dataset.id || this.dataset.name);
      },
      provider_delete: function (e) {
        e.stopPropagation();
        deleteProvider(this.dataset.id);
      },
      claude_login: function () {
        claudeLogin();
      },
      provider_login: function () {
        startProviderOAuth(this.dataset.id);
      },
      provider_save: function () {
        saveProviderKey(this.dataset.id, providerCredentials(this));
      },
      provider_remove_key: function () {
        removeProviderKey(this.dataset.id);
      },
      routing_change: function () {
        saveRouting({ [this.dataset.kind]: this.value });
      },
      priority_dragstart: function (e) {
        priorityDragStart(this, e);
      },
      priority_dragend: function () {
        priorityDragEnd();
      },
      priority_dragover: function (e) {
        priorityDragOver(this, e);
      },
      priority_dragleave: function () {
        delete this.dataset.drop;
      },
      priority_drop: function (e) {
        priorityDrop(this, e);
      },
      tier_pick: function () {
        pickModelTier(this.dataset.name);
      },
      model_query: function () {
        filterProviderModels(this.value);
      },
      model_toggle: function () {
        toggleProviderModel(this.dataset.name, this.checked);
      },
    },
    updated: syncRoutingSelects,
  });
});
