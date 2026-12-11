//go:build js && wasm

// Command wasm menjalankan seluruh API FIFA 23 LCS Analyzer di dalam browser
// (WebAssembly), sehingga website dapat di-hosting statis di GitHub Pages.
//
// Dari JavaScript:
//
//	goInit(csvBytes Uint8Array, limitsJSON string) -> string error ("" bila sukses)
//	goApi(method, url, body string) -> {status: number, body: string}
package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"syscall/js"

	"fifa23-lcs-analyzer/internal/data"
	"fifa23-lcs-analyzer/internal/handler"
)

var routes http.Handler

func main() {
	js.Global().Set("goInit", js.FuncOf(func(this js.Value, args []js.Value) any {
		buf := make([]byte, args[0].Get("length").Int())
		js.CopyBytesToGo(buf, args[0])
		var limits handler.Limits
		if err := json.Unmarshal([]byte(args[1].String()), &limits); err != nil {
			return "limits tidak valid: " + err.Error()
		}
		ds, loadErr := data.Load(bytes.NewReader(buf))
		srv, err := handler.New(ds, loadErr, limits, "")
		if err != nil {
			return err.Error()
		}
		routes = srv.Routes()
		if loadErr != nil {
			return "dataset gagal dimuat: " + loadErr.Error()
		}
		return ""
	}))
	js.Global().Set("goApi", js.FuncOf(func(this js.Value, args []js.Value) any {
		method, url, body := args[0].String(), args[1].String(), args[2].String()
		req := httptest.NewRequest(method, url, strings.NewReader(body))
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		rec := httptest.NewRecorder()
		routes.ServeHTTP(rec, req)
		return map[string]any{"status": rec.Code, "body": rec.Body.String()}
	}))
	select {}
}
