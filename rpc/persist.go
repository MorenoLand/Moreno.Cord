package rpc

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/sys/windows"
)

type saved struct {
	PID      uint32         `json:"pid"`
	Activity map[string]any `json:"activity"`
}

func statePath() string {
	dir, _ := os.UserCacheDir()
	return filepath.Join(dir, "Moreno.Cord", "activity.json")
}

func running(pid uint32) bool {
	handle, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return false
	}
	defer windows.CloseHandle(handle)
	var code uint32
	return windows.GetExitCodeProcess(handle, &code) == nil && code == 259
}

func (s *Server) list() []map[string]any {
	list := []map[string]any{}
	for _, a := range s.active {
		list = append(list, a)
	}
	for _, kept := range s.kept {
		list = append(list, kept.Activity)
	}
	return list
}

func (s *Server) store() {
	all := []saved{}
	for conn, a := range s.active {
		all = append(all, saved{s.pids[conn], a})
	}
	for _, kept := range s.kept {
		all = append(all, kept)
	}
	data, err := json.Marshal(all)
	if err == nil && os.MkdirAll(filepath.Dir(statePath()), 0o700) == nil {
		os.WriteFile(statePath(), data, 0o600)
	}
}

func (s *Server) restore() {
	data, err := os.ReadFile(statePath())
	var all []saved
	if err != nil || json.Unmarshal(data, &all) != nil {
		return
	}
	for _, kept := range all {
		if kept.PID != 0 && running(kept.PID) {
			s.kept[kept.PID] = kept
		}
	}
	if len(s.kept) > 0 {
		s.publish(s.list())
	}
}

func (s *Server) watch() {
	for {
		select {
		case <-s.done:
			return
		case <-time.After(10 * time.Second):
		}
		s.mutex.Lock()
		changed := false
		for pid := range s.kept {
			if !running(pid) {
				delete(s.kept, pid)
				changed = true
			}
		}
		if changed {
			s.store()
			s.publish(s.list())
		}
		s.mutex.Unlock()
	}
}
