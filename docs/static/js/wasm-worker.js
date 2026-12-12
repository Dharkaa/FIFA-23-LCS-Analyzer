// Web Worker: memuat versi WebAssembly dari backend Go dan menjawab permintaan API.
// Dipakai hanya pada versi statis (GitHub Pages). Perhitungan berat berjalan di sini
// sehingga halaman tidak membeku.
/* global Go, goInit, goApi */
importScripts("wasm_exec.js");

var ready = (async function () {
  var params = new URL(self.location.href).searchParams;
  var limits = params.get("limits") || "{}";
  var go = new Go();
  var wasmResp = fetch("../lcs.wasm");
  var csvResp = fetch("../data/FIFA23_official_data.csv");
  var result = WebAssembly.instantiateStreaming
    ? await WebAssembly.instantiateStreaming(wasmResp, go.importObject).catch(async function () {
        return WebAssembly.instantiate(await (await fetch("../lcs.wasm")).arrayBuffer(), go.importObject);
      })
    : await WebAssembly.instantiate(await (await wasmResp).arrayBuffer(), go.importObject);
  go.run(result.instance);
  var csv = new Uint8Array(await (await csvResp).arrayBuffer());
  var err = goInit(csv, limits);
  if (err) throw new Error(err);
})();

self.onmessage = async function (e) {
  var m = e.data;
  try {
    await ready;
    var r = goApi(m.method, m.url, m.body || "");
    self.postMessage({ id: m.id, status: r.status, body: r.body });
  } catch (err) {
    self.postMessage({ id: m.id, status: 500, body: JSON.stringify({ error: "Gagal memuat mesin LCS di browser: " + err.message }) });
  }
};
