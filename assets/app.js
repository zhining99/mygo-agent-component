(function () {
  "use strict";

  const data = window.MYARC_DATA;
  if (!data) return;

  const labels = {
    actions: "操作",
    inputs: "输入",
    data: "数据展示",
    disclosure: "展开与导航",
    feedback: "反馈",
    text: "文本效果",
    special: "特殊",
    blocks: "页面块",
  };

  const state = { query: "", category: "all", kind: "all" };
  const search = document.getElementById("search");
  const nav = document.getElementById("categories");
  const filters = document.getElementById("kind-filters");
  const grid = document.getElementById("grid");
  const empty = document.getElementById("empty");
  const count = document.getElementById("result-count");
  const stats = document.getElementById("hero-stats");
  const dialog = document.getElementById("detail");
  const detailBody = document.getElementById("detail-body");

  function el(tag, className, text) {
    const node = document.createElement(tag);
    if (className) node.className = className;
    if (text !== undefined) node.textContent = text;
    return node;
  }

  function renderStats() {
    const rows = [
      [String(data.total), "个 Free 条目"],
      [String(data.ready), "个已实现组件"],
      [String(Object.keys(data.categories).length), "个类别"],
    ];
    stats.replaceChildren(
      ...rows.map(([value, label]) => {
        const stat = el("div", "stat");
        stat.append(el("strong", "", value), el("span", "", label));
        return stat;
      })
    );
  }

  function renderNav() {
    const entries = [["all", "全部", data.total]].concat(
      Object.entries(data.categories).map(([key, value]) => [
        key,
        labels[key] || key,
        value,
      ])
    );
    nav.replaceChildren(
      ...entries.map(([key, label, value]) => {
        const button = el("button", "category");
        button.type = "button";
        button.setAttribute("aria-current", String(state.category === key));
        button.append(el("span", "", label), el("span", "count", String(value)));
        button.addEventListener("click", () => {
          state.category = key;
          renderNav();
          render();
        });
        return button;
      })
    );
  }

  function renderFilters() {
    const entries = [
      ["all", "全部"],
      ["component", "组件"],
      ["block", "Blocks"],
    ];
    filters.replaceChildren(
      ...entries.map(([key, label]) => {
        const button = el("button", "kind-filter", label);
        button.type = "button";
        button.setAttribute("aria-pressed", String(state.kind === key));
        button.addEventListener("click", () => {
          state.kind = key;
          renderFilters();
          render();
        });
        return button;
      })
    );
  }

  function matches(item) {
    if (state.category !== "all" && item.category !== state.category) return false;
    if (state.kind !== "all" && item.kind !== state.kind) return false;
    const q = state.query.trim().toLowerCase();
    if (!q) return true;
    return [item.name, item.title, item.description, item.symbol, labels[item.category] || ""]
      .join(" ")
      .toLowerCase()
      .includes(q);
  }

  function cardFor(item) {
    const card = el("article", "card");
    const top = el("div", "card-top");
    const name = el("button", "card-name", item.name);
    name.type = "button";
    name.addEventListener("click", () => open(item));
    top.append(name, el("span", "card-kind", item.kind === "block" ? "block" : labels[item.category] || item.category));

    const foot = el("div", "card-foot");
    foot.append(
      el("span", "card-symbol", item.symbol),
      Object.assign(el("a", "card-source", "源码"), {
        href: item.sourceURL,
        target: "_blank",
        rel: "noreferrer",
      })
    );

    card.append(top, el("h3", "", item.title), el("p", "", item.description), foot);
    return card;
  }

  function render() {
    const items = data.items.filter(matches);
    count.textContent = `显示 ${items.length} / ${data.total} 项`;
    grid.replaceChildren(...items.map(cardFor));
    empty.hidden = items.length > 0;
  }

  function importLine(item) {
    return `import ${item.packageName} "${item.package}"`;
  }

  function open(item) {
    detailBody.replaceChildren();
    detailBody.append(
      el("p", "detail-name", item.name),
      el("h2", "", item.title),
      el("p", "detail-desc", item.description)
    );

    const dl = el("dl");
    const rows = [
      ["类别", labels[item.category] || item.category],
      ["类型", item.kind === "block" ? "页面块" : "组件"],
      ["Go 符号", item.symbol],
      ["源码文件", item.source],
    ];
    rows.forEach(([key, value]) => {
      const row = el("div", "detail-row");
      row.append(el("dt", "", key), el("dd", "", value));
      dl.append(row);
    });
    const importRow = el("div", "detail-row");
    const importValue = el("dd");
    importValue.append(el("code", "detail-code", importLine(item)));
    importRow.append(el("dt", "", "导入"), importValue);
    dl.append(importRow);
    detailBody.append(dl);

    const actions = el("div", "detail-actions");
    const copy = el("button", "", "复制导入语句");
    copy.type = "button";
    copy.addEventListener("click", async () => {
      try {
        await navigator.clipboard.writeText(importLine(item));
        copy.textContent = "已复制";
      } catch {
        copy.textContent = "请手动复制";
      }
    });
    const source = el("a", "", "查看源码");
    source.href = item.sourceURL;
    source.target = "_blank";
    source.rel = "noreferrer";
    actions.append(copy, source);
    detailBody.append(actions);

    if (location.hash !== "#" + item.name) {
      history.replaceState(null, "", "#" + item.name);
    }
    if (!dialog.open) dialog.showModal();
  }

  function openFromHash() {
    const name = decodeURIComponent(location.hash.slice(1));
    const item = data.items.find((entry) => entry.name === name);
    if (item) open(item);
  }

  search.addEventListener("input", () => {
    state.query = search.value;
    render();
  });

  document.addEventListener("keydown", (event) => {
    const typing = /^(INPUT|TEXTAREA)$/.test(document.activeElement.tagName);
    if (event.key === "/" && !typing && !dialog.open) {
      event.preventDefault();
      search.focus();
    }
    if (event.key === "Escape" && document.activeElement === search) {
      search.value = "";
      state.query = "";
      render();
      search.blur();
    }
  });

  document.getElementById("reset").addEventListener("click", () => {
    state.query = "";
    state.category = "all";
    state.kind = "all";
    search.value = "";
    renderNav();
    renderFilters();
    render();
  });

  dialog.addEventListener("close", () => {
    if (data.items.some((item) => location.hash === "#" + item.name)) {
      history.replaceState(null, "", location.pathname + location.search);
    }
  });

  window.addEventListener("hashchange", openFromHash);

  renderStats();
  renderNav();
  renderFilters();
  render();
  openFromHash();
})();
