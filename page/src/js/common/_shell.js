function toggleLeftTab(config) {
  const dom = $(".left-tab");
  const collapsed = dom.dataset.collapsed === "1" ? "0" : "1";
  dom.dataset.collapsed = collapsed;
  if (!isWide()) {
    return;
  }
  config.left_tab_collapsed = collapsed;
  writeConfig(config);
}

function watchLeftTabResize() {
  let oldWidth = document.documentElement.clientWidth;
  window.addEventListener("resize", function (e) {
    const vw = document.documentElement.clientWidth;
    const crossed = oldWidth < LEFT_TAB_WIDE !== vw < LEFT_TAB_WIDE;
    oldWidth = vw;
    if (!crossed) {
      return;
    }
    const dom = $(".left-tab");

    let timer;
    clearTimeout(timer);
    document.body.dataset.rendered = "0";
    timer = setTimeout(() => {
      document.body.dataset.rendered = "1";
      clearTimeout(timer);
    }, 500);

    if (dom.dataset.collapsed === "1" || vw >= LEFT_TAB_WIDE) {
      return;
    }
    dom.dataset.collapsed = "1";
  });
}



function revealIconsWhenReady() {
  const reveal = () => {
    document.body.dataset.icons = "1";
  };
  if (!document.fonts) {
    reveal();
    return;
  }
  // * detection can never leave the icons invisible: a stalled font load still reveals
  setTimeout(reveal, 3000);
  document.fonts.ready
    .then(() => document.fonts.load('24px "Material Symbols Outlined"'))
    .finally(reveal);
}

if ("serviceWorker" in navigator) {
  window.addEventListener("load", function () {
    navigator.serviceWorker.register("/sw.js").catch(function (err) {
      console.error(err);
    });
  });
}
