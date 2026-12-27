package process

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"guiforcores/internal/platform"
)

type Options struct {
	PidFile           string
	LogFile           string
	StopOutputKeyword string
	WorkingDirectory  string
	Env               map[string]string
}

type Runner struct {
	Resolve func(string) string
	Emit    func(string, ...any) bool
}

func (r Runner) command(ctx context.Context, path string, args []string, options Options) *exec.Cmd {
	exePath := r.Resolve(path)

	if _, err := os.Stat(exePath); os.IsNotExist(err) {
		exePath = path
	}

	cmd := exec.CommandContext(ctx, exePath, args...)
	platform.SetCmdWindowHidden(cmd)

	if options.WorkingDirectory != "" {
		cmd.Dir = r.Resolve(options.WorkingDirectory)
	}
	cmd.Env = os.Environ()

	for key, value := range options.Env {
		cmd.Env = append(cmd.Env, key+"="+value)
	}

	return cmd
}

func (r Runner) Run(ctx context.Context, path string, args []string, options Options) (string, error) {
	cmd := r.command(ctx, path, args, options)
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		return "", ctx.Err()
	}

	output := strings.TrimSpace(platform.DecodeCommandOutput(out))

	if err != nil {
		if output == "" {
			return "", err
		}
		return "", errors.New(output)
	}

	return output, nil
}

func (r Runner) Start(path string, args []string, outEvent string, endEvent string, options Options) (int, error) {
	// Background processes must survive the end of the Wails method call.
	cmd := r.command(context.Background(), path, args, options)
	var pidPath, logPath string
	if options.PidFile != "" {
		pidPath = r.Resolve(options.PidFile)
	}
	done := make(chan struct{})
	outputDone := make(chan struct{})

	var stdout io.ReadCloser
	var err error
	var logFile *os.File

	switch {
	case options.LogFile != "":
		logPath = r.Resolve(options.LogFile)
		if err := os.MkdirAll(filepath.Dir(logPath), os.ModePerm); err != nil {
			return 0, err
		}

		logFile, err = os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
		if err != nil {
			return 0, err
		}
		defer logFile.Close()

		cmd.Stdout = logFile
		cmd.Stderr = logFile

	case outEvent != "":
		stdout, err = cmd.StdoutPipe()
		if err != nil {
			return 0, err
		}
		cmd.Stderr = cmd.Stdout
	}

	if err := cmd.Start(); err != nil {
		return 0, err
	}

	pid := cmd.Process.Pid

	if pidPath != "" {
		if err := os.WriteFile(pidPath, []byte(strconv.Itoa(pid)), os.ModePerm); err != nil {
			_ = platform.SendExitSignal(cmd.Process)
			_ = waitForProcessExitWithTimeout(cmd.Process, 10)
			_ = cmd.Wait()
			return 0, err
		}
	}

	if outEvent != "" {
		if logPath != "" {
			go r.tailAndEmitLogFile(logPath, outEvent, options, done, outputDone)
		} else {
			go r.scanAndEmitOutput(stdout, outEvent, options, outputDone)
		}
	} else {
		close(outputDone)
	}

	go func() {
		err := cmd.Wait()
		close(done)
		<-outputDone

		if pidPath != "" {
			_ = os.Remove(pidPath)
		}
		if endEvent != "" {
			if err != nil {
				r.Emit(endEvent, err.Error())
				return
			}
			r.Emit(endEvent)
		}
	}()

	return pid, nil
}
