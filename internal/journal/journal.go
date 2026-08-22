package journal

import (
	"fmt"
	"sync"
	"time"

	"github.com/lacsar712/cryovac/internal/model"
)

type Journal struct {
	mu sync.Mutex
	capacity int
	entries []model.JournalEntry
	seq int
}

func New(capacity int) *Journal {
	if capacity < 1 { capacity = 100 }
	return &Journal{capacity: capacity}
}

func (j *Journal) append(level, source, msg string) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.seq++
	entry := model.JournalEntry{ID: fmt.Sprintf("J-%06d", j.seq), Level: level, Source: source, Message: msg, Timestamp: time.Now()}
	if len(j.entries) >= j.capacity {
		copy(j.entries, j.entries[1:])
		j.entries[len(j.entries)-1] = entry
	} else {
		j.entries = append(j.entries, entry)
	}
}

func (j *Journal) Info(source, msg string)  { j.append("info", source, msg) }
func (j *Journal) Warn(source, msg string)  { j.append("warn", source, msg) }
func (j *Journal) Recent(n int) []model.JournalEntry {
	j.mu.Lock()
	defer j.mu.Unlock()
	if n > len(j.entries) { n = len(j.entries) }
	out := make([]model.JournalEntry, n)
	copy(out, j.entries[len(j.entries)-n:])
	return out
}
