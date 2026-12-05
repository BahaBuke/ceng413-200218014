(function () {
  "use strict";
  var board = document.getElementById("board");
  if (!board || !board.dataset.live || !window.fetch || !window.DOMParser) return;
  var url = board.dataset.live;
  var busy = false;

  function refresh() {
    if (busy || document.hidden) return;
    busy = true;
    fetch(url, { credentials: "same-origin", headers: { "Accept": "text/html" } })
      .then(function (res) { return res.ok ? res.text() : Promise.reject(res.status); })
      .then(function (html) {
        var doc = new DOMParser().parseFromString(html, "text/html");
        var fresh = doc.getElementById("board");
        if (fresh && fresh.innerHTML !== board.innerHTML) board.innerHTML = fresh.innerHTML;
      })
      .catch(function () {})
      .then(function () { busy = false; });
  }

  setInterval(refresh, 5000);
  document.addEventListener("visibilitychange", refresh);
})();
