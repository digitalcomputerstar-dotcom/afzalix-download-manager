// Afzalix Download Manager — IDM-style "Download this video" button
(function () {
  if (window.__admInjected) return;
  window.__admInjected = true;

  const btn = document.createElement("button");
  btn.textContent = "⬇ Download this video";
  btn.style.cssText = [
    "position:fixed", "z-index:2147483647", "display:none",
    "background:linear-gradient(135deg,#2563eb,#0ea5b7)", "color:#fff",
    "border:none", "border-radius:8px", "padding:8px 14px",
    "font:600 13px Segoe UI,Arial,sans-serif", "cursor:pointer",
    "box-shadow:0 4px 16px rgba(0,0,0,.45)",
  ].join(";");
  document.documentElement.appendChild(btn);

  let currentVideo = null;
  let hideTimer = null;

  function place() {
    if (!currentVideo) return;
    const r = currentVideo.getBoundingClientRect();
    if (r.width < 160 || r.height < 90 || r.bottom < 0 || r.top > innerHeight) {
      btn.style.display = "none";
      return;
    }
    btn.style.display = "block";
    btn.style.top = Math.max(8, r.top + 10) + "px";
    btn.style.left = Math.max(8, r.right - btn.offsetWidth - 10) + "px";
  }

  function show(video) {
    currentVideo = video;
    clearTimeout(hideTimer);
    place();
    // Button video ke saath rehta hai (IDM panel ki tarah), gayab nahi hota
    clearTimeout(hideTimer);
  }

  function hook(video) {
    if (video.__admHooked) return;
    video.__admHooked = true;
    video.addEventListener("mouseenter", () => show(video));
    video.addEventListener("play", () => show(video));
    video.addEventListener("click", () => show(video));
  }

  function scan() {
    document.querySelectorAll("video").forEach(hook);
  }
  scan();
  new MutationObserver(scan).observe(document.documentElement, { childList: true, subtree: true });
  addEventListener("scroll", place, true);
  addEventListener("resize", place);
  btn.addEventListener("mouseenter", () => clearTimeout(hideTimer));
  setInterval(() => {
    if (currentVideo && document.contains(currentVideo)) place();
    else scan();
  }, 1200);

  // Quality menu (IDM style): click par detected streams/videos ki list
  const menu = document.createElement("div");
  menu.style.cssText = [
    "position:fixed", "z-index:2147483647", "display:none", "min-width:280px", "max-width:380px",
    "background:#fff", "color:#1a1a1a", "border:1px solid #8aa3bf", "border-radius:8px",
    "box-shadow:0 10px 34px rgba(0,0,0,.4)", "font:13px Segoe UI,Arial,sans-serif", "overflow:hidden",
  ].join(";");
  document.documentElement.appendChild(menu);

  function sendDownload(url) {
    menu.style.display = "none";
    btn.textContent = "⏳ Bhej raha hai…";
    chrome.runtime.sendMessage(
      { type: "download-video", url, pageUrl: location.href, title: document.title },
      () => {
        btn.textContent = "✅ Download start ho gaya";
        setTimeout(() => {
          btn.textContent = "⬇ Download this video";
          btn.style.display = "none";
        }, 2200);
      }
    );
  }

  function menuItem(label, sub, url) {
    const d = document.createElement("div");
    d.style.cssText = "padding:9px 13px;cursor:pointer;border-bottom:1px solid #e8eef6";
    d.innerHTML = "";
    const b = document.createElement("div");
    b.textContent = label;
    b.style.fontWeight = "600";
    const s = document.createElement("div");
    s.textContent = sub;
    s.style.cssText = "font-size:11px;color:#5a6d85;word-break:break-all";
    d.append(b, s);
    d.addEventListener("mouseenter", () => (d.style.background = "#dcebfb"));
    d.addEventListener("mouseleave", () => (d.style.background = "#fff"));
    d.addEventListener("click", () => sendDownload(url));
    return d;
  }

  btn.addEventListener("click", (e) => {
    e.preventDefault();
    e.stopPropagation();
    clearTimeout(hideTimer);
    let url = "";
    if (currentVideo) {
      url = currentVideo.currentSrc || currentVideo.src || "";
      if (!url) {
        const src = currentVideo.querySelector("source[src]");
        if (src) url = src.src;
      }
    }
    menu.innerHTML = "";
    const head = document.createElement("div");
    head.textContent = "⬇ Afzalix Download Manager — quality choose karein";
    head.style.cssText =
      "padding:9px 13px;color:#fff;font-weight:600;background:linear-gradient(180deg,#2b6cb0,#1a4f82)";
    menu.appendChild(head);
    menu.appendChild(menuItem("Best quality (auto)", document.title, url));
    chrome.runtime.sendMessage({ type: "get-detected-self" }, (r) => {
      const items = (r && r.items) || [];
      for (const item of items.slice(0, 8)) {
        const name = item.url.split("/").pop().split("?")[0] || item.kind;
        menu.appendChild(
          menuItem(
            (item.kind === "stream" ? "📡 Stream: " : "🎬 ") + name,
            item.url,
            item.url
          )
        );
      }
      chrome.runtime.sendMessage(
        { type: "probe-url", url: location.href, pageUrl: location.href },
        (pr) => {
          const opts = (pr && pr.options) || [];
          for (const o of opts.slice(0, 8)) {
            const d = menuItem("🎬 " + o.label, pr.title || location.href, location.href);
            d.onclick = () => {
              menu.style.display = "none";
              btn.textContent = "⏳ Bhej raha hai…";
              chrome.runtime.sendMessage(
                { type: "download-url", url: location.href, pageUrl: location.href,
                  title: document.title, kind: o.kind, formatId: o.formatId },
                () => { btn.textContent = "✅ Download start ho gaya";
                  setTimeout(() => (btn.textContent = "⬇ Download this video"), 2200); }
              );
            };
            menu.appendChild(d);
          }
          const r3 = btn.getBoundingClientRect();
          menu.style.top = Math.min(r3.bottom + 6, innerHeight - menu.offsetHeight - 10) + "px";
        }
      );
      const r2 = btn.getBoundingClientRect();
      menu.style.display = "block";
      menu.style.top = Math.min(r2.bottom + 6, innerHeight - menu.offsetHeight - 10) + "px";
      menu.style.left = Math.max(8, Math.min(r2.left, innerWidth - 390)) + "px";
    });
  });
  document.addEventListener("click", (e) => {
    if (!menu.contains(e.target) && e.target !== btn) menu.style.display = "none";
  });
})();
