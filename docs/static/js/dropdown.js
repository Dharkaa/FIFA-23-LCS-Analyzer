/* Dropdown kustom untuk semua <select> dan <input list="..."> (datalist).
 *
 * - Panel muncul sedikit di bawah tombol/kolom, bukan menutupinya.
 * - Tinggi panel dibatasi agar hanya beberapa item terlihat (atur lewat
 *   CSS variable --dd-visible di style.css), sisanya di-scroll.
 * - Elemen asli tetap dipakai sebagai sumber nilai: form.elements, .value,
 *   dan event "change" bekerja seperti sebelumnya, jadi script lain tidak perlu diubah.
 */
(function () {
  "use strict";

  var uid = 0;
  var openInstance = null;

  function el(tag, cls, attrs) {
    var e = document.createElement(tag);
    if (cls) e.className = cls;
    if (attrs) Object.keys(attrs).forEach(function (k) { e.setAttribute(k, attrs[k]); });
    return e;
  }

  function fire(target, type) {
    target.dispatchEvent(new Event(type, { bubbles: true }));
  }

  function labelFor(control) {
    return control.id ? document.querySelector('label[for="' + control.id + '"]') : null;
  }

  function closeOpen() { if (openInstance) openInstance.close(); }

  document.addEventListener("mousedown", function (ev) {
    if (openInstance && !openInstance.root.contains(ev.target)) openInstance.close();
  });
  window.addEventListener("resize", closeOpen);

  /* ---------- Bagian bersama: panel daftar opsi ---------- */
  function Base(root, control) {
    this.root = root;
    this.control = control;
    this.items = [];      // [{value, label, disabled}]
    this.visible = [];    // indeks item yang ditampilkan (setelah filter)
    this.active = -1;     // posisi aktif di this.visible
    this.listId = "dd-list-" + (++uid);
    this.panel = el("div", "dd-panel", { role: "listbox", id: this.listId, tabindex: "-1" });
    root.appendChild(this.panel);
    var self = this;
    this.panel.addEventListener("mousedown", function (ev) { ev.preventDefault(); });
    this.panel.addEventListener("click", function (ev) {
      var opt = ev.target.closest(".dd-option");
      if (opt && !opt.classList.contains("is-disabled")) self.choose(Number(opt.dataset.index));
    });
    this.panel.addEventListener("mousemove", function (ev) {
      var opt = ev.target.closest(".dd-option");
      if (opt) self.setActive(Number(opt.dataset.pos), false);
    });
  }

  Base.prototype.isOpen = function () { return this.root.classList.contains("is-open"); };

  Base.prototype.renderList = function () {
    var self = this, cur = this.currentValue(), html = "";
    if (!this.visible.length) {
      html = '<div class="dd-empty">Tidak ada pilihan</div>';
    }
    this.visible.forEach(function (idx, pos) {
      var it = self.items[idx];
      var sel = it.value === cur;
      html += '<div class="dd-option' + (sel ? " is-selected" : "") + (it.disabled ? " is-disabled" : "") +
        '" role="option" id="' + self.listId + "-" + pos + '" data-index="' + idx + '" data-pos="' + pos +
        '" aria-selected="' + sel + '" title="' + escapeHtml(it.label) + '">' + escapeHtml(it.label) + "</div>";
    });
    this.panel.innerHTML = html;
  };

  Base.prototype.open = function () {
    if (this.control.disabled) return;
    if (openInstance && openInstance !== this) openInstance.close();
    this.refreshItems();
    this.renderList();
    this.root.classList.add("is-open");
    this.ariaHost().setAttribute("aria-expanded", "true");
    openInstance = this;
    var cur = this.currentValue(), self = this, pos = -1;
    this.visible.forEach(function (idx, p) { if (pos < 0 && self.items[idx].value === cur) pos = p; });
    this.setActive(pos, true, true);
  };

  Base.prototype.close = function () {
    this.root.classList.remove("is-open");
    this.ariaHost().setAttribute("aria-expanded", "false");
    this.ariaHost().removeAttribute("aria-activedescendant");
    this.active = -1;
    if (openInstance === this) openInstance = null;
  };

  Base.prototype.toggle = function () { this.isOpen() ? this.close() : this.open(); };

  Base.prototype.setActive = function (pos, scroll, center) {
    var prev = this.panel.querySelector(".dd-option.is-active");
    if (prev) prev.classList.remove("is-active");
    this.active = pos;
    if (pos < 0) { this.ariaHost().removeAttribute("aria-activedescendant"); return; }
    var node = this.panel.querySelector('[data-pos="' + pos + '"]');
    if (!node) return;
    node.classList.add("is-active");
    this.ariaHost().setAttribute("aria-activedescendant", node.id);
    if (!scroll) return;
    var p = this.panel;
    if (center) {
      p.scrollTop = node.offsetTop - (p.clientHeight - node.offsetHeight) / 2;
    } else if (node.offsetTop < p.scrollTop) {
      p.scrollTop = node.offsetTop - 6;
    } else if (node.offsetTop + node.offsetHeight > p.scrollTop + p.clientHeight) {
      p.scrollTop = node.offsetTop + node.offsetHeight - p.clientHeight + 6;
    }
  };

  Base.prototype.move = function (delta) {
    var n = this.visible.length;
    if (!n) return;
    var pos = this.active < 0 ? (delta > 0 ? 0 : n - 1) : Math.min(n - 1, Math.max(0, this.active + delta));
    this.setActive(pos, true);
  };

  Base.prototype.handleNavKey = function (ev) {
    switch (ev.key) {
      case "ArrowDown": ev.preventDefault(); this.isOpen() ? this.move(1) : this.open(); return true;
      case "ArrowUp": ev.preventDefault(); this.isOpen() ? this.move(-1) : this.open(); return true;
      case "PageDown": if (this.isOpen()) { ev.preventDefault(); this.move(5); return true; } return false;
      case "PageUp": if (this.isOpen()) { ev.preventDefault(); this.move(-5); return true; } return false;
      case "Escape": if (this.isOpen()) { ev.preventDefault(); this.close(); return true; } return false;
      case "Tab": this.close(); return false;
    }
    return false;
  };

  function escapeHtml(s) {
    return String(s).replace(/[&<>"']/g, function (c) {
      return { "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c];
    });
  }

  /* ---------- <select> ---------- */
  function SelectDropdown(select) {
    var root = el("div", "dd dd-select");
    select.parentNode.insertBefore(root, select);
    root.appendChild(select);
    select.classList.add("dd-native");
    select.tabIndex = -1;
    select.setAttribute("aria-hidden", "true");

    var trigger = el("button", "dd-trigger", { type: "button", "aria-haspopup": "listbox", "aria-expanded": "false" });
    var label = labelFor(select);
    if (label) {
      if (!label.id) label.id = "dd-label-" + (++uid);
      trigger.id = "dd-trigger-" + (++uid);
      trigger.setAttribute("aria-labelledby", label.id + " " + trigger.id);
      label.addEventListener("click", function (ev) { ev.preventDefault(); trigger.focus(); });
    }
    this.text = el("span", "dd-text");
    trigger.appendChild(this.text);
    trigger.appendChild(el("span", "dd-chevron", { "aria-hidden": "true" }));
    root.insertBefore(trigger, select);
    this.trigger = trigger;

    Base.call(this, root, select);
    trigger.setAttribute("aria-controls", this.listId);
    var self = this;

    trigger.addEventListener("click", function () { self.toggle(); });
    trigger.addEventListener("keydown", function (ev) {
      if (self.handleNavKey(ev)) return;
      if ((ev.key === "Enter" || ev.key === " ") && self.isOpen()) {
        ev.preventDefault();
        if (self.active >= 0) self.choose(self.visible[self.active]); else self.close();
      } else if (ev.key === "Home" && self.isOpen()) { ev.preventDefault(); self.setActive(0, true); }
      else if (ev.key === "End" && self.isOpen()) { ev.preventDefault(); self.setActive(self.visible.length - 1, true); }
      else if (ev.key.length === 1 && /\S/.test(ev.key)) { self.typeahead(ev.key); }
    });

    // Nilai yang diubah lewat script (sel.value = ...) ikut memperbarui tampilan.
    ["value", "selectedIndex"].forEach(function (prop) {
      var d = Object.getOwnPropertyDescriptor(HTMLSelectElement.prototype, prop);
      Object.defineProperty(select, prop, {
        configurable: true,
        get: function () { return d.get.call(this); },
        set: function (v) { d.set.call(this, v); self.sync(); }
      });
    });
    select.addEventListener("change", function () { self.sync(); });
    new MutationObserver(function () { self.sync(); if (self.isOpen()) { self.refreshItems(); self.renderList(); } })
      .observe(select, { childList: true, subtree: true, attributes: true, attributeFilter: ["disabled"] });

    this.sync();
  }
  SelectDropdown.prototype = Object.create(Base.prototype);

  SelectDropdown.prototype.ariaHost = function () { return this.trigger; };
  SelectDropdown.prototype.currentValue = function () { return this.control.value; };

  SelectDropdown.prototype.refreshItems = function () {
    this.items = Array.prototype.map.call(this.control.options, function (o) {
      return { value: o.value, label: o.textContent, disabled: o.disabled };
    });
    this.visible = this.items.map(function (_, i) { return i; });
  };

  SelectDropdown.prototype.sync = function () {
    var o = this.control.options[this.control.selectedIndex];
    this.text.textContent = o ? o.textContent : "";
    this.trigger.disabled = this.control.disabled;
    this.root.classList.toggle("is-disabled", this.control.disabled);
  };

  SelectDropdown.prototype.choose = function (idx) {
    var changed = this.control.selectedIndex !== idx;
    this.control.selectedIndex = idx;
    this.close();
    this.trigger.focus();
    if (changed) { fire(this.control, "input"); fire(this.control, "change"); }
  };

  SelectDropdown.prototype.typeahead = function (ch) {
    var now = Date.now();
    this.buffer = (now - (this.bufferAt || 0) > 700 ? "" : this.buffer || "") + ch.toLowerCase();
    this.bufferAt = now;
    if (!this.isOpen()) this.open();
    var buf = this.buffer, self = this;
    for (var p = 0; p < this.visible.length; p++) {
      if (self.items[self.visible[p]].label.toLowerCase().indexOf(buf) === 0) { this.setActive(p, true); return; }
    }
  };

  /* ---------- <input list="..."> (combobox dengan pencarian) ---------- */
  function ComboDropdown(input) {
    var list = document.getElementById(input.getAttribute("list"));
    var root = el("div", "dd dd-combo");
    input.parentNode.insertBefore(root, input);
    root.appendChild(input);
    // Matikan popup datalist bawaan browser; opsinya tetap dibaca dari <datalist>.
    input.removeAttribute("list");
    input.classList.add("dd-input");
    input.setAttribute("role", "combobox");
    input.setAttribute("aria-autocomplete", "list");
    input.setAttribute("aria-expanded", "false");
    this.datalist = list;

    var btn = el("button", "dd-toggle", { type: "button", tabindex: "-1", "aria-label": "Tampilkan pilihan" });
    btn.appendChild(el("span", "dd-chevron", { "aria-hidden": "true" }));
    root.appendChild(btn);

    Base.call(this, root, input);
    input.setAttribute("aria-controls", this.listId);
    var self = this;

    btn.addEventListener("mousedown", function (ev) { ev.preventDefault(); });
    btn.addEventListener("click", function () {
      if (input.disabled) return;
      input.focus();
      self.filterAll = true;
      self.toggle();
    });
    input.addEventListener("focus", function () { self.filterAll = true; self.open(); });
    input.addEventListener("click", function () { if (!self.isOpen()) { self.filterAll = true; self.open(); } });
    input.addEventListener("input", function () {
      if (self.choosing) return;
      self.filterAll = false;
      if (!self.isOpen()) self.open(); else { self.refreshItems(); self.renderList(); self.setActive(self.visible.length ? 0 : -1, true); }
    });
    input.addEventListener("blur", function () { self.close(); });
    input.addEventListener("keydown", function (ev) {
      if (self.handleNavKey(ev)) return;
      if (ev.key === "Enter" && self.isOpen() && self.active >= 0) {
        ev.preventDefault();
        self.choose(self.visible[self.active]);
      }
    });

    if (list) {
      new MutationObserver(function () { if (self.isOpen()) { self.refreshItems(); self.renderList(); } })
        .observe(list, { childList: true, subtree: true });
    }
    new MutationObserver(function () { root.classList.toggle("is-disabled", input.disabled); if (input.disabled) self.close(); })
      .observe(input, { attributes: true, attributeFilter: ["disabled"] });
  }
  ComboDropdown.prototype = Object.create(Base.prototype);

  ComboDropdown.prototype.ariaHost = function () { return this.control; };
  ComboDropdown.prototype.currentValue = function () { return this.control.value; };

  ComboDropdown.prototype.refreshItems = function () {
    var opts = this.datalist ? this.datalist.options : [];
    this.items = Array.prototype.map.call(opts, function (o) {
      return { value: o.value, label: o.label || o.value, disabled: o.disabled };
    });
    var q = this.filterAll ? "" : this.control.value.trim().toLowerCase();
    var self = this;
    this.visible = [];
    this.items.forEach(function (it, i) {
      if (!q || it.label.toLowerCase().indexOf(q) !== -1) self.visible.push(i);
    });
  };

  ComboDropdown.prototype.choose = function (idx) {
    this.control.value = this.items[idx].value;
    this.close();
    this.choosing = true;
    fire(this.control, "input");
    fire(this.control, "change");
    this.choosing = false;
  };

  /* ---------- Pasang ke semua dropdown di halaman ---------- */
  function enhance() {
    document.querySelectorAll("select:not(.dd-native)").forEach(function (s) {
      if (!s.multiple && !s.size) new SelectDropdown(s);
    });
    document.querySelectorAll("input[list]").forEach(function (i) { new ComboDropdown(i); });
  }

  if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", enhance);
  else enhance();
})();
