package desktop

import (
	"crypto/sha256"
	"encoding/hex"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func (s *Service) singleInstance(multiple bool) *application.SingleInstanceOptions {
	if multiple {
		return nil
	}
	sum := sha256.Sum256([]byte(s.env.DataDir))
	return &application.SingleInstanceOptions{
		UniqueID: s.env.AppID + "-" + hex.EncodeToString(sum[:8]),
		OnSecondInstanceLaunch: func(data application.SecondInstanceData) {
			s.launch(data.Args)
		},
	}
}

// PrepareReload pauses launch delivery before the current page goes away.
func (s *Service) PrepareReload() {
	s.launchMu.Lock()
	s.ready = false
	s.launchMu.Unlock()
}

// New launches wait for the current page to finish loading its stores.
func (s *Service) launch(args []string) {
	s.launchMu.Lock()
	if !s.ready {
		s.pending = append(s.pending, args)
		s.launchMu.Unlock()
		return
	}
	s.launchMu.Unlock()
	s.forwardLaunch(args)
}

func (s *Service) isReady() bool {
	s.launchMu.Lock()
	defer s.launchMu.Unlock()
	return s.ready
}

func (s *Service) takePendingLaunches() [][]string {
	s.launchMu.Lock()
	defer s.launchMu.Unlock()
	pending := s.pending
	s.pending = nil
	s.ready = true
	return pending
}

func (s *Service) flushLaunches() {
	for _, args := range s.takePendingLaunches() {
		s.forwardLaunch(args)
	}
}

func (s *Service) forwardLaunch(args []string) {
	s.ShowMainWindow()
	s.app.Event.Emit("onLaunchApp", args)
}
