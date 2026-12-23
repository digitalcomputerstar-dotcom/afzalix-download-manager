// Afzalix Download Manager — browser extension (IDM-style integration)
const APP = "http://127.0.0.1:17890";
const VIDEO_EXT = /\.(mp4|webm|mkv|mov|avi|m4v|flv|wmv)(\?|#|$)/i;
const STREAM_EXT = /\.(m3u8|mpd)(\?|#|$)/i;
const FILE_EXT = /\.(zip|rar|7z|tar|gz|iso|pdf|exe|msi|apk|mp3|m4a|aac|ogg|wav|flac|doc|docx|xls|xlsx|ppt|pptx)(\?|#|$)/i;
const SEGMENT_EXT = /\.(ts|m4s|aac)(\?|#|$)/i;

// tabId -> Map(url -> {url, kind, pageUrl, title, size})
const detected = new Map();

function kindOf(url, contentType = "") {
  const ct = contentType.toLowerCase();
  if (STREAM_EXT.test(url) || ct.includes("mpegurl") || ct.includes("dash+xml")) return "stream";
  if (VIDEO_EXT.test(url) || ct.startsWith("video/")) return "video";
  if (FILE_EXT.test(url)) return "file";
  return null;
}

function remember(tabId, item) {
  if (tabId < 0 || !item.url || item.url.startsWith("blob:") || item.url.startsWith("data:")) return;
  if (SEGMENT_EXT.test(item.url) && !STREAM_EXT.test(item.url)) return; // HLS chunks, not the video itself
  if (!detected.has(tabId)) detected.set(tabId, new Map());
  const map = detected.get(tabId);
  if (!map.has(item.url)) map.set(item.url, item);
  const count = map.size;
  chrome.action.setBadgeText({ tabId, text: count ? String(count) : "" });
  chrome.action.setBadgeBackgroundColor({ tabId, color: "#0ea5b7" });
}

chrome.webRequest.onHeadersReceived.addListener(
  (details) => {
    const headers = {};
    for (const h of details.responseHeaders || []) headers[h.name.toLowerCase()] = h.value;
    const kind = kindOf(details.url, headers["content-type"] || "");
    if (!kind) return;
    remember(details.tabId, {
      url: details.url,
      kind,
      size: parseInt(headers["content-length"] || "0", 10) || 0,
      pageUrl: details.initiator || "",
    });
  },
  { urls: ["<all_urls>"] },
  ["responseHeaders"]
);

chrome.webRequest.onBeforeRequest.addListener(
  (details) => {
    const kind = kindOf(details.url);
    if (kind === "stream" || kind === "video") {
      remember(details.tabId, { url: details.url, kind, size: 0, pageUrl: details.initiator || "" });
    }
  },
  { urls: ["<all_urls>"] }
);

chrome.tabs.onRemoved.addListener((tabId) => detected.delete(tabId));
chrome.tabs.onUpdated.addListener((tabId, info) => {
  if (info.status === "loading" && info.url) {
    detected.delete(tabId);
    chrome.action.setBadgeText({ tabId, text: "" });
  }
});

async function cookieHeader(url) {
  try {
    const cookies = await chrome.cookies.getAll({ url });
    return cookies.map((c) => `${c.name}=${c.value}`).join("; ");
  } catch {
    return "";
  }
}

async function sendToApp({ url, pageUrl = "", title = "", kind = "", formatId = "" }) {
  const cookie = await cookieHeader(url);
  const filename = title ? title.replace(/[<>:"/\\|?*]/g, "_").slice(0, 120) : "";
  let admKind = kind;
  if (/\.m3u8(\?|#|$)/i.test(url)) admKind = "hls";
  else if (/\.mpd(\?|#|$)/i.test(url)) admKind = "ytdlp";
  else if (VIDEO_EXT.test(url) || FILE_EXT.test(url)) admKind = "file";
  const res = await fetch(APP + "/api/add", {
    method: "POST",
    headers: { "Content-Type": "application/json", "X-ADM-Client": "extension" },
    body: JSON.stringify({
      url,
      pageUrl,
      referer: pageUrl,
      cookie,
      userAgent: navigator.userAgent,
      filename: admKind === "hls" && filename ? filename + ".ts" : "",
      kind: admKind,
      formatId,
      source: "extension",
    }),
  });
  if (!res.ok) throw new Error("app error " + res.status);
  return res.json();
}

function notify(title, message) {
  chrome.notifications.create({
    type: "basic",
    iconUrl: "icons/icon128.png",
    title,
    message,
  });
}

async function downloadWithApp(payload) {
  try {
    await sendToApp(payload);
    notify("Afzalix Download Manager", "Download start ho gaya ⬇");
  } catch (e) {
    notify(
      "Afzalix Download Manager band hai",
      "Pehle AfzalixDownloadManager.exe chalayein, phir dobara try karein."
    );
  }
}

// Pick the best detected media for a tab (for blob: players like YouTube,
// where the <video> src itself cannot be downloaded directly).
function bestForTab(tabId) {
  const map = detected.get(tabId);
  if (!map || !map.size) return null;
  const items = [...map.values()];
  const score = (i) =>
    (i.kind === "stream" ? 100 : 0) + (i.kind === "video" ? 50 : 0) + Math.min(i.size / 1e7, 40);
  return items.sort((a, b) => score(b) - score(a))[0];
}

chrome.runtime.onMessage.addListener((msg, sender, sendResponse) => {
  (async () => {
    if (msg.type === "download-video") {
      const tabId = sender.tab?.id ?? -1;
      let url = msg.url;
      if (!url || url.startsWith("blob:")) {
        const best = bestForTab(tabId);
        if (best) url = best.url;
      }
      if (!url || url.startsWith("blob:")) {
        // Page-level video (YouTube etc.): send the page URL, app uses video engine.
        url = msg.pageUrl;
      }
      await downloadWithApp({ url, pageUrl: msg.pageUrl, title: msg.title });
      sendResponse({ ok: true });
    } else if (msg.type === "get-detected-self") {
      const map = detected.get(sender.tab?.id ?? -1);
      sendResponse({ items: map ? [...map.values()] : [] });
    } else if (msg.type === "grab-all-links") {
      try {
        const [res] = await chrome.scripting.executeScript({
          target: { tabId: msg.tabId },
          func: () => [...document.querySelectorAll("a[href]")].map((a) => a.href),
        });
        const links = [...new Set((res?.result || []).filter(
          (u) => /^https?:/i.test(u) && (VIDEO_EXT.test(u) || STREAM_EXT.test(u) || FILE_EXT.test(u))))].slice(0, 100);
        if (!links.length) {
          notify("Afzalix Download Manager", "Is page par download walay links nahi mile.");
        } else {
          const tab = await chrome.tabs.get(msg.tabId).catch(() => null);
          const r = await fetch(APP + "/api/add-batch", {
            method: "POST",
            headers: { "Content-Type": "application/json", "X-ADM-Client": "extension" },
            body: JSON.stringify({ urls: links, pageUrl: tab?.url || "", startNow: true }),
          });
          const j = await r.json().catch(() => ({}));
          notify("Afzalix Download Manager", (j.added ?? links.length) + " links queue mein add ho gaye ⬇");
        }
      } catch (e) {
        notify("Afzalix Download Manager band hai", "Pehle app chalayein, phir dobara try karein.");
      }
      sendResponse({ ok: true });
    } else if (msg.type === "grab-images") {
      try {
        const [res] = await chrome.scripting.executeScript({
          target: { tabId: msg.tabId },
          func: () => [...document.images]
            .filter((i) => i.naturalWidth >= 200 && i.naturalHeight >= 200)
            .map((i) => i.currentSrc || i.src),
        });
        const links = [...new Set((res?.result || []).filter((u) => /^https?:/i.test(u)))].slice(0, 100);
        if (!links.length) {
          notify("Afzalix Download Manager", "Is page par bari tasaveer nahi mileen.");
        } else {
          const tab = await chrome.tabs.get(msg.tabId).catch(() => null);
          const r = await fetch(APP + "/api/add-batch", {
            method: "POST",
            headers: { "Content-Type": "application/json", "X-ADM-Client": "extension" },
            body: JSON.stringify({ urls: links, pageUrl: tab?.url || "", startNow: true }),
          });
          const j = await r.json().catch(() => ({}));
          notify("Afzalix Download Manager", (j.added ?? links.length) + " tasaveer queue mein add ho gayeen 🖼");
        }
      } catch (e) {
        notify("Afzalix Download Manager band hai", "Pehle app chalayein, phir dobara try karein.");
      }
      sendResponse({ ok: true });
    } else if (msg.type === "get-detected") {
      const map = detected.get(msg.tabId);
      sendResponse({ items: map ? [...map.values()] : [] });
    } else if (msg.type === "probe-url") {
      try {
        const r = await fetch(APP + "/api/probe", {
          method: "POST",
          headers: { "Content-Type": "application/json", "X-ADM-Client": "extension" },
          body: JSON.stringify({ url: msg.url, pageUrl: msg.pageUrl || "" }),
        });
        sendResponse(await r.json().catch(() => ({ options: [] })));
      } catch {
        sendResponse({ options: [] });
      }
    } else if (msg.type === "download-url") {
      await downloadWithApp({ url: msg.url, pageUrl: msg.pageUrl || "", title: msg.title || "",
        kind: msg.kind || "", formatId: msg.formatId || "" });
      sendResponse({ ok: true });
    } else if (msg.type === "ping") {
      try {
        const r = await fetch(APP + "/api/ping");
        sendResponse({ ok: r.ok, ...(await r.json().catch(() => ({}))) });
      } catch {
        sendResponse({ ok: false });
      }
    }
  })();
  return true;
});

// Right-click menu, IDM style
chrome.runtime.onInstalled.addListener(() => {
  chrome.contextMenus.create({
    id: "adm-download",
    title: "Download with Afzalix Download Manager",
    contexts: ["link", "video", "audio", "page"],
  });
  chrome.contextMenus.create({
    id: "adm-grab-all",
    title: "Download all links with Afzalix Download Manager",
    contexts: ["page"],
  });
});
chrome.contextMenus.onClicked.addListener((info, tab) => {
  if (info.menuItemId === "adm-grab-all" && tab?.id) {
    chrome.runtime.sendMessage({ type: "grab-all-links", tabId: tab.id }).catch(() => {});
    // runtime.sendMessage does not reach own listener; call the same path directly:
    (async () => {
      try {
        const [res] = await chrome.scripting.executeScript({
          target: { tabId: tab.id },
          func: () => [...document.querySelectorAll("a[href]")].map((a) => a.href),
        });
        const links = [...new Set((res?.result || []).filter(
          (u) => /^https?:/i.test(u) && (VIDEO_EXT.test(u) || STREAM_EXT.test(u) || FILE_EXT.test(u))))].slice(0, 100);
        if (links.length) {
          await fetch(APP + "/api/add-batch", {
            method: "POST",
            headers: { "Content-Type": "application/json", "X-ADM-Client": "extension" },
            body: JSON.stringify({ urls: links, pageUrl: tab.url || "", startNow: true }),
          });
          notify("Afzalix Download Manager", links.length + " links queue mein add ho gaye ⬇");
        } else {
          notify("Afzalix Download Manager", "Is page par download walay links nahi mile.");
        }
      } catch {
        notify("Afzalix Download Manager band hai", "Pehle app chalayein, phir dobara try karein.");
      }
    })();
    return;
  }
  const url = info.linkUrl || info.srcUrl || info.pageUrl;
  downloadWithApp({ url, pageUrl: info.pageUrl || tab?.url || "", title: tab?.title || "" });
});

// Catch browser downloads and hand them to the app (toggle in popup, default ON)
chrome.downloads.onDeterminingFilename.addListener((item, suggest) => {
  let suggested = false;
  const safeSuggest = () => { if (!suggested) { suggested = true; suggest(); } };
  setTimeout(safeSuggest, 4000); // app slow ho to browser download atke nahi
  chrome.storage.local.get({ intercept: true }, async ({ intercept }) => {
    const url = item.finalUrl || item.url;
    if (
      intercept &&
      /^https?:/i.test(url) &&
      (VIDEO_EXT.test(url) || STREAM_EXT.test(url) || FILE_EXT.test(url) ||
        /^(video|audio)\//i.test(item.mime || ""))
    ) {
      try {
        await sendToApp({ url, pageUrl: item.referrer || "", title: "" });
        chrome.downloads.cancel(item.id, () => chrome.downloads.erase({ id: item.id }));
        notify("Afzalix Download Manager", "Browser download app mein bhej diya gaya ⬇");
        return;
      } catch {
        // App band hai: browser ko khud download karne dein.
      }
    }
    safeSuggest();
  });
  return true;
});
