package process

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestScanAndEmitOutputStopsAtKeyword(t *testing.T) {
	var emitted []string
	runner := Runner{
		Emit: func(_ string, args ...any) bool {
			if len(args) == 1 {
				if line, ok := args[0].(string); ok {
					emitted = append(emitted, line)
				}
			}
			return false
		},
	}

	done := make(chan struct{})
	runner.scanAndEmitOutput(
		strings.NewReader("booting\nready now\nafter ready\n"),
		"out",
		Options{StopOutputKeyword: "ready"},
		done,
	)
	<-done

	want := []string{"booting", "ready now"}
	if !reflect.DeepEqual(emitted, want) {
		t.Fatalf("emitted = %v, want %v", emitted, want)
	}
}

func TestTailAndEmitLogFileFlushesPendingLine(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "core.log")
	if err := os.WriteFile(logPath, []byte("line1\r\nline2"), 0o644); err != nil {
		t.Fatal(err)
	}

	var emitted []string
	runner := Runner{
		Emit: func(_ string, args ...any) bool {
			if len(args) == 1 {
				if line, ok := args[0].(string); ok {
					emitted = append(emitted, line)
				}
			}
			return false
		},
	}

	done := make(chan struct{})
	outputDone := make(chan struct{})
	close(done)

	runner.tailAndEmitLogFile(logPath, "out", Options{}, done, outputDone)
	<-outputDone

	want := []string{"line1", "line2"}
	if !reflect.DeepEqual(emitted, want) {
		t.Fatalf("emitted = %v, want %v", emitted, want)
	}
}
