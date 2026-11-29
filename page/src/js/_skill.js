let skill = "";

function clearSkill() {
  skill = "";
  markSkill("");
}

async function openSkillPicker() {
  let items = [];
  try {
    const response = await fetch(`${API}/v1/skills`);
    if (response.ok) {
      items = (await response.json()).skills || [];
    }
  } catch (err) {
    console.error("openSkillPicker", err);
  }

  const list = _("div.list");

  const cancel = _("button", { type: "button" }, i18n("text_cancel"));
  const root = _("div.popup", [_("div.panel", [_("strong", i18n("text_skill")), list, _("footer", [cancel])])]);
  root.id = "skill-popup";

  const close = () => root.remove();
  const add = function (value, body) {
    const box = _("input", { type: "radio", name: "skill-pick", value: value });
    box.checked = skill === value;
    box.addEventListener("change", () => {
      skill = value;
      markSkill(skill);
      prefixChatInput(skill);
      close();
    });
    list.appendChild(_("label", [box, _("div", body)]));
  };

  add("", [_("strong", i18n("text_none"))]);
  for (const item of items) {
    if (!item.name) continue;
    add(item.name, item.description ? [_("strong", item.name), _("p", item.description)] : [_("strong", item.name)]);
  }

  cancel.addEventListener("click", close);
  root.addEventListener("click", (e) => {
    if (e.target === root) close();
  });

  document.body.appendChild(root);
}

function prefixChatInput(name) {
  const dom = $("#chat-input");
  if (!dom) {
    return;
  }

  const rest = dom.value.replace(/^\/\S*\s*/, "");
  dom.value = name ? `/${name} ${rest}` : rest;
  if (dom.nextElementSibling) {
    dom.nextElementSibling.textContent = dom.value + "\n";
  }
  dom.focus();
  dom.setSelectionRange(dom.value.length, dom.value.length);
}

function markSkill(name) {
  const dom = $("section.chat button.skill");
  if (!dom) {
    return;
  }
  if (name) {
    dom.dataset.selected = "1";
    dom.title = name;
    return;
  }
  delete dom.dataset.selected;
  dom.removeAttribute("title");
}
