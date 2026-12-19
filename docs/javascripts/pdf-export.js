(function () {
  const PDF_ICON =
    '<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M6 18H4a2 2 0 0 1-2-2v-5a2 2 0 0 1 2-2h16a2 2 0 0 1 2 2v5a2 2 0 0 1-2 2h-2"/><path d="M6 9V3a1 1 0 0 1 1-1h10a1 1 0 0 1 1 1v6"/><rect x="6" y="14" width="12" height="8" rx="1"/></svg>';

  let printState = null;

  function syncIframesTheme(theme) {
    document.querySelectorAll("iframe.anatomy-embed").forEach((frame) => {
      if (frame.loading === "lazy") {
        frame.loading = "eager";
      }
      if (frame.contentWindow) {
        frame.contentWindow.postMessage({ type: "anatomy-theme", theme }, "*");
      }
    });
  }

  function prepareForPrint() {
    if (printState) return;
    const prevScheme = document.body.getAttribute("data-md-color-scheme");
    const closedDetails = [];
    document.querySelectorAll("details:not([open])").forEach((el) => {
      closedDetails.push(el);
      el.setAttribute("open", "");
    });

    printState = { prevScheme, closedDetails };

    if (prevScheme === "slate") {
      document.body.setAttribute("data-md-color-scheme", "default");
    }
    syncIframesTheme("light");
  }

  function restoreAfterPrint() {
    if (!printState) return;
    const { prevScheme, closedDetails } = printState;
    printState = null;

    if (prevScheme) {
      document.body.setAttribute("data-md-color-scheme", prevScheme);
      syncIframesTheme(prevScheme === "slate" ? "dark" : "light");
    }
    closedDetails.forEach((el) => el.removeAttribute("open"));
  }

  function triggerPdfPrint() {
    prepareForPrint();
    window.setTimeout(() => {
      window.print();
    }, 180);
  }

  function ensurePdfButton() {
    const header = document.querySelector(".md-header__inner");
    if (!header) return;
    if (header.querySelector(".dwes-pdf-export")) return;

    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = "md-header__button md-icon dwes-pdf-export";
    btn.innerHTML = PDF_ICON;
    const label = "Guardar o imprimir esta página en PDF";
    btn.title = label;
    btn.setAttribute("aria-label", label);
    btn.addEventListener("click", triggerPdfPrint);

    const tocToggle = header.querySelector(".dwes-toc-toggle");
    if (tocToggle) {
      header.insertBefore(btn, tocToggle);
    } else {
      header.appendChild(btn);
    }
  }

  window.addEventListener("beforeprint", prepareForPrint);
  window.addEventListener("afterprint", restoreAfterPrint);

  if (typeof document$ !== "undefined" && document$.subscribe) {
    document$.subscribe(ensurePdfButton);
  } else {
    document.addEventListener("DOMContentLoaded", ensurePdfButton);
  }
})();
