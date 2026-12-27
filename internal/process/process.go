package process

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"guiforcores/internal/platform"

	"github.com/shirou/gopsutil/v3/process"
)

func (Runner) ProcessInfo(pid int32) (string, error) {
	proc, err := process.NewProcess(pid)
	if err != nil {
		return "", err
	}

	name, err := proc.Name()
	if err == nil && name != "" {
		return name, nil
	}

	exePath, exeErr := proc.Exe()
	if exeErr == nil && exePath != "" {
		return filepath.Base(exePath), nil
	}

	cmdline, cmdlineErr := proc.CmdlineSlice()
	if cmdlineErr == nil && len(cmdline) > 0 && cmdline[0] != "" {
		return filepath.Base(cmdline[0]), nil
	}

	errs := []string{}
	if err != nil {
		errs = append(errs, "name: "+err.Error())
	}
	if exeErr != nil {
		errs = append(errs, "exe: "+exeErr.Error())
	}
	if cmdlineErr != nil {
		errs = append(errs, "cmdline: "+cmdlineErr.Error())
	}

	if len(errs) == 0 {
		return "", errors.New("failed to resolve process info")
	}

	return "", errors.New(strings.Join(errs, "; "))
}

func (Runner) ProcessMemory(pid int32) (uint64, error) {
	proc, err := process.NewProcess(pid)
	if err != nil {
		return 0, err
	}

	memInfo, err := proc.MemoryInfo()
	if err == nil && memInfo != nil {
		return memInfo.RSS, nil
	}

	if runtime.GOOS == "darwin" {
		rss, fallbackErr := getDarwinProcessRSS(pid)
		if fallbackErr == nil {
			return rss, nil
		}
		return 0, fmt.Errorf("memory info: %v; ps fallback: %w", err, fallbackErr)
	}

	if err == nil {
		err = errors.New("process memory unavailable")
	}
	return 0, err
}

func (Runner) KillProcess(pid int, timeout int) error {
	process, err := os.FindProcess(pid)
	if err != nil {
		return err
	}

	if err := platform.SendExitSignal(process); err != nil {
		slog.Warn("Send exit signal", "error", err)
	}

	return waitForProcessExitWithTimeout(process, timeout)
}

func waitForProcessExitWithTimeout(process *os.Process, timeoutSeconds int) error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeoutSeconds)*time.Second)
	defer cancel()

	interval := 10 * time.Millisecond
	maxInterval := 1000 * time.Millisecond

	for {
		select {
		case <-ctx.Done():
			if killErr := process.Kill(); killErr != nil {
				return fmt.Errorf("timed out after %d seconds waiting for process %d, and failed to kill it: %w", timeoutSeconds, process.Pid, killErr)
			}
			return nil

		default:
			alive, err := platform.IsProcessAlive(process)
			if err != nil {
				return fmt.Errorf("failed to check status of process %d: %w", process.Pid, err)
			}
			if !alive {
				return nil
			}

			time.Sleep(interval)
			interval = min(time.Duration(interval*2), maxInterval)
		}
	}
}

func getDarwinProcessRSS(pid int32) (uint64, error) {
	out, err := exec.Command("ps", "-o", "rss=", "-p", strconv.Itoa(int(pid))).CombinedOutput()
	if err != nil {
		output := strings.TrimSpace(string(out))
		if output == "" {
			return 0, err
		}
		return 0, fmt.Errorf("%v: %s", err, output)
	}

	rssKB := strings.TrimSpace(string(out))
	if rssKB == "" {
		return 0, fmt.Errorf("empty rss output")
	}

	rss, err := strconv.ParseUint(rssKB, 10, 64)
	if err != nil {
		return 0, err
	}

	return rss * 1024, nil
}
