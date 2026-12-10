(function () {
  "use strict";

  var card = document.getElementById("node");
  var downloadButton = document.getElementById("node-download");
  var progress = document.getElementById("node-progress");
  var bar = document.getElementById("node-bar");
  var progressText = document.getElementById("node-progress-text");
  var nodesCard = document.getElementById("nodes");
  var nodeList = document.getElementById("node-list");
  var error = document.getElementById("node-error");

  var nodesSignature = "";

  function megabytes(bytes) {
    return (bytes / 1048576).toFixed(1) + " MB";
  }

  function showError(message) {
    error.classList.toggle("d-none", !message);
    error.textContent = message || "";
  }

  function renderDownload(status) {
    showError(status.error ? "Download failed: " + status.error : "");

    if (status.installed) {
      card.classList.add("d-none");
      nodesCard.classList.remove("d-none");
      return;
    }

    nodesCard.classList.add("d-none");
    card.classList.remove("d-none");
    downloadButton.disabled = status.downloading;

    if (!status.downloading) {
      progress.classList.add("d-none");
      progressText.classList.add("d-none");
      return;
    }

    var percent = status.total > 0
      ? Math.min(100, Math.round(status.downloaded * 100 / status.total))
      : 0;
    progress.classList.remove("d-none");
    progressText.classList.remove("d-none");
    bar.style.width = percent + "%";
    progress.setAttribute("aria-valuenow", percent);
    progressText.textContent = status.total > 0
      ? percent + "% of " + megabytes(status.total) + " (" + megabytes(status.downloaded) + ")"
      : megabytes(status.downloaded) + " downloaded";
  }

  function nodeRow(node) {
    var item = document.createElement("li");
    item.className = "list-group-item node-row";

    var dot = document.createElement("span");
    dot.className = "d-inline-block rounded-circle flex-shrink-0 " + (node.running ? "bg-success" : "bg-danger");
    dot.style.width = "12px";
    dot.style.height = "12px";
    dot.title = node.running ? "running" : "stopped";

    var label = document.createElement("span");
    label.className = "fw-semibold flex-shrink-0";
    label.textContent = "Node " + node.index;

    // The address sits between the name and the button, with an error below it
    // when the node has something to report.
    var middle = document.createElement("div");
    middle.className = "node-middle flex-grow-1";

    if (node.address) {
      var address = document.createElement("div");
      address.className = "node-address";
      address.textContent = node.address;
      address.title = node.address;
      middle.appendChild(address);
    }

    if (node.error) {
      var message = document.createElement("div");
      message.className = "node-error text-danger";
      message.textContent = node.error;
      middle.appendChild(message);
    }

    var action = document.createElement("button");
    action.type = "button";
    action.className = "btn btn-sm flex-shrink-0 " + (node.running ? "btn-secondary" : "btn-danger");
    action.textContent = (node.running ? "Stop Node " : "Start Node ") + node.index;
    action.addEventListener("click", function () {
      action.disabled = true;
      send(node.running ? "/nodes/stop" : "/nodes/start", node.index);
    });

    item.appendChild(dot);
    item.appendChild(label);
    item.appendChild(middle);
    item.appendChild(action);

    return item;
  }

  function renderNodes(payload) {
    var signature = JSON.stringify(payload);
    if (signature === nodesSignature) {
      return;
    }
    nodesSignature = signature;

    nodeList.textContent = "";
    (payload.nodes || []).forEach(function (node) {
      nodeList.appendChild(nodeRow(node));
    });
  }

  function send(path, index) {
    fetch(path + "?index=" + index, { method: "POST" })
      .then(function (response) { return response.json(); })
      .then(renderNodes)
      .catch(function () { showError("The Aint Desktop backend is not responding."); });
  }

  function refreshDownload() {
    fetch("/node/status", { cache: "no-store" })
      .then(function (response) { return response.json(); })
      .then(renderDownload)
      .catch(function () { /* the backend is not reachable yet */ });
  }

  function refreshNodes() {
    fetch("/nodes", { cache: "no-store" })
      .then(function (response) { return response.json(); })
      .then(renderNodes)
      .catch(function () { /* the backend is not reachable yet */ });
  }

  downloadButton.addEventListener("click", function () {
    downloadButton.disabled = true;
    fetch("/node/download", { method: "POST" }).then(refreshDownload).catch(refreshDownload);
  });

  refreshDownload();
  refreshNodes();
  setInterval(refreshDownload, 500);
  setInterval(refreshNodes, 1000);
})();
