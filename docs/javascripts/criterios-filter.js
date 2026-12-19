(function () {
  const RA_INFO = {
    RA1: {
      peso: 2,
      titulo:
        "RA1. Selecciona las arquitecturas y tecnologías de programación web en entorno servidor, analizando sus capacidades y características propias.",
    },
    RA2: {
      peso: 10,
      titulo:
        "RA2. Escribe sentencias ejecutables por un servidor web reconociendo y aplicando procedimientos de integración del código en lenguajes de marcas.",
    },
    RA3: {
      peso: 20,
      titulo:
        "RA3. Escribe bloques de sentencias embebidos en lenguajes de marcas, seleccionando y utilizando las estructuras de programación.",
    },
    RA4: {
      peso: 15,
      titulo:
        "RA4. Desarrolla aplicaciones web embebidas en lenguajes de marcas analizando e incorporando funcionalidades según especificaciones.",
    },
    RA5: {
      peso: 10,
      titulo:
        "RA5. Desarrolla aplicaciones web identificando y aplicando mecanismos para separar el código de presentación de la lógica de negocio.",
    },
    RA6: {
      peso: 10,
      titulo:
        "RA6. Desarrolla aplicaciones web de acceso a almacenes de datos, aplicando medidas para mantener la seguridad y la integridad de la información.",
    },
    RA7: {
      peso: 15,
      titulo:
        "RA7. Desarrolla servicios web reutilizables y accesibles mediante protocolos web, verificando su funcionamiento.",
    },
    RA8: {
      peso: 8,
      titulo:
        "RA8. Genera páginas web dinámicas analizando y utilizando tecnologías y frameworks del servidor web que añadan código al lenguaje de marcas.",
    },
    RA9: {
      peso: 10,
      titulo:
        "RA9. Desarrolla aplicaciones web híbridas seleccionando y utilizando tecnologías, frameworks servidor y repositorios heterogéneos de información.",
    },
  };

  function formatPercent(value) {
    return (
      value.toLocaleString("es-ES", {
        minimumFractionDigits: 2,
        maximumFractionDigits: 2,
      }) + " %"
    );
  }

  function initCriteriaFilter() {
    const widget = document.querySelector("[data-ce-filter-widget]");
    if (!widget || widget.dataset.initialized === "true") return;
    widget.dataset.initialized = "true";

    const pills = Array.from(widget.querySelectorAll(".ce-pill"));
    const searchInput = widget.querySelector(".ce-search-input");
    const rows = Array.from(widget.querySelectorAll("tbody tr[data-ra]"));
    const emptyRow = widget.querySelector(".ce-empty-row");
    const banner = widget.querySelector(".ce-ra-banner");
    const countEl = widget.querySelector("[data-ce-count]");
    const raSumEl = widget.querySelector("[data-ce-ra-sum]");
    const globalSumEl = widget.querySelector("[data-ce-global-sum]");
    const footRaSumEl = widget.querySelector("[data-ce-foot-ra]");
    const footGlobalSumEl = widget.querySelector("[data-ce-foot-global]");

    // Resolve each RA link dynamically from the rendered table so it never breaks if the page moves
    const raHrefMap = {};
    rows.forEach((row) => {
      const ra = row.dataset.ra;
      if (ra && !raHrefMap[ra]) {
        const tag = row.querySelector(".ce-ra-tag");
        if (tag && tag.getAttribute("href")) {
          raHrefMap[ra] = tag.getAttribute("href");
        }
      }
    });

    let activeRa = "ALL";
    let query = "";

    function applyFilter() {
      const normalized = query.trim().toLowerCase();
      let visibleCount = 0;
      let sumRa = 0;
      let sumGlobal = 0;

      rows.forEach((row) => {
        const ra = row.dataset.ra;
        const text = row.textContent.toLowerCase();
        const matchesRa = activeRa === "ALL" || ra === activeRa;
        const matchesQuery = !normalized || text.includes(normalized);
        const visible = matchesRa && matchesQuery;

        row.hidden = !visible;
        if (visible) {
          visibleCount += 1;
          sumRa += parseFloat(row.dataset.pesoRa || "0");
          sumGlobal += parseFloat(row.dataset.pesoGlobal || "0");
        }
      });

      if (emptyRow) {
        emptyRow.hidden = visibleCount > 0;
      }

      if (countEl) {
        countEl.textContent = String(visibleCount);
      }

      const raSumText = activeRa === "ALL" ? "—" : formatPercent(sumRa);
      const globalSumText = formatPercent(sumGlobal);

      if (raSumEl) raSumEl.textContent = raSumText;
      if (globalSumEl) globalSumEl.textContent = globalSumText;
      if (footRaSumEl) footRaSumEl.textContent = raSumText;
      if (footGlobalSumEl) footGlobalSumEl.textContent = globalSumText;

      if (banner) {
        if (activeRa !== "ALL" && RA_INFO[activeRa]) {
          const info = RA_INFO[activeRa];
          const href = raHrefMap[activeRa] || "resultados-aprendizaje/" + activeRa.toLowerCase() + "/";
          banner.hidden = false;
          banner.innerHTML =
            "<strong>" +
            info.titulo +
            "</strong> · Peso en el módulo: <strong>" +
            info.peso +
            " %</strong> · <a href=\"" +
            href +
            "\">Abrir ficha del " +
            activeRa +
            "</a>";
        } else {
          banner.hidden = true;
          banner.textContent = "";
        }
      }
    }

    pills.forEach((pill) => {
      pill.addEventListener("click", () => {
        activeRa = pill.dataset.ra || "ALL";
        pills.forEach((p) => {
          const isCurrent = p === pill;
          p.classList.toggle("is-active", isCurrent);
          p.setAttribute("aria-pressed", isCurrent ? "true" : "false");
        });
        applyFilter();
      });
    });

    if (searchInput) {
      searchInput.addEventListener("input", (event) => {
        query = event.target.value || "";
        applyFilter();
      });
    }

    applyFilter();
  }

  if (typeof document$ !== "undefined" && document$.subscribe) {
    document$.subscribe(initCriteriaFilter);
  } else {
    document.addEventListener("DOMContentLoaded", initCriteriaFilter);
  }
})();
