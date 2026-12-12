/* Halaman DP Visualization. */
(function () {
  "use strict";
  var $ = function (id) { return document.getElementById(id); };
  var last = null;

  var form = new App.PopulationForm($("population-form"), { max: App.limits.maxDP });
  var run = form.onSubmit(async function (cfg) {
    last = await App.api("/api/lcs/dp-table", cfg);
    render();
    $("results").classList.remove("hidden");
  }, "Membangun tabel…");

  form.filtersLoaded.then(function () { if (form.hasQuery) run(); });

  document.querySelectorAll('input[name="view"]').forEach(function (r) {
    r.addEventListener("change", render);
  });

  function header(p) {
    return '<span class="pid">' + p.id + '</span><span class="pname" title="' + App.esc(p.name) + '">' + App.esc(p.name) + "</span>";
  }

  function render() {
    if (!last) return;
    var d = last;
    var memo = document.querySelector('input[name="view"]:checked').value === "memo";
    var grid = memo ? d.memo : d.table;
    var onPath = new Set(d.path.map(function (c) { return c.i + "," + c.j; }));

    $("dp-title").textContent = memo ? "Memo rekursif (Top-Down)" : "Tabel DP iteratif (Bottom-Up)";
    $("dp-sub").textContent = d.population.criteria + " · n = m = " + d.x.length;
    $("legend-memo").classList.toggle("hidden", !memo);

    var html = '<thead><tr><th class="corner">X \\ Y</th><th class="corner">∅</th>';
    d.y.forEach(function (p, j) {
      html += '<th title="Y[' + j + "] · Potential " + p.rating + '">' + header(p) + "</th>";
    });
    html += "</tr></thead><tbody>";
    for (var i = 0; i <= d.x.length; i++) {
      html += "<tr>";
      html += i === 0 ? '<th class="corner">∅</th>' : '<th title="X[' + (i - 1) + "] · Overall " + d.x[i - 1].rating + '">' + header(d.x[i - 1]) + "</th>";
      for (var j = 0; j <= d.y.length; j++) {
        var v = grid[i][j];
        var cls = [];
        if (i === 0 || j === 0) cls.push("base");
        else if (d.x[i - 1].id === d.y[j - 1].id) cls.push("match");
        if (onPath.has(i + "," + j) && i > 0 && j > 0) cls.push("path");
        if (v < 0) cls.push("uncomputed");
        html += '<td class="' + cls.join(" ") + '" title="DP[' + i + "][" + j + "] = " + (v < 0 ? "tidak dihitung" : v) + '">' + (v < 0 ? "·" : v) + "</td>";
      }
      html += "</tr>";
    }
    $("dp-table").innerHTML = html + "</tbody>";

    $("dp-note").textContent = memo
      ? "Rekursif menghitung " + App.fmtInt(d.recursive_computed_cells) + " dari " + App.fmtInt(d.total_cells) +
        " sel (" + App.fmtPct(100 * d.recursive_computed_cells / Math.max(1, d.total_cells)) + "). Sel bertanda · bernilai −1 (sentinel) karena tidak pernah dikunjungi."
      : "Iteratif mengisi seluruh " + App.fmtInt(d.total_cells) + " sel. Panjang LCS = DP[" + d.x.length + "][" + d.y.length + "] = " + d.lcs_length + ".";

    var set = new Set(d.lcs_ids);
    var names = new Map(d.x.map(function (p) { return [p.id, p.name]; }));
    $("dp-lcs").innerHTML = d.lcs_ids.length
      ? d.lcs_ids.map(function (id) { return '<span class="chip lcs" title="' + App.esc(names.get(id)) + '">' + id + " · " + App.esc(names.get(id)) + "</span>"; }).join("")
      : '<span class="muted small">LCS kosong</span>';
  }
})();
