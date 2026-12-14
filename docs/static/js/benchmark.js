/* Halaman Performance Analysis — benchmark + grafik Chart.js. */
(function () {
  "use strict";
  var $ = function (id) { return document.getElementById(id); };
  // Warna seri diambil dari CSS (--color-iterative / --color-recursive) agar satu sumber dengan tema.
  var css = getComputedStyle(document.documentElement);
  function cssVar(name, fallback) { return (css.getPropertyValue(name) || "").trim() || fallback; }
  var COLORS = { iterative: cssVar("--color-iterative", "#5B4BC4"), recursive: cssVar("--color-recursive", "#D1567F") };
  var INK = cssVar("--color-text", "#141416"), MUTED = "#6B6B78", GRID = "#ECEBF3";
  var FONT = "Inter, system-ui, -apple-system, 'Segoe UI', sans-serif";
  var chart = null, metric = "time", hidden = [false, false];
  var last = null;

  var saved = App.store.get("benchConfig");
  if (saved) {
    $("b-sizes").value = saved.sizes.join(", ");
    $("b-reps").value = saved.repetitions;
    $("b-seed").value = saved.seed;
    $("b-pattern").value = saved.pattern;
  }

  function showError(msg) {
    $("bench-error").textContent = msg || "";
    $("bench-error").classList.toggle("hidden", !msg);
  }

  function readConfig() {
    var sizes = $("b-sizes").value.split(/[\s,;]+/).filter(Boolean).map(function (s) { return Number(s.replace(/\./g, "")); });
    var cfg = {
      sizes: sizes,
      repetitions: parseInt($("b-reps").value, 10),
      seed: parseInt($("b-seed").value, 10) || 0,
      pattern: $("b-pattern").value
    };
    if (!sizes.length || sizes.some(function (n) { return !Number.isInteger(n) || n <= 0; })) return [cfg, "Ukuran input harus bilangan bulat positif, dipisah koma."];
    if (sizes.some(function (n) { return n > App.limits.maxBenchmark; })) return [cfg, "Ukuran maksimum via website adalah " + App.fmtInt(App.limits.maxBenchmark) + "."];
    if (!(cfg.repetitions >= 1 && cfg.repetitions <= App.limits.maxRepetitions)) return [cfg, "Pengulangan harus 1–" + App.limits.maxRepetitions + "."];
    return [cfg, null];
  }

  $("bench-form").addEventListener("submit", async function (ev) {
    ev.preventDefault();
    var r = readConfig(), cfg = r[0];
    if (r[1]) { showError(r[1]); return; }
    showError(null);
    App.store.set("benchConfig", cfg);
    var cells = cfg.sizes.reduce(function (s, n) { return s + n * n; }, 0) * cfg.repetitions * 2;
    $("bench-note").textContent = cells > 2e8 ? "Benchmark besar — mungkin memakan waktu lebih dari semenit." : "";
    App.setBusy($("bench-btn"), true, "Mengukur…");
    try {
      last = await App.api("/api/benchmark", cfg);
      // Tampilkan dulu, baru gambar: grafik langsung dibuat dengan ukuran yang benar.
      $("results").classList.remove("hidden");
      render(last);
      $("bench-note").textContent = "Selesai dalam " + App.fmtInt(last.total_ms) + " ms.";
    } catch (e) {
      showError(e.message);
    } finally {
      App.setBusy($("bench-btn"), false);
    }
  });

  /* ---------- Grafik: satu kanvas, tiga metrik (tab), legenda bisa diklik ---------- */
  var nfTip = function (v) {
    var d = v < 1 ? 3 : 2;
    return new Intl.NumberFormat("id-ID", { minimumFractionDigits: d, maximumFractionDigits: d }).format(v);
  };
  var nf1 = new Intl.NumberFormat("id-ID", { minimumFractionDigits: 1, maximumFractionDigits: 1 });

  // Nilai 0 ns berarti durasi di bawah resolusi timer: tidak digambar (null), bukan dianggap 0.
  var METRICS = {
    time: {
      title: "Waktu eksekusi (median)", unit: "ms",
      sub: "milidetik terhadap ukuran input n (= m), makin rendah makin baik",
      it: function (x) { return x.iterative_ns > 0 ? x.iterative_ns / 1e6 : null; },
      rec: function (x) { return x.recursive_memo_ns > 0 ? x.recursive_memo_ns / 1e6 : null; }
    },
    cell: {
      title: "Waktu (ternormalisasi) per state potensial (n × m)", unit: "ns / state",
      sub: "nanodetik per state = waktu median ÷ (n × m). Garis yang datar adalah indikasi empiris pertumbuhan O(n × m), bukan bukti matematis",
      it: function (x) { return x.iterative_ns > 0 ? perCell(x.iterative_ns, x) : null; },
      rec: function (x) { return x.recursive_memo_ns > 0 ? perCell(x.recursive_memo_ns, x) : null; }
    },
    mem: {
      title: "Alokasi heap per eksekusi", unit: "MB",
      sub: "megabyte yang dialokasikan di heap per eksekusi (tabel DP/memo int32 + hasil)",
      it: function (x) { return x.iterative_alloc_bytes / 1048576; },
      rec: function (x) { return x.recursive_memo_alloc_bytes / 1048576; }
    }
  };

  var METRIC_NOTES = {
    time: "Median dari " + "beberapa pengulangan per ukuran; tiap sampel minimal 1 ms (eksekusi singkat diulang lalu dirata-rata).",
    cell: "Penyebut n × m adalah jumlah state potensial. Iteratif mengisi semuanya; rekursif + memo dapat menghitung hanya sebagian, sehingga nilainya dinormalisasi terhadap state potensial, bukan state yang benar-benar dihitung.",
    mem: "Diukur dari runtime.MemStats.TotalAlloc per eksekusi; bukan peak RAM dan tidak menghitung stack rekursi sebagai heap."
  };

  function hexToRgba(hex, a) {
    var h = hex.replace("#", "");
    if (h.length === 3) h = h.replace(/./g, "$&$&");
    var n = parseInt(h, 16);
    return "rgba(" + (n >> 16 & 255) + "," + (n >> 8 & 255) + "," + (n & 255) + "," + a + ")";
  }
  function areaFill(color) {
    return function (ctx) {
      var area = ctx.chart.chartArea;
      if (!area) return hexToRgba(color, 0);
      var g = ctx.chart.ctx.createLinearGradient(0, area.top, 0, area.bottom);
      g.addColorStop(0, hexToRgba(color, 0.22));
      g.addColorStop(1, hexToRgba(color, 0));
      return g;
    };
  }
  function nearlyEqual(a, b) { return a != null && b != null && Math.abs(a - b) <= 0.01 * Math.max(Math.abs(a), Math.abs(b), 1e-12); }

  // Garis vertikal putus-putus di posisi n yang sedang disorot.
  var crosshair = {
    id: "crosshair",
    afterDatasetsDraw: function (c) {
      var act = c.getActiveElements();
      if (!act.length) return;
      var x = act[0].element.x, a = c.chartArea, g = c.ctx;
      g.save();
      g.strokeStyle = "rgba(20,20,22,0.25)"; g.lineWidth = 1; g.setLineDash([3, 3]);
      g.beginPath(); g.moveTo(x, a.top); g.lineTo(x, a.bottom); g.stroke();
      g.restore();
    }
  };

  // Nama seri ditulis langsung di ujung garis (teks memakai warna teks, bukan warna seri).
  var endLabels = {
    id: "endLabels",
    afterDatasetsDraw: function (c) {
      var labels = [];
      c.data.datasets.forEach(function (ds, i) {
        if (!c.isDatasetVisible(i)) return;
        var meta = c.getDatasetMeta(i), k = ds.data.length - 1;
        while (k >= 0 && ds.data[k].y == null) k--;
        if (k < 0) return;
        labels.push({ x: meta.data[k].x, y: meta.data[k].y, v: ds.data[k].y, text: ds.shortLabel });
      });
      if (labels.length === 2 && nearlyEqual(labels[0].v, labels[1].v)) labels = [{ x: labels[0].x, y: labels[0].y, text: "Iteratif = Rekursif" }];
      if (labels.length === 2 && Math.abs(labels[0].y - labels[1].y) < 16) {
        var top = labels[0].y < labels[1].y ? labels[0] : labels[1];
        top.y -= 16 - Math.abs(labels[0].y - labels[1].y);
      }
      var g = c.ctx;
      g.save();
      g.font = "600 12px " + FONT; g.fillStyle = INK; g.textAlign = "right"; g.textBaseline = "bottom";
      labels.forEach(function (l) { g.fillText(l.text, l.x - 10, Math.max(c.chartArea.top + 12, l.y - 8)); });
      g.restore();
    }
  };

  // Tooltip HTML: nilai kedua seri + rasio rekursif terhadap iteratif.
  function externalTip(ctx) {
    var tip = $("chart-tip"), t = ctx.tooltip;
    if (!last || t.opacity === 0 || !t.dataPoints || !t.dataPoints.length) { tip.classList.add("hidden"); return; }
    var i = t.dataPoints[0].dataIndex, x = last.measurements[i], def = METRICS[metric];
    var a = def.it(x), b = def.rec(x);
    var fmtV = function (v) { return v == null ? "&lt; resolusi timer" : nfTip(v) + " " + def.unit; };
    var html = '<div class="tip-title">n = ' + App.fmtInt(x.n) + "</div>";
    if (!hidden[0]) html += '<div class="tip-row"><span class="tip-key"><i class="tip-dot" style="background:' + COLORS.iterative + '"></i>Iteratif</span><b>' + fmtV(a) + "</b></div>";
    if (!hidden[1]) html += '<div class="tip-row"><span class="tip-key"><i class="tip-dot sq" style="background:' + COLORS.recursive + '"></i>Rekursif</span><b>' + fmtV(b) + "</b></div>";
    var note;
    if (metric === "mem") note = nearlyEqual(a, b) ? "Alokasi heap sama" : "Alokasi heap rekursif " + nf1.format(b / a) + "× iteratif";
    else if (a == null || b == null) note = "Rasio tidak dihitung (di bawah resolusi timer)";
    else if (b >= a) note = "Rekursif " + nf1.format(b / a) + "× lebih lambat";
    else note = "Rekursif " + nf1.format(a / b) + "× lebih cepat";
    html += '<div class="tip-note">' + note + "</div>";
    tip.innerHTML = html;
    tip.classList.remove("hidden");
    var box = ctx.chart.canvas.parentNode.clientWidth, w = tip.offsetWidth, cx = t.caretX;
    tip.style.left = (cx + 14 + w > box ? Math.max(0, cx - 14 - w) : cx + 14) + "px";
  }

  function drawChart() {
    if (!last) return;
    var m = last.measurements, def = METRICS[metric];
    $("chart-title").textContent = def.title;
    $("chart-sub").textContent = def.sub;
    $("chart-tip").classList.add("hidden");
    var ds = function (label, short, f, color, shape, dash, order, i) {
      return {
        label: label, shortLabel: short, order: order, hidden: hidden[i],
        data: m.map(function (x) { return { x: x.n, y: f(x) }; }),
        borderColor: color, backgroundColor: areaFill(color), fill: "origin", borderDash: dash,
        borderWidth: 2.5, tension: 0, spanGaps: true,
        // Segitiga dibuat sedikit lebih besar agar luasnya setara dengan titik bulat.
        pointStyle: shape, pointRadius: shape === "triangle" ? 6 : 4.5, pointHoverRadius: shape === "triangle" ? 8.5 : 7,
        pointBackgroundColor: color, pointBorderColor: "#fff", pointBorderWidth: 2, pointHoverBorderWidth: 2
      };
    };
    if (chart) chart.destroy();
    // Rekursif (order 0) digambar di atas iteratif agar garis putus-putus tetap terlihat saat berimpit.
    chart = new Chart($("chart"), {
      type: "line",
      data: {
        datasets: [
          ds("Iteratif (Bottom-Up)", "Iteratif", def.it, COLORS.iterative, "circle", [], 1, 0),
          ds("Rekursif + Memoization", "Rekursif", def.rec, COLORS.recursive, "triangle", [7, 5], 0, 1)
        ]
      },
      options: {
        responsive: true, maintainAspectRatio: false,
        animation: { duration: 350 },
        interaction: { mode: "index", intersect: false },
        layout: { padding: { top: 6, right: 8 } },
        plugins: { legend: { display: false }, tooltip: { enabled: false, external: externalTip } },
        scales: {
          x: {
            type: "linear", beginAtZero: true, grid: { display: false }, border: { color: "#E4E3EC" },
            title: { display: true, text: "ukuran input n (= m)", color: MUTED, font: { family: FONT, size: 12 } },
            ticks: { color: MUTED, font: { family: FONT }, callback: function (v) { return App.fmtInt(v); } }
          },
          y: {
            beginAtZero: true, grid: { color: GRID }, border: { display: false },
            title: { display: true, text: def.unit, color: MUTED, font: { family: FONT, size: 12 } },
            ticks: { color: MUTED, font: { family: FONT }, callback: function (v) { return new Intl.NumberFormat("id-ID", { maximumFractionDigits: 3 }).format(v); } }
          }
        }
      },
      plugins: [crosshair, endLabels]
    });
    var zero = m.some(function (x) { return x.iterative_ns <= 0 || x.recursive_memo_ns <= 0; });
    $("chart-foot").classList.toggle("hidden", !(zero && metric !== "mem"));
    $("metric-note").textContent = METRIC_NOTES[metric];
  }

  document.querySelectorAll(".seg-btn").forEach(function (btn) {
    btn.addEventListener("click", function () {
      metric = btn.dataset.metric;
      document.querySelectorAll(".seg-btn").forEach(function (b) { b.setAttribute("aria-selected", String(b === btn)); });
      drawChart();
    });
  });
  document.querySelectorAll(".legend-pill").forEach(function (btn) {
    btn.addEventListener("click", function () {
      var i = Number(btn.dataset.series);
      hidden[i] = !hidden[i];
      btn.setAttribute("aria-pressed", String(!hidden[i]));
      if (chart) { chart.setDatasetVisibility(i, !hidden[i]); chart.update(); }
      $("chart-tip").classList.add("hidden");
    });
  });
  $("chart").addEventListener("mouseleave", function () { $("chart-tip").classList.add("hidden"); });

  /* ---------- Kartu ringkasan ---------- */
  function setKpi(k, label, value, sub) {
    $(k + "-label").textContent = label; $(k + "-value").textContent = value; $(k + "-sub").textContent = sub;
  }
  function kpis(m) {
    // 1. Rasio kecepatan pada n terbesar yang kedua waktunya terukur.
    var both = m.filter(function (x) { return x.iterative_ns > 0 && x.recursive_memo_ns > 0; });
    if (!both.length) {
      setKpi("k1", "Perbandingan kecepatan", "–", "Semua waktu di bawah resolusi timer; gunakan n lebih besar.");
    } else {
      var b = both[both.length - 1], r = b.recursive_memo_ns / b.iterative_ns;
      setKpi("k1", r >= 1 ? "Iteratif lebih cepat" : "Rekursif lebih cepat", nf1.format(r >= 1 ? r : 1 / r) + "×",
        "pada n = " + App.fmtInt(b.n) + ": " + App.fmtMs(b.iterative_ns) + " vs " + App.fmtMs(b.recursive_memo_ns));
    }
    // 2. Rentang waktu per sel untuk n ≥ 100 (bukti empiris O(n × m)).
    var big = both.filter(function (x) { return x.n >= 100; });
    if (big.length < 2) {
      setKpi("k2", "Waktu per state potensial, iteratif (n ≥ 100)", "–", "Butuh ≥ 2 ukuran n ≥ 100 yang waktunya terukur.");
    } else {
      var rng = function (key) {
        var v = big.map(function (x) { return perCell(x[key], x); });
        return [Math.min.apply(null, v), Math.max.apply(null, v)];
      };
      var it = rng("iterative_ns"), rec = rng("recursive_memo_ns");
      var span = function (r) { return nf1.format(r[0]) === nf1.format(r[1]) ? nf1.format(r[0]) : nf1.format(r[0]) + "–" + nf1.format(r[1]); };
      var stable = it[1] / it[0] <= 2 && rec[1] / rec[0] <= 2;
      setKpi("k2", "Waktu per state potensial, iteratif (n ≥ 100)", span(it) + " ns",
        "rekursif " + span(rec) + " ns" + (stable ? " · rentang sempit: indikasi empiris O(n × m)" : ""));
    }
    // 3. Alokasi heap (TotalAlloc) pada n terbesar.
    var lg = m[m.length - 1];
    var same = nearlyEqual(lg.iterative_alloc_bytes, lg.recursive_memo_alloc_bytes);
    setKpi("k3", "Alokasi heap per eksekusi", App.fmtBytes(lg.iterative_alloc_bytes),
      "pada n = " + App.fmtInt(lg.n) + (same ? ", sama untuk kedua implementasi" : " · rekursif " + App.fmtBytes(lg.recursive_memo_alloc_bytes)));
  }

  var nfCell = new Intl.NumberFormat("id-ID", { minimumFractionDigits: 2, maximumFractionDigits: 2 });
  function perCell(ns, x) { return ns / Math.max(1, x.n * x.m); }
  function fmtNsCell(ns, x) { return nfCell.format(perCell(ns, x)) + " ns"; }

  // Waktu per sel = waktu ÷ (n × m). Bila O(n × m) berlaku, nilainya relatif stabil saat n membesar.
  function perCellNote(m) {
    var big = m.filter(function (x) { return x.n >= 100; });
    var el = $("per-cell-note");
    if (big.length < 2) {
      el.textContent = "Kolom “/ state” = waktu median ÷ (n × m). Jalankan beberapa ukuran ≥ 100 untuk melihat apakah nilainya stabil (indikasi empiris O(n × m)).";
      return;
    }
    function range(key) {
      var v = big.map(function (x) { return perCell(x[key], x); });
      return [Math.min.apply(null, v), Math.max.apply(null, v)];
    }
    var it = range("iterative_ns"), rec = range("recursive_memo_ns");
    var sizeRatio = big[big.length - 1].n * big[big.length - 1].m / (big[0].n * big[0].m);
    el.textContent = "Kolom “/ state” = waktu median ÷ (n × m). Untuk n ≥ 100, jumlah state potensial naik " + nfCell.format(sizeRatio).replace(/,00$/, "") +
      "× (dari n = " + App.fmtInt(big[0].n) + " ke " + App.fmtInt(big[big.length - 1].n) + "), sedangkan waktu per state iteratif berada di " +
      nfCell.format(it[0]) + "–" + nfCell.format(it[1]) + " ns dan rekursif " + nfCell.format(rec[0]) + "–" + nfCell.format(rec[1]) +
      " ns. Bila waktu per state tetap dalam rentang yang sempit (tidak ikut naik sebanding n), itu indikasi empiris bahwa waktu tumbuh sesuai O(n × m) — bukan bukti matematis; buktinya adalah analisis jumlah state di kartu Kompleksitas. " +
      "Kenaikan kecil pada n besar wajar karena efek cache memori.";
  }

  function render(d) {
    // Urutkan menurut n agar garis tidak bolak-balik bila ukuran diketik tidak berurutan.
    d.measurements.sort(function (a, b) { return a.n - b.n; });
    perCellNote(d.measurements);
    var m = d.measurements;
    kpis(m);
    drawChart();

    METRIC_NOTES.time = "Median dari " + d.repetitions + " pengulangan per ukuran (seed " + d.seed + "); tiap sampel minimal 1 ms, eksekusi singkat diulang lalu dirata-rata.";
    $("metric-note").textContent = METRIC_NOTES[metric];
    $("bench-sub").textContent = d.pattern_label + " · seed " + d.seed + " · " + d.repetitions + " pengulangan per ukuran · waktu = median";
    $("tb-bench").innerHTML = m.map(function (x) {
      var ratio = x.iterative_ns > 0 ? (x.recursive_memo_ns / x.iterative_ns) : 0;
      return "<tr>" +
        '<td class="r">' + App.fmtInt(x.n) + '</td><td class="r">' + App.fmtInt(x.m) + '</td><td class="r">' + App.fmtInt(x.lcs_length) + "</td>" +
        '<td class="r">' + App.fmtMs(x.iterative_ns) + '</td><td class="r">' + App.fmtMs(x.recursive_memo_ns) + "</td>" +
        '<td class="r">' + fmtNsCell(x.iterative_ns, x) + '</td><td class="r">' + fmtNsCell(x.recursive_memo_ns, x) + "</td>" +
        '<td class="r">' + (ratio > 0 && x.recursive_memo_ns > 0 ? ratio.toFixed(2).replace(".", ",") + "×" : "–") + "</td>" +
        '<td class="r">' + App.fmtBytes(x.iterative_alloc_bytes) + '</td><td class="r">' + App.fmtBytes(x.recursive_memo_alloc_bytes) + "</td>" +
        '<td class="r">' + App.fmtPct(100 * x.recursive_cells_ratio) + "</td>" +
        "<td>" + (x.valid ? '<span class="badge badge-success">✓ valid</span>' : '<span class="badge badge-error">✗</span>') + "</td></tr>";
    }).join("");

    var e = d.environment;
    $("env").innerHTML =
      "<dt>Versi Go</dt><dd>" + App.esc(e.go_version) + "</dd>" +
      "<dt>Sistem operasi</dt><dd>" + App.esc(e.os + "/" + e.arch) + "</dd>" +
      "<dt>CPU</dt><dd>" + App.esc((e.cpu_model || "–") + " · " + e.num_cpu + " core") + "</dd>" +
      "<dt>Pola input</dt><dd>" + App.esc(d.pattern_label) + "</dd>" +
      "<dt>Seed</dt><dd>" + d.seed + "</dd>" +
      "<dt>Pengulangan</dt><dd>" + d.repetitions + "</dd>" +
      "<dt>Metode ukur</dt><dd>" + App.esc(e.timer) + "</dd>" +
      "<dt>Statistik</dt><dd>" + App.esc(e.statistic) + "</dd>";
  }

  $("export").addEventListener("click", function () {
    if (!last) return;
    var rows = [["n", "m", "lcs_length", "iterative_median_ns", "recursive_memo_median_ns", "iterative_ns_per_potential_state", "recursive_ns_per_potential_state", "iterative_min_ns", "recursive_memo_min_ns",
      "iterative_heap_alloc_bytes", "recursive_memo_heap_alloc_bytes", "recursive_states_computed_ratio", "iterative_runs_per_sample", "recursive_memo_runs_per_sample", "valid"]];
    last.measurements.forEach(function (x) {
      rows.push([x.n, x.m, x.lcs_length, x.iterative_ns, x.recursive_memo_ns, perCell(x.iterative_ns, x).toFixed(4), perCell(x.recursive_memo_ns, x).toFixed(4), x.iterative_min_ns, x.recursive_memo_min_ns,
        x.iterative_alloc_bytes, x.recursive_memo_alloc_bytes, x.recursive_cells_ratio.toFixed(4), x.iterative_runs_per_sample || 1, x.recursive_memo_runs_per_sample || 1, x.valid]);
    });
    rows.push([]);
    rows.push(["pattern", last.pattern], ["seed", last.seed], ["repetitions", last.repetitions],
      ["go_version", last.environment.go_version], ["os", last.environment.os + "/" + last.environment.arch],
      ["cpu", last.environment.cpu_model], ["num_cpu", last.environment.num_cpu]);
    App.downloadCSV("benchmark_" + last.pattern + "_seed" + last.seed + ".csv", rows);
  });
})();
