package process

import (
	"bufio"
	"errors"
	"io"
	"log/slog"
	"os"
	"slices"
	"strings"
	"time"

	"guiforcores/internal/platform"
)

func (r Runner) scanAndEmitOutput(reader io.Reader, outEvent string, options Options, outputDone chan<- struct{}) {
	defer close(outputDone)

	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)
	stopOutput := false

	for scanner.Scan() {
		text := platform.DecodeCommandOutput(scanner.Bytes())

		if !stopOutput {
			r.Emit(outEvent, text)

			if options.StopOutputKeyword != "" && strings.Contains(text, options.StopOutputKeyword) {
				stopOutput = true
			}
		}
	}

	_ = scanner.Err()
}

func (r Runner) tailAndEmitLogFile(path string, outEvent string, options Options, done <-chan struct{}, outputDone chan<- struct{}) {
	defer close(outputDone)

	offset := int64(0)
	pending := ""
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	emitLine := func(text string) bool {
		text = platform.DecodeCommandOutput([]byte(text))
		text = strings.TrimRight(text, "\r")

		if text == "" {
			return false
		}

		r.Emit(outEvent, text)
		return options.StopOutputKeyword != "" && strings.Contains(text, options.StopOutputKeyword)
	}

	readNewContent := func(flush bool) bool {
		data, nextOffset, err := readFileRange(path, offset)
		if err != nil {
			if !errors.Is(err, os.ErrNotExist) {
				slog.Warn("Failed to read log file", "path", path, "error", err)
			}
			return false
		}

		if len(data) == 0 {
			if flush && pending != "" {
				return emitLine(pending)
			}
			offset = nextOffset
			return false
		}

		offset = nextOffset
		chunk := pending + string(data)
		lines := strings.Split(chunk, "\n")
		pending = lines[len(lines)-1]

		if slices.ContainsFunc(lines[:len(lines)-1], emitLine) {
			pending = ""
			return true
		}

		if flush && pending != "" {
			if emitLine(pending) {
				pending = ""
				return true
			}
			pending = ""
		}

		return false
	}

	for {
		select {
		case <-done:
			_ = readNewContent(true)
			return
		case <-ticker.C:
			if readNewContent(false) {
				return
			}
		}
	}
}

func readFileRange(path string, offset int64) ([]byte, int64, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, offset, err
	}
	defer file.Close()

	stat, err := file.Stat()
	if err != nil {
		return nil, offset, err
	}

	size := stat.Size()
	if offset > size {
		offset = size
	}
	if size == offset {
		return nil, offset, nil
	}

	buf := make([]byte, size-offset)
	n, err := file.ReadAt(buf, offset)
	if err != nil && err != io.EOF {
		return nil, offset, err
	}

	return buf[:n], offset + int64(n), nil
}
