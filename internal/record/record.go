package record

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"railx/internal/model"
)

type Journal struct {
	mu        sync.Mutex
	dir       string
	current   *os.File
	openCount int
	seq       int64
}

func NewJournal(dir string) *Journal {
	return &Journal{dir: dir}
}

func (j *Journal) path() string {
	return filepath.Join(j.dir, "events.log")
}

func (j *Journal) openForWrite() error {
	if j.current != nil {
		return nil
	}
	f, err := os.OpenFile(j.path(), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}
	j.current = f
	j.openCount++
	return nil
}

func (j *Journal) closeCurrent() error {
	if j.current == nil {
		return nil
	}
	err := j.current.Close()
	j.current = nil
	if err != nil {
		return err
	}
	if j.openCount > 0 {
		j.openCount--
	}
	return nil
}


func (j *Journal) Write(ev model.Event) error {
	j.mu.Lock()
	defer j.mu.Unlock()
	if err := j.openForWrite(); err != nil {
		return err
	}
	j.seq++
	ev.Seq = j.seq
	ev.At = time.Now()
	line, err := json.Marshal(ev)
	if err != nil {
		return err
	}
	if _, err := j.current.Write(append(line, '\n')); err != nil {
		return err
	}
	return nil
}
func (j *Journal) WriteEvent(kind string, route model.RouteID, detail string, hash uint64) error {
	return j.Write(model.Event{Kind: kind, Route: route, Detail: detail, Hash: hash})
}

func (j *Journal) HandleCount() int {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.openCount
}

func (j *Journal) Rotate() error {
	j.mu.Lock()
	defer j.mu.Unlock()
	if err := j.closeCurrent(); err != nil {
		return err
	}
	old := j.path()
	backup := fmt.Sprintf("%s.%d", old, time.Now().UnixNano())
	if err := os.Rename(old, backup); err != nil && !os.IsNotExist(err) {
		return err
	}
	return j.openForWrite()
}

func (j *Journal) CloseIdle() error {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.closeCurrent()
}

func (j *Journal) Close() error {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.closeCurrent()
}

func (j *Journal) Seq() int64 {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.seq
}
