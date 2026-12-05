// AI chat page: posts to /chat (same origin) and renders the reply as text.
(function () {
  "use strict";
  var root = document.getElementById("chat");
  var form = document.getElementById("chat-form");
  var input = document.getElementById("chat-input");
  var log = document.getElementById("chat-log");
  var modelSelect = document.getElementById("chat-model");
  if (!root || !form || !input || !log) return;

  var history = [];
  var busy = false;

  function add(cls, text) {
    var li = document.createElement("li");
    li.className = cls;
    li.textContent = text; // textContent: model output is never parsed as HTML
    log.appendChild(li);
    li.scrollIntoView({ block: "end", behavior: "smooth" });
    return li;
  }

  form.addEventListener("submit", function (ev) {
    ev.preventDefault();
    var message = input.value.trim();
    if (!message || busy) return;
    busy = true;
    add("from-user", message);
    input.value = "";
    var pending = add("from-ai pending", root.dataset.thinking);

    fetch("/chat", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        message: message,
        model: modelSelect ? modelSelect.value : "",
        history: history.slice(-6)
      })
    })
      .then(function (res) {
        return res.json().then(function (data) { return { ok: res.ok, data: data }; });
      })
      .then(function (r) {
        if (!r.ok || !r.data.reply) throw new Error("bad response");
        pending.className = "from-ai";
        pending.textContent = r.data.reply;
        history.push({ role: "user", content: message }, { role: "assistant", content: r.data.reply });
      })
      .catch(function () {
        pending.className = "from-error";
        pending.textContent = root.dataset.error;
      })
      .finally(function () {
        busy = false;
        input.focus();
      });
  });

  input.addEventListener("keydown", function (ev) {
    if (ev.key === "Enter" && !ev.shiftKey) {
      ev.preventDefault();
      form.requestSubmit();
    }
  });
})();
