const SESSION_CREATED = "session created";
const SUBAGENT_STARTED = "subagent started";

let daemonStream = null;
let daemonSink = null;
let daemonStreamDown = false;

function closeDaemonStream() {
  if (daemonStream) {
    daemonStream.close();
    daemonStream = null;
  }
}

function subscribeDaemonLog(sink) {
  daemonSink = sink || daemonSink;
  closeDaemonStream();
  daemonStream = new EventSource(`${API}/v1/log?replay=0`);
  daemonStream.onmessage = (e) => {
    let event;
    try {
      event = JSON.parse(e.data);
    } catch (err) {
      console.error("subscribeDaemonLog", err);
      return;
    }
    if (event.type !== "EventDaemonLog" || String(event.text || "").startsWith(SUBAGENT_STARTED)) {
      return;
    }
    if (raiseChat(event.text)) {
      if (daemonSink) {
        daemonSink(event.source, event.text);
      }
      return;
    }
    if (String(event.text || "").includes(SESSION_CREATED)) {
      renderChatList();
      if (daemonSink) {
        daemonSink(event.source, event.text);
      }
      return;
    }
    if (!daemonSink || !daemonSink(event.source, event.text)) {
      daemonLogToast(event.source, event.text);
    }
  };
  daemonStream.onopen = () => {
    if (daemonStreamDown) {
      daemonStreamDown = false;
      renderChatList();
    }
  };
  daemonStream.onerror = (err) => {
    daemonStreamDown = true;
    console.error("subscribeDaemonLog", err);
  };
}

window.addEventListener("pagehide", closeDaemonStream);

window.addEventListener("pageshow", function (e) {
  if (e.persisted && !daemonStream) {
    daemonStreamDown = true;
    subscribeDaemonLog();
  }
});
