document.addEventListener("DOMContentLoaded", function () {
  bootPage({
    data: skillsInitData,
    load: loadSkillsPage,
    event: {
      skill_source: function () {
        openSkillSource();
      },
      skill_source_toggle: function () {
        toggleSkillSource(this.dataset.name, this.checked);
      },
      skill_source_save: function () {
        saveSkillSource();
      },
      skill_config: function () {
        openSkill("");
      },
      skill_select: function () {
        openSkill(this.dataset.name);
      },
      skill_file: function () {
        selectSkillFile(Number(this.dataset.index));
      },
      skill_allow: function () {
        toggleSkillAllow(this);
      },
      skill_delete: function () {
        deleteSkill();
      },
      skill_folder: function () {
        openSkillFolder();
      },
    },
    updated: syncSkillContent,
  });
});
