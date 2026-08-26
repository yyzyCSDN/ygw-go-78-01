package record

import (
	"bufio"
	"encoding/json"
	"os"

	"railx/internal/model"
)

func (j *Journal) ReadLast(count int) ([]model.Event, error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if err := j.closeCurrent(); err != nil {
		return nil, err
	}
	f, err := os.Open(j.path())
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	defer f.Close()
	var events []model.Event
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		var ev model.Event
		if err := json.Unmarshal(scanner.Bytes(), &ev); err != nil {
			continue
		}
		events = append(events, ev)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if count >= 0 && len(events) > count {
		events = events[len(events)-count:]
	}
	return events, nil
}

func (j *Journal) Count() (int, error) {
	events, err := j.ReadLast(-1)
	if err != nil {
		return 0, err
	}
	return len(events), nil
}
