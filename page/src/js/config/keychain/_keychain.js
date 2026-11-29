function keychainError(text) {
  alert(text);
}

async function keychainKeys() {
  try {
    const response = await fetch(`${API}/v1/keys`);
    if (response.ok) {
      return (await response.json()).keys || [];
    }
  } catch (err) {
    console.error("keychainKeys", err);
  }
  return [];
}

function keychainInitData() {
  return { keys: [], editing: "", editingFlag: "0", name: "", value: "", submitLabel: i18n("text_add") };
}

async function loadKeychainPage(params) {
  const keys = (await keychainKeys()).filter(Boolean);
  const picked = keys.includes(params.target || "") ? params.target : "";
  return {
    keys: keys.map((key) => ({ key: key, selected: key === picked ? "1" : "0" })),
    editing: picked,
    editingFlag: picked ? "1" : "0",
    name: picked,
    submitLabel: picked ? i18n("text_save") : i18n("text_add"),
  };
}

function openKeychain(key) {
  window.location.href = getLink({ page: "config", tab: "Keychain", target: key });
}

async function saveKeychain() {
  const key = pageApp.data.name.trim();
  const value = pageApp.data.value.trim();
  if (!key) {
    keychainError(i18n("error_key_required"));
    return;
  }
  if (!value) {
    keychainError(pageApp.data.editing ? i18n("error_new_value_required") : i18n("error_value_required"));
    return;
  }

  try {
    const response = await fetch(`${API}/v1/keys`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ key: key, value: value }),
    });
    if (!response.ok) {
      const detail = await response.json().catch(() => ({}));
      keychainError(detail.error || `HTTP ${response.status}`);
      return;
    }
  } catch (err) {
    console.error("saveKeychain", err);
    keychainError(err.message || i18n("text_failed"));
    return;
  }

  openKeychain(key);
}

async function deleteKeychain(key) {
  if (!key || !confirm(i18n("confirm_delete", key))) {
    return;
  }

  try {
    const response = await fetch(`${API}/v1/key?key=${encodeURIComponent(key)}`, { method: "DELETE" });
    if (!response.ok) {
      const detail = await response.json().catch(() => ({}));
      keychainError(detail.error || `HTTP ${response.status}`);
      return;
    }
  } catch (err) {
    console.error("deleteKeychain", err);
    keychainError(err.message || i18n("text_failed"));
    return;
  }

  openKeychain("");
}
