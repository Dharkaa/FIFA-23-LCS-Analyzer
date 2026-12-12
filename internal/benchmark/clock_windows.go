//go:build windows

package benchmark

import (
	"syscall"
	"time"
	"unsafe"
)

// Di Windows, jam monotonic Go hanya diperbarui setiap tick timer sistem (±0,5–15,6 ms),
// sehingga eksekusi singkat bisa tercatat 0 ns. QueryPerformanceCounter memberi resolusi
// sekitar 100 ns dan tersedia lewat kernel32 tanpa dependensi tambahan.
var (
	kernel32   = syscall.NewLazyDLL("kernel32.dll")
	procQPC    = kernel32.NewProc("QueryPerformanceCounter")
	procQPF    = kernel32.NewProc("QueryPerformanceFrequency")
	qpcFreq    int64
	clockEpoch = time.Now()
)

func init() {
	var f int64
	if procQPF.Find() != nil || procQPC.Find() != nil {
		return
	}
	if r, _, _ := procQPF.Call(uintptr(unsafe.Pointer(&f))); r != 0 && f > 0 {
		qpcFreq = f
	}
}

// clockName dicatat di "Kondisi eksperimen".
func clockName() string {
	if qpcFreq > 0 {
		return "QueryPerformanceCounter (Windows)"
	}
	return "time.Now (monotonic)"
}

// nowNs mengembalikan waktu monotonic dalam nanodetik (titik nol bebas).
func nowNs() int64 {
	if qpcFreq == 0 {
		return time.Since(clockEpoch).Nanoseconds()
	}
	var c int64
	procQPC.Call(uintptr(unsafe.Pointer(&c)))
	// Dipecah agar c × 1e9 tidak overflow.
	return c/qpcFreq*1e9 + c%qpcFreq*1e9/qpcFreq
}
