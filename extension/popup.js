const $ = (id) => document.getElementById(id);
const fmt = (n) => {
  if (!n) return "";
  const u = ["B", "KB", "MB", "GB"];
  let i = 0;
  while (n >= 1024 && i < 3) { n /= 1024; i++; }
  return n.toFixed(1) + " " + u[i];
};

chrome.runtime.sendMessage({ type: "ping" }, (r) => {
  const on = r && r.ok;
  $("status").innerHTML = `<span class="dot ${on ? "on" : ""}"></span>` +
    (on ? `Connected · v${r.version}` : "App band hai — AfzalixDownloadManager.exe chalayein");
});

chrome.tabs.query({ active: true, currentWindow: true }, ([tab]) => {
  if (!tab) return;
  chrome.runtime.sendMessage({ type: "get-detected", tabId: tab.id }, (r) => {
    const items = (r && r.items) || [];
    if (!items.length) return;
    $("list").innerHTML = "";
    for (const item of items) {
      const div = document.createElement("div");
      div.className = "item";
      div.innerHTML = `<span class="badge">${item.kind}</span><div class="u"></div>
        <span style="font-size:11px;color:#93a5c9">${fmt(item.size)}</span><button>⬇</button>`;
      div.querySelector(".u").textContent = item.url;
      div.querySelector("button").onclick = () => {
        chrome.runtime.sendMessage(
          { type: "download-url", url: item.url, pageUrl: tab.url, title: tab.title },
          () => window.close()
        );
      };
      $("list").appendChild(div);
    }
  });
  $("add").onclick = () => {
    const url = $("url").value.trim();
    if (!url) return;
    chrome.runtime.sendMessage({ type: "download-url", url, pageUrl: tab.url, title: "" }, () => window.close());
  };
});

chrome.storage.local.get({ intercept: true }, ({ intercept }) => {
  $("intercept").checked = intercept;
});
$("intercept").onchange = () => chrome.storage.local.set({ intercept: $("intercept").checked });
$("grab").onclick = () => {
  chrome.tabs.query({ active: true, currentWindow: true }, ([tab]) => {
    if (!tab) return;
    chrome.runtime.sendMessage({ type: "grab-all-links", tabId: tab.id }, () => window.close());
  });
};
$("open").onclick = () => chrome.tabs.create({ url: "http://127.0.0.1:17890/" });

$("grabImages").onclick = () => {
  chrome.tabs.query({ active: true, currentWindow: true }, ([tab]) => {
    if (tab) chrome.runtime.sendMessage({ type: "grab-images", tabId: tab.id }, () => window.close());
  });
};
