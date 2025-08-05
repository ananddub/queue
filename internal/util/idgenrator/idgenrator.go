package idgenrator

import (
	"sync"
	"time"
)

type IDGenerator struct {
	workerID      int64
	sequence      int64
	lastTimestamp int64
	mutex         sync.Mutex
}

const (
	workerIDBits = 10
	sequenceBits = 12
	maxWorkerID  = -1 ^ (-1 << workerIDBits)
	maxSequence  = -1 ^ (-1 << sequenceBits)
	timeShift    = workerIDBits + sequenceBits
	workerShift  = sequenceBits
	epoch        = int64(1650000000000)
)

func NewIDGenerator(workerID int64) *IDGenerator {
	if workerID > maxWorkerID {
		panic("workerID exceeds limit")
	}
	return &IDGenerator{
		workerID: workerID,
	}
}

func currentMillis() int64 {
	return time.Now().UnixNano() / int64(time.Millisecond)
}

func (g *IDGenerator) waitNextMillis(last int64) int64 {
	ts := currentMillis()
	for ts <= last {
		ts = currentMillis()
	}
	return ts
}

func (g *IDGenerator) GenerateID() int64 {
	g.mutex.Lock()
	defer g.mutex.Unlock()

	ts := currentMillis() - epoch

	if ts == g.lastTimestamp {
		g.sequence++
		if g.sequence > maxSequence {
			ts = g.waitNextMillis(g.lastTimestamp) - epoch
			g.sequence = 0
		}
	} else {
		g.sequence = 0
	}
	g.lastTimestamp = ts

	id := (ts << timeShift) | (g.workerID << workerShift) | g.sequence
	return id
}
