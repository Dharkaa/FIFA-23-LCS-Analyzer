/* Halaman Performance Analysis — benchmark + grafik Chart.js. */
(function () {
  "use strict";
  var $ = function (id) { return document.getElementById(id); };
  var COLORS = { iterative: "#2563EB", recursive: "#F59E0B" };
  var charts = {};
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
      render(last);
      $("results").classList.remove("hidden");
      $("bench-note").textContent = "Selesai dalam " + App.fmtInt(last.total_ms) + " ms.";
    } catch (e) {
      showError(e.message);
    } finally {
      App.setBusy($("bench-btn"), false);
    }
  });

  function lineChart(id, labels, it, rec, unit) {
    if (charts[id]) charts[id].destroy();
    // Garis rekursif putus-putus + marker segitiga: identitas tidak bergantung pada warna saja,
    // dan kedua garis tetap terlihat ketika nilainya sama (mis. grafik memori).
    var ds = function (label, data, color, shape, dash, order) {
      return {
        order: order,
        label: label, data: labels.map(function (n, i) { return { x: n, y: data[i] }; }),
        borderColor: color, backgroundColor: color, borderDash: dash || [],
        borderWidth: 2, pointRadius: 4, pointHoverRadius: 6, pointStyle: shape, tension: 0
      };
    };
    charts[id] = new Chart($(id), {
      type: "line",
      data: {
        datasets: [
          ds("Iteratif (Bottom-Up)", it, COLORS.iterative, "circle", [], 1),
          ds("Rekursif + Memoization", rec, COLORS.recursive, "triangle", [6, 4], 0)
        ]
      },
      options: {
        responsive: true, maintainAspectRatio: false,
        interaction: { mode: "index", intersect: false },
        // order 0 (rekursif) digambar di atas order 1 (iteratif) agar garis putus-putus tetap terlihat saat berimpit.
        plugins: {
          legend: { position: "top", align: "start", labels: { sort: function (a, b) { return a.datasetIndex - b.datasetIndex; }, usePointStyle: true, boxWidth: 8, boxHeight: 8, color: "#111827", font: { family: "Inter, system-ui, sans-serif" } } },
          tooltip: {
            callbacks: {
              title: function (items) { return "n = " + App.fmtInt(items[0].parsed.x); },
              label: function (c) { return c.dataset.label + ": " + new Intl.NumberFormat("id-ID", { maximumFractionDigits: 3 }).format(c.parsed.y) + " " + unit; }
            }
          }
        },
        scales: {
          x: { type: "linear", beginAtZero: true, title: { display: true, text: "Ukuran input n (= m), skala linear", color: "#64748B" }, grid: { display: false }, ticks: { color: "#64748B" } },
          y: { beginAtZero: true, title: { display: true, text: unit, color: "#64748B" }, grid: { color: "#EEF2F7" }, ticks: { color: "#64748B" } }
        }
      }
    });
  }

  var nfCell = new Intl.NumberFormat("id-ID", { minimumFractionDigits: 2, maximumFractionDigits: 2 });
  function perCell(ns, x) { return ns / Math.max(1, x.n * x.m); }
  function fmtNsCell(ns, x) { return nfCell.format(perCell(ns, x)) + " ns"; }

  // Waktu per sel = waktu ÷ (n × m). Bila O(n × m) berlaku, nilainya relatif stabil saat n membesar.
  function perCellNote(m) {
    var big = m.filter(function (x) { return x.n >= 100; });
    var el = $("per-cell-note");
    if (big.length < 2) {
      el.textContent = "Kolom “/ sel” = waktu median ÷ (n × m). Jalankan beberapa ukuran ≥ 100 untuk melihat apakah nilainya stabil (bukti empiris O(n × m)).";
      return;
    }
    function range(key) {
      var v = big.map(function (x) { return perCell(x[key], x); });
      return [Math.min.apply(null, v), Math.max.apply(null, v)];
    }
    var it = range("iterative_ns"), rec = range("recursive_memo_ns");
    var sizeRatio = big[big.length - 1].n * big[big.length - 1].m / (big[0].n * big[0].m);
    el.textContent = "Kolom “/ sel” = waktu median ÷ (n × m). Untuk n ≥ 100, jumlah sel naik " + nfCell.format(sizeRatio).replace(/,00$/, "") +
      "× (dari n = " + App.fmtInt(big[0].n) + " ke " + App.fmtInt(big[big.length - 1].n) + "), sedangkan waktu per sel iteratif berada di " +
      nfCell.format(it[0]) + "–" + nfCell.format(it[1]) + " ns dan rekursif " + nfCell.format(rec[0]) + "–" + nfCell.format(rec[1]) +
      " ns. Jika waktu per sel tetap dalam rentang yang sempit (tidak ikut naik sebanding n), pertumbuhan waktu konsisten dengan O(n × m). " +
      "Kenaikan kecil pada n besar wajar karena efek cache memori.";
  }

  function render(d) {
    perCellNote(d.measurements);
    var m = d.measurements;
    var labels = m.map(function (x) { return x.n; });
    lineChart("chart-time", labels,
      m.map(function (x) { return x.iterative_ns / 1e6; }),
      m.map(function (x) { return x.recursive_memo_ns / 1e6; }), "ms");
    lineChart("chart-mem", labels,
      m.map(function (x) { return x.iterative_alloc_bytes / 1048576; }),
      m.map(function (x) { return x.recursive_memo_alloc_bytes / 1048576; }), "MB");

    $("bench-sub").textContent = d.pattern_label + " · seed " + d.seed + " · " + d.repetitions + " pengulangan per ukuran · waktu = median";
    $("tb-bench").innerHTML = m.map(function (x) {
      var ratio = x.iterative_ns > 0 ? (x.recursive_memo_ns / x.iterative_ns) : 0;
      return "<tr>" +
        '<td class="r">' + App.fmtInt(x.n) + '</td><td class="r">' + App.fmtInt(x.m) + '</td><td class="r">' + App.fmtInt(x.lcs_length) + "</td>" +
        '<td class="r">' + App.fmtMs(x.iterative_ns) + '</td><td class="r">' + App.fmtMs(x.recursive_memo_ns) + "</td>" +
        '<td class="r">' + fmtNsCell(x.iterative_ns, x) + '</td><td class="r">' + fmtNsCell(x.recursive_memo_ns, x) + "</td>" +
        '<td class="r">' + ratio.toFixed(2).replace(".", ",") + "×</td>" +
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
    var rows = [["n", "m", "lcs_length", "iterative_median_ns", "recursive_memo_median_ns", "iterative_ns_per_cell", "recursive_ns_per_cell", "iterative_min_ns", "recursive_memo_min_ns",
      "iterative_alloc_bytes", "recursive_memo_alloc_bytes", "recursive_cells_ratio", "valid"]];
    last.measurements.forEach(function (x) {
      rows.push([x.n, x.m, x.lcs_length, x.iterative_ns, x.recursive_memo_ns, perCell(x.iterative_ns, x).toFixed(4), perCell(x.recursive_memo_ns, x).toFixed(4), x.iterative_min_ns, x.recursive_memo_min_ns,
        x.iterative_alloc_bytes, x.recursive_memo_alloc_bytes, x.recursive_cells_ratio.toFixed(4), x.valid]);
    });
    rows.push([]);
    rows.push(["pattern", last.pattern], ["seed", last.seed], ["repetitions", last.repetitions],
      ["go_version", last.environment.go_version], ["os", last.environment.os + "/" + last.environment.arch],
      ["cpu", last.environment.cpu_model], ["num_cpu", last.environment.num_cpu]);
    App.downloadCSV("benchmark_" + last.pattern + "_seed" + last.seed + ".csv", rows);
  });
})();
