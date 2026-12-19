(function () {
  const EXPAND_SVG =
    '<svg xmlns="http://www.w3.org/2000/svg" width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M15 3h6v6"/><path d="M9 21H3v-6"/><path d="M21 3l-7 7"/><path d="M3 21l7-7"/></svg>';
  const COLLAPSE_SVG =
    '<svg xmlns="http://www.w3.org/2000/svg" width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M4 14h6v6"/><path d="M20 10h-6V4"/><path d="M14 10l7-7"/><path d="M3 21l7-7"/></svg>';

  function currentTheme() {
    const scheme = document.body.getAttribute("data-md-color-scheme");
    return scheme === "slate" ? "dark" : "light";
  }

  function pushTheme(frame) {
    if (!frame || !frame.contentWindow) return;
    frame.contentWindow.postMessage({ type: "anatomy-theme", theme: currentTheme() }, "*");
  }

  function syncAllThemes() {
    document.querySelectorAll("iframe.anatomy-embed").forEach(pushTheme);
  }

  function updateButton(btn, isFull) {
    btn.innerHTML = (isFull ? COLLAPSE_SVG : EXPAND_SVG) + "<span>" + (isFull ? "Salir de pantalla completa" : "Pantalla completa") + "</span>";
    btn.setAttribute("aria-pressed", isFull ? "true" : "false");
    btn.title = isFull ? "Salir de pantalla completa (Esc)" : "Ver animación a pantalla completa";
  }

  function toggleExpanded(wrap, btn) {
    const isNativeFull = document.fullscreenElement === wrap;
    const isFallbackFull = wrap.classList.contains("is-expanded");

    if (isNativeFull) {
      document.exitFullscreen().catch(() => {});
      return;
    }
    if (isFallbackFull) {
      wrap.classList.remove("is-expanded");
      document.body.classList.remove("anatomy-lock-scroll");
      updateButton(btn, false);
      return;
    }

    if (wrap.requestFullscreen) {
      wrap.requestFullscreen().catch(() => {
        wrap.classList.add("is-expanded");
        document.body.classList.add("anatomy-lock-scroll");
        updateButton(btn, true);
      });
    } else {
      wrap.classList.add("is-expanded");
      document.body.classList.add("anatomy-lock-scroll");
      updateButton(btn, true);
    }
  }

  function initAnatomyEmbeds() {
    document.querySelectorAll("iframe.anatomy-embed").forEach((frame) => {
      if (frame.dataset.bound === "true") {
        pushTheme(frame);
        return;
      }
      frame.dataset.bound = "true";

      // Wrap iframe so we can offer a clean fullscreen button
      const wrap = document.createElement("div");
      wrap.className = "anatomy-wrap";
      frame.parentNode.insertBefore(wrap, frame);

      const bar = document.createElement("div");
      bar.className = "anatomy-toolbar";

      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = "anatomy-fs-btn";
      updateButton(btn, false);
      btn.addEventListener("click", () => toggleExpanded(wrap, btn));

      bar.appendChild(btn);
      wrap.appendChild(bar);
      wrap.appendChild(frame);

      frame.addEventListener("load", () => pushTheme(frame));
      pushTheme(frame);
    });
  }

  document.addEventListener("fullscreenchange", () => {
    document.querySelectorAll(".anatomy-wrap").forEach((wrap) => {
      const btn = wrap.querySelector(".anatomy-fs-btn");
      if (!btn) return;
      const isFull = document.fullscreenElement === wrap || wrap.classList.contains("is-expanded");
      updateButton(btn, isFull);
    });
  });

  document.addEventListener("keydown", (event) => {
    if (event.key !== "Escape") return;
    document.querySelectorAll(".anatomy-wrap.is-expanded").forEach((wrap) => {
      wrap.classList.remove("is-expanded");
      document.body.classList.remove("anatomy-lock-scroll");
      const btn = wrap.querySelector(".anatomy-fs-btn");
      if (btn) updateButton(btn, false);
    });
  });

  window.addEventListener("message", (event) => {
    const data = event.data;
    if (!data || data.type !== "anatomy-resize" || typeof data.height !== "number") return;
    document.querySelectorAll("iframe.anatomy-embed").forEach((frame) => {
      if (frame.contentWindow === event.source) {
        const wrap = frame.closest(".anatomy-wrap");
        const isFull = wrap && (document.fullscreenElement === wrap || wrap.classList.contains("is-expanded"));
        if (!isFull) {
          frame.style.height = Math.ceil(data.height) + "px";
        }
      }
    });
  });

  new MutationObserver((mutations) => {
    for (const m of mutations) {
      if (m.attributeName === "data-md-color-scheme") {
        syncAllThemes();
        break;
      }
    }
  }).observe(document.body, { attributes: true, attributeFilter: ["data-md-color-scheme"] });

  if (typeof document$ !== "undefined" && document$.subscribe) {
    document$.subscribe(initAnatomyEmbeds);
  } else {
    document.addEventListener("DOMContentLoaded", initAnatomyEmbeds);
  }
})();
