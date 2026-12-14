/* Utilitas bersama untuk semua halaman FIFA 23 LCS Analyzer. */
(function () {
  "use strict";

  var body = document.body;
  var limits = {
    maxPopulation: +body.dataset.maxPopulation || 5000,
    maxDP: +body.dataset.maxDp || 15,
    maxBenchmark: +body.dataset.maxBenchmark || 3000,
    maxRepetitions: +body.dataset.maxRepetitions || 20,
    playerCount: +body.dataset.playerCount || 0
  };

  var nf = new Intl.NumberFormat("id-ID");
  var nf2 = new Intl.NumberFormat("id-ID", { maximumFractionDigits: 2, minimumFractionDigits: 2 });
  var nf3 = new Intl.NumberFormat("id-ID", { maximumFractionDigits: 3 });

  function esc(s) {
    return String(s == null ? "" : s)
      .replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;")
      .replace(/"/g, "&quot;").replace(/'/g, "&#39;");
  }

  function fmtInt(n) { return nf.format(n); }
  function fmtPct(p) { return nf2.format(p) + "%"; }
  function fmtMs(ns) {
    var ms = ns / 1e6;
    if (ms < 1) return nf3.format(ms) + " ms";
    if (ms < 1000) return nf2.format(ms) + " ms";
    return nf2.format(ms / 1000) + " s";
  }
  function fmtBytes(b) {
    if (b < 1024) return b + " B";
    if (b < 1024 * 1024) return nf2.format(b / 1024) + " KB";
    return nf2.format(b / 1048576) + " MB";
  }

  // Versi statis (GitHub Pages): API dijalankan oleh WebAssembly di Web Worker.
  var worker = null, pending = {}, nextId = 1;
  function workerApi(url, payload) {
    var cfg = window.LCS_STATIC;
    if (!worker) {
      worker = new Worker(cfg.base + "static/js/wasm-worker.js?limits=" + encodeURIComponent(JSON.stringify(cfg.limits)));
      worker.onmessage = function (e) {
        var cb = pending[e.data.id];
        delete pending[e.data.id];
        if (cb) cb(e.data);
      };
    }
    return new Promise(function (resolve) {
      var id = nextId++;
      pending[id] = function (r) {
        resolve({ ok: r.status >= 200 && r.status < 300, status: r.status, json: function () { return Promise.resolve(JSON.parse(r.body)); } });
      };
      worker.postMessage({
        id: id,
        method: payload === undefined ? "GET" : "POST",
        url: url,
        body: payload === undefined ? "" : JSON.stringify(payload)
      });
    });
  }

  async function api(url, payload) {
    var opts = payload === undefined ? {} : {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload)
    };
    var res = window.LCS_STATIC ? await workerApi(url, payload) : await fetch(url, opts);
    var data;
    try { data = await res.json(); } catch (e) { data = null; }
    if (!res.ok) {
      throw new Error((data && data.error) || ("Permintaan gagal (HTTP " + res.status + ")"));
    }
    return data;
  }

  // Penyimpanan ringan per-browser (boleh gagal tanpa merusak halaman).
  var store = {
    get: function (k) {
      try { return JSON.parse(localStorage.getItem("lcs:" + k)); } catch (e) { return null; }
    },
    set: function (k, v) {
      try { localStorage.setItem("lcs:" + k, JSON.stringify(v)); } catch (e) { /* abaikan */ }
    }
  };

  function downloadCSV(filename, rows) {
    var csv = rows.map(function (r) {
      return r.map(function (c) {
        var s = String(c == null ? "" : c);
        return /[",\n;]/.test(s) ? '"' + s.replace(/"/g, '""') + '"' : s;
      }).join(",");
    }).join("\n");
    var blob = new Blob([csv], { type: "text/csv;charset=utf-8" });
    var a = document.createElement("a");
    a.href = URL.createObjectURL(blob);
    a.download = filename;
    document.body.appendChild(a);
    a.click();
    setTimeout(function () { URL.revokeObjectURL(a.href); a.remove(); }, 0);
  }

  function setBusy(btn, busy, label) {
    if (!btn) return;
    if (busy) {
      btn.dataset.label = btn.textContent;
      btn.disabled = true;
      btn.innerHTML = '<span class="spinner"></span> ' + esc(label || "Memproses…");
    } else {
      btn.disabled = false;
      btn.textContent = btn.dataset.label || btn.textContent;
    }
  }

  /* ---------- Form populasi bersama ---------- */
  function PopulationForm(form, opts) {
    opts = opts || {};
    this.form = form;
    this.max = opts.max || limits.maxPopulation;
    this.errorEl = form.querySelector("#form-error");
    this.noteEl = form.querySelector("#form-note");
    this.btn = form.querySelector("#submit-btn");
    var self = this;
    form.elements.mode.addEventListener("change", function () { self.toggleSample(); self.updateNote(); });
    ["sample_size", "position", "club", "age_min", "age_max"].forEach(function (n) {
      form.elements[n].addEventListener("change", function () { self.updateNote(); });
    });
    this.filtersLoaded = this.loadFilters();
    this.fromQuery();
    this.toggleSample();
  }

  PopulationForm.prototype.loadFilters = async function () {
    try {
      var f = await api("/api/dataset/filters");
      var sel = this.form.elements.position;
      var cur = sel.value;
      (f.positions || []).forEach(function (p) {
        var o = document.createElement("option");
        o.value = p.value; o.textContent = p.value + " (" + fmtInt(p.count) + ")";
        sel.appendChild(o);
      });
      if (!(f.positions || []).length) sel.disabled = true;
      sel.value = cur || this.pendingPosition || "";
      var dl = this.form.querySelector("#club-list");
      // Opsi pertama "Semua klub" bernilai kosong (= tanpa filter), sama seperti "Semua posisi".
      dl.innerHTML = '<option value="" label="Semua klub">' +
        (f.clubs || []).map(function (c) { return '<option value="' + esc(c.value) + '">'; }).join("");
      if (!(f.clubs || []).length) this.form.elements.club.disabled = true;
      if (f.age) {
        this.form.elements.age_min.placeholder = f.age.min;
        this.form.elements.age_max.placeholder = f.age.max;
      } else {
        this.form.elements.age_min.disabled = this.form.elements.age_max.disabled = true;
      }
    } catch (e) {
      this.showError("Filter tidak dapat dimuat: " + e.message);
    }
    this.updateNote();
  };

  PopulationForm.prototype.toggleSample = function () {
    var sample = this.form.elements.mode.value === "sample";
    this.form.querySelectorAll("[data-sample-only]").forEach(function (el) {
      el.classList.toggle("hidden", !sample);
    });
  };

  PopulationForm.prototype.updateNote = function () {
    if (!this.noteEl) return;
    var c = this.config().population;
    var n = c.mode === "sample" ? c.sample_size : null;
    var hasFilter = c.filters.position || c.filters.club || c.filters.age_min || c.filters.age_max;
    if (c.mode === "all_valid" && !hasFilter && limits.playerCount > this.max) {
      this.noteEl.innerHTML = '<span class="badge badge-warning">⚠ ' + fmtInt(limits.playerCount) +
        " pemain melebihi batas aman " + fmtInt(this.max) + " — tambahkan filter atau gunakan sampel</span>";
    } else if (n && n > this.max) {
      this.noteEl.innerHTML = '<span class="badge badge-warning">⚠ Ukuran sampel melebihi batas aman ' + fmtInt(this.max) + "</span>";
    } else if (n && n > 2000) {
      this.noteEl.textContent = "Input besar: tabel DP ±" + fmtBytes(4 * (n + 1) * (n + 1)) + " per algoritma, proses dapat memakan beberapa detik.";
    } else if (c.mode === "all_valid" && !hasFilter && limits.playerCount > 2000) {
      var all = limits.playerCount;
      this.noteEl.textContent = "Seluruh " + fmtInt(all) + " pemain: tabel DP ±" + fmtBytes(4 * (all + 1) * (all + 1)) +
        " per algoritma (4 × (N+1)² byte). Pastikan RAM cukup; proses dapat memakan waktu lama.";
    } else {
      this.noteEl.textContent = "";
    }
  };

  PopulationForm.prototype.config = function () {
    var e = this.form.elements;
    function intOrNull(v) { v = String(v).trim(); return v === "" ? null : parseInt(v, 10); }
    function strOrNull(v) { v = String(v).trim(); return v === "" ? null : v; }
    var pop = {
      mode: e.mode.value,
      seed: intOrNull(e.seed.value) || 0,
      filters: {
        position: strOrNull(e.position.value),
        club: strOrNull(e.club.value),
        age_min: intOrNull(e.age_min.value),
        age_max: intOrNull(e.age_max.value)
      }
    };
    if (pop.mode === "sample") pop.sample_size = intOrNull(e.sample_size.value) || 0;
    return { population: pop };
  };

  PopulationForm.prototype.validate = function () {
    var c = this.config().population;
    if (c.mode === "sample") {
      if (!c.sample_size || c.sample_size < 1) return "Ukuran sampel harus bilangan bulat lebih dari 0.";
      if (c.sample_size > this.max) return "Ukuran sampel melebihi batas aman " + fmtInt(this.max) + ".";
    }
    var f = c.filters;
    if (f.age_min != null && f.age_max != null && f.age_min > f.age_max) return "Usia min lebih besar dari usia maks.";
    return null;
  };

  PopulationForm.prototype.toQuery = function () {
    var c = this.config().population, q = new URLSearchParams();
    q.set("mode", c.mode);
    if (c.mode === "sample") { q.set("n", c.sample_size); q.set("seed", c.seed); }
    Object.keys(c.filters).forEach(function (k) { if (c.filters[k] != null) q.set(k, c.filters[k]); });
    return q.toString();
  };

  PopulationForm.prototype.fromQuery = function () {
    var q = new URLSearchParams(location.search);
    if (!q.has("mode")) return false;
    var e = this.form.elements;
    e.mode.value = q.get("mode") === "all_valid" ? "all_valid" : "sample";
    if (q.has("n")) e.sample_size.value = q.get("n");
    if (q.has("seed")) e.seed.value = q.get("seed");
    this.pendingPosition = q.get("position") || "";
    e.position.value = this.pendingPosition;
    ["club", "age_min", "age_max"].forEach(function (k) { if (q.has(k)) e[k].value = q.get(k); });
    this.hasQuery = true;
    return true;
  };

  PopulationForm.prototype.showError = function (msg) {
    if (!this.errorEl) return;
    this.errorEl.textContent = msg || "";
    this.errorEl.classList.toggle("hidden", !msg);
  };

  /** Pasang handler submit: run(config) mengembalikan Promise. */
  PopulationForm.prototype.onSubmit = function (run, busyLabel) {
    var self = this;
    async function go() {
      var err = self.validate();
      if (err) { self.showError(err); return; }
      self.showError(null);
      history.replaceState(null, "", location.pathname + "?" + self.toQuery());
      setBusy(self.btn, true, busyLabel);
      try { await run(self.config()); }
      catch (e) { self.showError(e.message); }
      finally { setBusy(self.btn, false); }
    }
    this.form.addEventListener("submit", function (ev) { ev.preventDefault(); go(); });
    return go;
  };

  /** Render daftar Player ID sebagai chip; ID di lcsSet diberi sorotan ungu. */
  function renderSeq(el, ids, lcsSet, limit) {
    limit = limit || 300;
    var show = ids.slice(0, limit);
    var html = show.map(function (id) {
      var on = lcsSet && lcsSet.has(id);
      return '<span class="chip' + (on ? " lcs" : "") + '" title="' + (on ? "Termasuk LCS" : "") + '">' + id + "</span>";
    }).join("");
    if (ids.length > limit) {
      html += '<button type="button" class="chip more" data-more>+' + fmtInt(ids.length - limit) + " lagi — tampilkan semua</button>";
    }
    el.innerHTML = html || '<span class="muted small">(kosong)</span>';
    var more = el.querySelector("[data-more]");
    if (more) more.addEventListener("click", function () { renderSeq(el, ids, lcsSet, ids.length); });
  }

  /** Kartu pembanding: LCS Overall vs Potential terhadap LCS urutan acak berukuran sama. */
  function renderBaseline(d) {
    var b = d.baseline, n = d.population_size;
    var ratioEl = document.getElementById("baseline-ratio-badge");
    var bars = document.getElementById("baseline-bars");
    var note = document.getElementById("baseline-note");
    if (!b || !bars) return;
    var nf1 = new Intl.NumberFormat("id-ID", { maximumFractionDigits: 1 });
    var max = Math.max(d.lcs_length, b.max_length, 1);
    function row(label, val, sub, cls) {
      return '<div class="bar-row"><span>' + esc(label) + '</span>' +
        '<div class="bar-track"><div class="bar-fill ' + cls + '" style="width:' + (100 * val / max).toFixed(2) + '%"></div></div>' +
        '<span class="bar-val">' + esc(sub) + "</span></div>";
    }
    bars.innerHTML =
      row("LCS Overall vs Potential", d.lcs_length, fmtInt(d.lcs_length) + " (" + fmtPct(d.similarity_percent) + ")", "data") +
      row("Rata-rata LCS urutan acak", b.mean_length, nf1.format(b.mean_length) + " (" + fmtPct(b.mean_similarity_percent) + ")", "rand");
    ratioEl.textContent = b.ratio > 0 ? nf1.format(b.ratio) + "× dari kebetulan" : "–";
    var verdict = b.ratio >= 1.5
      ? "Urutan Overall dan Potential jauh lebih mirip daripada urutan acak, tetapi tetap jauh dari identik (identik = " + fmtInt(n) + ")."
      : b.ratio > 1.1
        ? "Urutan Overall dan Potential sedikit lebih mirip daripada urutan acak."
        : "Urutan Overall dan Potential tidak lebih mirip daripada urutan acak berukuran sama.";
    var kv = document.getElementById("baseline-kv");
    if (kv) {
      var trialsText = fmtInt(b.trials) + (b.requested_trials && b.requested_trials !== b.trials
        ? " (diminta " + fmtInt(b.requested_trials) + ", dikurangi otomatis karena N besar)" : "");
      kv.innerHTML =
        "<dt>Jumlah trial</dt><dd>" + trialsText + "</dd>" +
        "<dt>Seed</dt><dd>" + esc(b.seed) + "</dd>" +
        "<dt>Rata-rata LCS acak</dt><dd>" + nf2.format(b.mean_length) + "</dd>" +
        "<dt>Minimum – maksimum</dt><dd>" + fmtInt(b.min_length) + " – " + fmtInt(b.max_length) + "</dd>" +
        "<dt>Rata-rata similarity acak</dt><dd>" + fmtPct(b.mean_similarity_percent) + "</dd>" +
        "<dt>2√N (perkiraan teoretis)</dt><dd>≈ " + nf1.format(b.theoretical_2sqrt_n) + "</dd>";
    }
    note.textContent = "Urutan acak dibuat dengan mengacak sequence Overall (Fisher–Yates ber-seed) sebanyak " + fmtInt(b.trials) + " kali; " +
      "setiap trial dihitung LCS-nya terhadap sequence Overall. Nilai 2√N adalah perkiraan teoretis asimtotik untuk dua permutasi acak, bukan hasil pengukuran. " +
      verdict + " Bandingkan rasio ini antar-populasi berukuran sama; persentase LCS cenderung mengecil saat N membesar.";
  }

  // Uji sensitivitas tie-breaker: eksperimen terpisah, tidak mengubah hasil utama.
  function renderTieSensitivity(d) {
    var card = document.getElementById("tie-card"), t = d.tie_sensitivity;
    if (!card) return;
    if (!t) { card.classList.add("hidden"); return; }
    card.classList.remove("hidden");
    var delta = t.delta === 0 ? "0 (tidak berubah)" : (t.delta > 0 ? "+" : "−") + fmtInt(Math.abs(t.delta));
    document.getElementById("tie-kv").innerHTML =
      "<dt>Aturan utama</dt><dd>" + esc(t.main_rule) + "</dd>" +
      "<dt>Panjang LCS (utama)</dt><dd>" + fmtInt(t.main_length) + " (" + fmtPct(t.main_similarity_percent) + ")</dd>" +
      "<dt>Aturan alternatif</dt><dd>" + esc(t.alt_rule) + "</dd>" +
      "<dt>Panjang LCS (alternatif)</dt><dd>" + fmtInt(t.alt_length) + " (" + fmtPct(t.alt_similarity_percent) + ")</dd>" +
      "<dt>Selisih</dt><dd>" + delta + "</dd>" +
      "<dt>Pemain dengan nilai seri</dt><dd>Overall " + fmtInt(t.tied_overall) + " · Potential " + fmtInt(t.tied_potential) + " dari " + fmtInt(d.population_size) + "</dd>";
    var pct = d.population_size > 0 ? 100 * Math.abs(t.delta) / d.population_size : 0;
    document.getElementById("tie-note").textContent =
      "Overall dan Potential berupa bilangan bulat sehingga banyak pemain bernilai sama; urutan di dalam kelompok seri ditentukan tie-breaker. " +
      (t.delta === 0 ? "Pada populasi ini, mengganti tie-breaker tidak mengubah panjang LCS."
        : "Pada populasi ini, mengganti tie-breaker mengubah panjang LCS sebesar " + fmtPct(pct) + " dari N.") +
      " Hasil utama tetap memakai Player ID ascending; angka alternatif hanya untuk menilai sensitivitas.";
  }

  window.App = {
    limits: limits, esc: esc, fmtInt: fmtInt, fmtPct: fmtPct, fmtMs: fmtMs, fmtBytes: fmtBytes,
    api: api, store: store, downloadCSV: downloadCSV, setBusy: setBusy,
    PopulationForm: PopulationForm, renderSeq: renderSeq, renderBaseline: renderBaseline, renderTieSensitivity: renderTieSensitivity
  };
})();
