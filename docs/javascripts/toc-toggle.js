(function () {
  const STORAGE_KEY = "dwes-toc-hidden";
  const ICON_SHOW =
    '<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect width="18" height="18" x="3" y="3" rx="2"/><path d="M15 3v18"/><path d="m10 9-3 3 3 3"/></svg>';
  const ICON_HIDE =
    '<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect width="18" height="18" x="3" y="3" rx="2"/><path d="M15 3v18"/><path d="m8 9 3 3-3 3"/></svg>';

  function isHidden() {
    return document.documentElement.classList.contains("dwes-toc-hidden");
  }

  function pageHasToc() {
    const toc = document.querySelector(".md-sidebar--secondary[data-md-type='toc']");
    if (!toc || toc.hasAttribute("hidden")) return false;
    return toc.querySelectorAll(".md-nav__link").length > 0;
  }

  function applyStoredState() {
    try {
      const saved = localStorage.getItem(STORAGE_KEY);
      document.documentElement.classList.toggle("dwes-toc-hidden", saved === "true");
    } catch (_) {
      // Ignore storage restrictions
    }
  }

  function updateButton(btn) {
    if (!btn) return;
    const hidden = isHidden();
    const hasToc = pageHasToc();
    btn.hidden = !hasToc;
    btn.innerHTML = hidden ? ICON_SHOW : ICON_HIDE;
    const label = hidden ? "Mostrar tabla de contenidos" : "Ocultar tabla de contenidos";
    btn.title = label;
    btn.setAttribute("aria-label", label);
    btn.setAttribute("aria-pressed", hidden ? "true" : "false");
  }

  function ensureButton() {
    const header = document.querySelector(".md-header__inner");
    if (!header) return null;
    let btn = header.querySelector(".dwes-toc-toggle");
    if (!btn) {
      btn = document.createElement("button");
      btn.type = "button";
      btn.className = "md-header__button md-icon dwes-toc-toggle";
      btn.addEventListener("click", () => {
        const nextHidden = !isHidden();
        document.documentElement.classList.toggle("dwes-toc-hidden", nextHidden);
        try {
          localStorage.setItem(STORAGE_KEY, String(nextHidden));
        } catch (_) {}
        updateButton(btn);
        // Notify embedded figures to recalculate height for the new column width
        window.dispatchEvent(new Event("resize"));
      });
      header.appendChild(btn);
    }
    return btn;
  }

  function initTocToggle() {
    applyStoredState();
    const btn = ensureButton();
    updateButton(btn);
  }

  applyStoredState();
  if (typeof document$ !== "undefined" && document$.subscribe) {
    document$.subscribe(initTocToggle);
  } else {
    document.addEventListener("DOMContentLoaded", initTocToggle);
  }
})();
