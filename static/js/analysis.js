/* Halaman LCS Analysis. */
(function () {
  "use strict";
  var $ = function (id) { return document.getElementById(id); };
  var last = null;

  var form = new App.PopulationForm($("population-form"));
  var run = form.onSubmit(async function (cfg) {
    var d = await App.api("/api/ranking/compare", cfg);
    last = d;
    render(d);
    App.renderBaseline(d);
    App.renderTieSensitivity(d);
    $("results").classList.remove("hidden");
    App.store.set("lastRun", {
      criteria: d.population.criteria, size: d.population_size, lcs: d.lcs_length,
      similarity: d.similarity_percent, at: Date.now()
    });
  }, "Menghitung LCS…");

  form.filtersLoaded.then(function () { if (form.hasQuery) run(); });

  function check(ok, text) {
    return '<li><span class="ic ' + (ok ? "ic-ok" : "ic-bad") + '">' + (ok ? "✓" : "✗") + "</span><span>" + App.esc(text) + "</span></li>";
  }

  function render(d) {
    var lcsSet = new Set(d.iterative.lcs_ids);
    var recSet = new Set(d.recursive.lcs_ids);

    $("sim").textContent = App.fmtPct(d.similarity_percent);
    $("sim-bar").style.width = Math.min(100, d.similarity_percent) + "%";
    $("sim-text").textContent = d.similarity_note;

    $("len-x").textContent = App.fmtInt(d.ranking_overall.length);
    $("len-y").textContent = App.fmtInt(d.ranking_potential.length);
    $("len-it").textContent = App.fmtInt(d.iterative.length);
    $("len-rec").textContent = App.fmtInt(d.recursive.length);
    $("t-it").textContent = App.fmtMs(d.iterative.runtime_ns);
    $("t-rec").textContent = App.fmtMs(d.recursive.runtime_ns);

    var v = d.validation;
    var allOk = v.same_population && v.same_length && v.iterative_valid && v.recursive_valid;
    $("valid-badge").innerHTML = allOk
      ? '<span class="badge badge-success">✓ Semua validasi lolos</span>'
      : '<span class="badge badge-error">✗ Ada validasi yang gagal</span>';
    $("checklist").innerHTML =
      check(v.same_population, "Same Population: " + v.messages[0]) +
      check(v.same_length, v.messages[1]) +
      check(v.iterative_valid, v.messages[2]) +
      check(v.recursive_valid, v.messages[3]) +
      '<li><span class="ic ic-info">i</span><span>' + App.esc(v.messages[4]) + "</span></li>" +
      '<li><span class="ic ic-info">i</span><span>Tie-breaking ranking: ' + App.esc(d.tie_break) + ". " + App.esc(d.population.criteria) + ".</span></li>";

    $("x-info").textContent = "n = " + App.fmtInt(d.ranking_overall.length);
    $("y-info").textContent = "m = " + App.fmtInt(d.ranking_potential.length);
    App.renderSeq($("seq-x"), d.ranking_overall, lcsSet);
    App.renderSeq($("seq-y"), d.ranking_potential, lcsSet);
    $("it-len").textContent = "panjang " + App.fmtInt(d.iterative.length);
    $("rec-len").textContent = "panjang " + App.fmtInt(d.recursive.length);
    App.renderSeq($("seq-it"), d.iterative.lcs_ids, lcsSet);
    App.renderSeq($("seq-rec"), d.recursive.lcs_ids, recSet);

    var byId = new Map(d.players.map(function (p) { return [p.id, p]; }));
    $("tb-lcs").innerHTML = d.iterative.lcs_ids.slice(0, 2000).map(function (id, i) {
      var p = byId.get(id);
      return '<tr class="is-lcs"><td class="r">' + (i + 1) + '</td><td class="r mono">' + p.id + '</td><td class="name">' + App.esc(p.name) +
        "</td><td>" + App.esc(p.club || "–") + "</td><td>" + App.esc(p.position || "–") + '</td><td class="r">' + (p.age || "–") +
        '</td><td class="r">' + p.overall + '</td><td class="r" style="color:var(--color-overall)">' + p.rank_overall +
        '</td><td class="r">' + p.potential + '</td><td class="r" style="color:var(--color-potential-ink)">' + p.rank_potential + "</td></tr>";
    }).join("") || '<tr><td colspan="10" class="empty">LCS kosong.</td></tr>';
  }

  $("export").addEventListener("click", function () {
    if (!last) return;
    var byId = new Map(last.players.map(function (p) { return [p.id, p]; }));
    var rows = [["lcs_order", "id", "name", "club", "position", "age", "overall", "rank_overall", "potential", "rank_potential"]];
    last.iterative.lcs_ids.forEach(function (id, i) {
      var p = byId.get(id);
      rows.push([i + 1, p.id, p.name, p.club || "", p.position || "", p.age || "", p.overall, p.rank_overall, p.potential, p.rank_potential]);
    });
    rows.push([]);
    rows.push(["population", last.population.criteria]);
    rows.push(["population_size", last.population_size]);
    rows.push(["lcs_length", last.lcs_length]);
    rows.push(["similarity_percent", last.similarity_percent.toFixed(4)]);
    rows.push(["iterative_runtime_ns", last.iterative.runtime_ns]);
    rows.push(["recursive_runtime_ns", last.recursive.runtime_ns]);
    rows.push(["random_baseline_trials", last.baseline.trials], ["random_baseline_mean_length", last.baseline.mean_length.toFixed(2)],
      ["random_baseline_lengths", last.baseline.lengths.join(" ")], ["ratio_vs_random", last.baseline.ratio.toFixed(4)]);
    App.downloadCSV("lcs_result_n" + last.population_size + ".csv", rows);
  });
})();
