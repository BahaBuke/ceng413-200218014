// Fake live console for the landing page. Every line is generated here in the
// browser; nothing is read from the server or any real system.
(function () {
  "use strict";
  var list = document.getElementById("console-lines");
  if (!list) return;
  if (window.matchMedia && window.matchMedia("(prefers-reduced-motion: reduce)").matches) return;

  var lines = [
    ["ok", "healthz → 200 (2 ms)"],
    ["ok", "readyz → 200 (1 ms)"],
    ["info", "stage lint: gofmt + go vet → PASS"],
    ["info", "stage test: go test ./... coverage ≥ 80% → PASS"],
    ["info", "stage sast: gosec → 0 findings"],
    ["info", "stage secrets: no keys in repository → PASS"],
    ["info", "stage deps: govulncheck → no known vulnerabilities"],
    ["info", "stage docker: pinned base image, USER 65532 → PASS"],
    ["ok", "quality gate: PASSED"],
    ["info", "build: golang:1.26-alpine → alpine:3.21"],
    ["info", "image: non-root, HEALTHCHECK /healthz"],
    ["info", "deploy: rolling update 1/1 ready"],
    ["ok", "probe startup /healthz → 200"],
    ["ok", "probe readiness /readyz → 200"],
    ["info", "config: settings read from environment"],
    ["warn", "SIGTERM test: draining in-flight requests (≤ 20 s)"],
    ["ok", "shutdown drained cleanly, new pod ready"],
    ["info", "pcb: trace check U1 ↔ J3 continuity ok"],
    ["info", "pcb: 3.3 V rail nominal, 42 °C"],
    ["ok", "students online: CENG413 lab"]
  ];
  var label = { ok: "[ ok ]", info: "[info]", warn: "[warn]" };
  var start = Date.now();
  var i = 0;

  function stamp() {
    var s = Math.floor((Date.now() - start) / 1000) + 4;
    var h = Math.floor(s / 3600), m = Math.floor(s / 60) % 60, sec = s % 60;
    return [h, m, sec].map(function (n) { return n < 10 ? "0" + n : String(n); }).join(":");
  }

  function add() {
    var item = lines[i % lines.length];
    i++;
    var li = document.createElement("li");
    var ts = document.createElement("span");
    ts.className = "ts";
    ts.textContent = stamp();
    var tag = document.createElement("span");
    tag.className = item[0];
    tag.textContent = label[item[0]];
    li.appendChild(ts);
    li.appendChild(document.createTextNode(" "));
    li.appendChild(tag);
    li.appendChild(document.createTextNode(" " + item[1]));
    list.appendChild(li);
    while (list.children.length > 9) list.removeChild(list.firstElementChild);
  }

  setInterval(add, 1400);
})();
