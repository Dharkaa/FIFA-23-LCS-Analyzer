/* Halaman Ranking Comparison. */
(function () {
  "use strict";
  var PAGE = 50;
  var state = { data: null, byOverall: [], byPotential: [], page: 0 };
  var $ = function (id) { return document.getElementById(id); };

  var form = new App.PopulationForm($("population-form"));
  var run = form.onSubmit(async function (cfg) {
    var data = await App.api("/api/ranking/compare", cfg);
    state.data = data;
    state.byOverall = data.players;
    state.byPotential = data.players.slice().sort(function (a, b) { return a.rank_potential - b.rank_potential; });
    state.page = 0;
    renderSummary(data);
    App.renderBaseline(data);
    renderTables();
    $("results").classList.remove("hidden");
    $("to-analysis").href = "/analysis?" + form.toQuery();
    App.store.set("lastRun", {
      criteria: data.population.criteria, size: data.population_size, lcs: data.lcs_length,
      similarity: data.similarity_percent, at: Date.now()
    });
  }, "Membandingkan…");

  form.filtersLoaded.then(function () { if (form.hasQuery) run(); });

  function renderSummary(d) {
    $("s-size").textContent = App.fmtInt(d.population_size);
    $("s-criteria").textContent = d.population.criteria;
    $("s-lcs").textContent = App.fmtInt(d.lcs_length);
    $("s-match").innerHTML = d.results_match
      ? '<span class="badge badge-success">✓ iteratif = rekursif</span>'
      : '<span class="badge badge-error">✗ panjang berbeda</span>';
    $("s-sim").textContent = App.fmtPct(d.similarity_percent);
    $("s-same").textContent = App.fmtInt(d.same_rank_count);
  }

  function matches(p) {
    var q = $("q").value.trim().toLowerCase();
    if ($("only-lcs").checked && !p.in_lcs) return false;
    if (!q) return true;
    return p.name.toLowerCase().indexOf(q) >= 0 || String(p.id).indexOf(q) >= 0;
  }

  function row(p, rank, first, firstCls, second) {
    return '<tr class="' + (p.in_lcs ? "is-lcs" : "") + '">' +
      '<td class="r">' + rank + "</td>" +
      '<td class="r mono">' + p.id + "</td>" +
      '<td class="name" title="' + App.esc(p.name + (p.club ? " · " + p.club : "")) + '">' + App.esc(p.name) + "</td>" +
      '<td class="r" style="font-weight:600;color:' + firstCls + '">' + first + "</td>" +
      '<td class="r muted">' + second + "</td>" +
      "<td>" + (p.in_lcs ? '<span class="badge badge-lcs">LCS</span>' : "") + "</td></tr>";
  }

  function renderTables() {
    var o = state.byOverall.filter(matches);
    var pt = state.byPotential.filter(matches);
    var total = Math.max(o.length, pt.length);
    var pages = Math.max(1, Math.ceil(total / PAGE));
    if (state.page >= pages) state.page = pages - 1;
    var s = state.page * PAGE, e = s + PAGE;

    $("tb-overall").innerHTML = o.slice(s, e).map(function (p) {
      return row(p, p.rank_overall, p.overall, "var(--color-overall)", p.potential);
    }).join("") || '<tr><td colspan="6" class="empty">Tidak ada pemain yang cocok.</td></tr>';
    $("tb-potential").innerHTML = pt.slice(s, e).map(function (p) {
      return row(p, p.rank_potential, p.potential, "var(--color-potential-ink)", p.overall);
    }).join("") || '<tr><td colspan="6" class="empty">Tidak ada pemain yang cocok.</td></tr>';

    $("pager").innerHTML =
      '<span>Baris ' + (total ? App.fmtInt(s + 1) : 0) + "–" + App.fmtInt(Math.min(e, total)) + " dari " + App.fmtInt(total) + "</span>" +
      '<button class="btn btn-secondary btn-sm" data-p="-1" ' + (state.page === 0 ? "disabled" : "") + ">‹ Sebelumnya</button>" +
      '<span>Halaman ' + (state.page + 1) + " / " + pages + "</span>" +
      '<button class="btn btn-secondary btn-sm" data-p="1" ' + (state.page >= pages - 1 ? "disabled" : "") + ">Berikutnya ›</button>";
  }

  $("pager").addEventListener("click", function (ev) {
    var b = ev.target.closest("[data-p]");
    if (!b) return;
    state.page += +b.dataset.p;
    renderTables();
  });
  $("q").addEventListener("input", function () { state.page = 0; renderTables(); });
  $("only-lcs").addEventListener("change", function () { state.page = 0; renderTables(); });

  $("export").addEventListener("click", function () {
    if (!state.data) return;
    var rows = [["rank_overall", "rank_potential", "id", "name", "overall", "potential", "club", "position", "age", "in_lcs"]];
    state.byOverall.forEach(function (p) {
      rows.push([p.rank_overall, p.rank_potential, p.id, p.name, p.overall, p.potential, p.club || "", p.position || "", p.age || "", p.in_lcs ? 1 : 0]);
    });
    App.downloadCSV("ranking_comparison_n" + state.data.population_size + ".csv", rows);
  });
})();
