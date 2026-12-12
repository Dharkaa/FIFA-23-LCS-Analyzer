//go:build !windows

package benchmark

import "time"

var clockEpoch = time.Now()

// clockName dicatat di "Kondisi eksperimen".
func clockName() string { return "time.Now (monotonic)" }

// nowNs mengembalikan waktu monotonic dalam nanodetik (titik nol bebas).
func nowNs() int64 { return time.Since(clockEpoch).Nanoseconds() }
