package xray

import (
	"bytes"
	"testing"
)

func TestSplitCrashCapture(t *testing.T) {
	const report = "panic: extending out of bound\n\ngoroutine 127754 [running]:\nexample.function()\n\tfile.go:77\n"
	for i := 1; i < len(report); i++ {
		lw := NewLogWriter()
		lw.Write([]byte("info: exception and panic: are ordinary words\n"))
		lw.Write([]byte(report[:i]))
		lw.Write([]byte(report[i:]))
		if string(lw.takeCrash()) != report || lw.FailureLine() != "panic: extending out of bound" {
			t.Fatalf("split %d", i)
		}
		lw.Write([]byte("normal startup\n"))
		if len(lw.takeCrash()) != 0 {
			t.Fatal("stale report")
		}
	}
}
func TestBoundedCrashCapture(t *testing.T) {
	lw := NewLogWriter()
	lw.Write([]byte("fatal error: sample\n"))
	lw.Write(bytes.Repeat([]byte("x"), maxCrashBytes*2))
	if len(lw.takeCrash()) != maxCrashBytes {
		t.Fatal("unbounded crash capture")
	}
}
