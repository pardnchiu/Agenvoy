document.addEventListener("DOMContentLoaded", function () {
  bootPage({
    data: connectorInitData,
    load: loadConnectorPage,
    event: {
      mcp_reset: function () {
        openMcp("");
      },
      mcp_open: function () {
        openMcp(this.dataset.name);
      },
      mcp_remove: function (e) {
        e.stopPropagation();
        deleteMcp(this.dataset.name);
      },
      mcp_transport: function () {
        setMcpTransport(this.name);
      },
      mcp_auth: function () {
        setMcpAuth(this.value);
      },
      mcp_save: function () {
        saveMcp();
      },
      mcp_delete: function () {
        deleteMcp(pageApp.data.editing);
      },
      mcp_reconnect: function () {
        reconnectMcp();
      },
      mcp_login: function () {
        startMcpLogin(pageApp.data.editing);
      },
      mcp_logout: function () {
        clearMcpOAuth(pageApp.data.editing);
      },
      mcp_callback: function () {
        submitMcpCallback(pageApp.data.editing, pageApp.data.callback.trim());
      },
      mcp_tool_all: function () {
        toggleMcpAll(this.checked);
      },
      mcp_tool_toggle: function () {
        toggleMcpTool(this.dataset.entry, this.checked);
      },
      connector_open: function () {
        openConnector(this.dataset.name);
      },
      connector_add: function () {
        addConnector(pageApp.data.editing);
      },
      connector_delete: function () {
        deleteConnector(pageApp.data.editing);
      },
    },
  });
});
