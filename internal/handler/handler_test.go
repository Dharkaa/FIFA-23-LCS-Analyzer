package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"fifa23-lcs-analyzer/internal/data"
)

const testCSV = `ID,Name,Age,Overall,Potential,Club,Position
101,Player A,20,91,95,Club X,ST
102,Player B,25,89,90,Club X,GK
103,Player C,22,87,93,Club Y,ST
104,Player D,30,85,88,Club Y,GK
105,Player E,19,83,91,Club Y,ST
`

func newTestServer(t *testing.T) http.Handler {
	t.Helper()
	ds, err := data.Load(strings.NewReader(testCSV))
	if err != nil {
		t.Fatal(err)
	}
	ds.File = "test.csv"
	s, err := New(ds, nil, Limits{MaxPopulation: 4, MaxBenchmarkN: 100, MaxBenchSizes: 5, MaxRepetitions: 5, MaxDP: 5}, "../..")
	if err != nil {
		t.Fatal(err)
	}
	return s.Routes()
}

func post(h http.Handler, url, body string) *httptest.ResponseRecorder {
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, url, strings.NewReader(body)))
	return rr
}

func TestPagesRender(t *testing.T) {
	h := newTestServer(t)
	for _, p := range []string{"/", "/dataset", "/ranking", "/analysis", "/dp", "/performance"} {
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, p, nil))
		if rr.Code != 200 || !strings.Contains(rr.Body.String(), "FIFA 23 LCS Analyzer") {
			t.Errorf("%s: status %d", p, rr.Code)
		}
	}
}

func TestCompareEndToEnd(t *testing.T) {
	h := newTestServer(t)
	// Filter klub Y → 3 pemain (103, 104, 105), di bawah batas aman 4.
	rr := post(h, "/api/ranking/compare", `{"population":{"mode":"all_valid","filters":{"club":"Club Y"}}}`)
	if rr.Code != 200 {
		t.Fatalf("status %d: %s", rr.Code, rr.Body)
	}
	var resp CompareResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.PopulationSize != 3 || !resp.ResultsMatch || !resp.Validation.IterativeValid || !resp.Validation.RecursiveValid {
		t.Fatalf("hasil tidak valid: %+v", resp)
	}
	// Overall: 103,104,105 ; Potential: 103,105,104 → LCS = 2
	if resp.LCSLength != 2 {
		t.Errorf("panjang LCS = %d, want 2", resp.LCSLength)
	}
	if b := resp.Baseline; b.Trials != DefaultBaselineTrials || b.RequestedTrials != DefaultBaselineTrials ||
		len(b.Lengths) != DefaultBaselineTrials || b.MeanLength <= 0 || b.Ratio <= 0 {
		t.Errorf("pembanding acak tidak lengkap: %+v", b)
	}
	ts := resp.TieSensitivity
	if ts == nil || ts.MainLength != resp.LCSLength || ts.Delta != ts.AltLength-ts.MainLength || ts.AltLength < 1 {
		t.Errorf("uji sensitivitas tie-breaker tidak lengkap: %+v", ts)
	}
}

func TestCompareRejectsBadInput(t *testing.T) {
	h := newTestServer(t)
	bodies := []string{
		`{"population":{"mode":"all_valid"}}`,                        // 5 > batas 4
		`{"population":{"mode":"sample","sample_size":0}}`,           // nol
		`{"population":{"mode":"sample","sample_size":-1}}`,          // negatif
		`{"population":{"mode":"sample","sample_size":10}}`,          // > pemain valid
		`{"population":{"mode":"top_n"}}`,                            // mode tidak dikenal
		`{"population":{"filters":{"position":"CB"}}}`,               // filter kosong
		`{"population":{"mode":"sample","sample_size":2},"ids":[1]}`, // field tak dikenal (ID dari browser)
		`bukan json`,
	}
	for _, b := range bodies {
		if rr := post(h, "/api/ranking/compare", b); rr.Code != http.StatusBadRequest {
			t.Errorf("%s → status %d, want 400 (%s)", b, rr.Code, rr.Body)
		}
	}
}

func TestDPAndBenchmark(t *testing.T) {
	h := newTestServer(t)
	rr := post(h, "/api/lcs/dp-table", `{"population":{"mode":"sample","sample_size":5,"seed":1}}`)
	if rr.Code != 200 {
		t.Fatalf("dp-table status %d: %s", rr.Code, rr.Body)
	}
	var dp DPResponse
	json.Unmarshal(rr.Body.Bytes(), &dp)
	if len(dp.Table) != 6 || dp.LCSLength != 3 {
		t.Errorf("tabel DP salah: rows=%d lcs=%d", len(dp.Table), dp.LCSLength)
	}
	rr = post(h, "/api/benchmark", `{"sizes":[3,5],"repetitions":2,"seed":1,"pattern":"dataset"}`)
	if rr.Code != 200 {
		t.Fatalf("benchmark status %d: %s", rr.Code, rr.Body)
	}
	if rr = post(h, "/api/benchmark", `{"sizes":[1000],"repetitions":2,"pattern":"random"}`); rr.Code != 400 {
		t.Errorf("ukuran di atas batas harus ditolak, status %d", rr.Code)
	}
}
