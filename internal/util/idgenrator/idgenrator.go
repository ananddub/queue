package idgenerator

import (
	"crypto/rand"
	"fmt"
	"sync"
	"time"
)

type IDGenerator struct {
	mu           sync.Mutex
	lastUnixTime int64
	sequence     int64
	workerID     int64
}

const (
	// Custom epoch (January 1, 2024 00:00:00 UTC) - better than 2021
	epoch = int64(1704067200000) // milliseconds

	// Bit allocation for 64-bit ID
	timestampBits = 41 // ~69 years from epoch
	workerIDBits  = 10 // 1024 workers max
	sequenceBits  = 12 // 4096 sequences per millisecond

	// Maximum values
	maxWorkerID = -1 ^ (-1 << workerIDBits) // 1023
	maxSequence = -1 ^ (-1 << sequenceBits) // 4095

	// Bit shifts
	workerIDShift  = sequenceBits
	timestampShift = sequenceBits + workerIDBits
)

var (
	defaultGenerator *IDGenerator
	once             sync.Once
)

// NewIDGenerator creates a new ID generator with specified worker ID
func NewIDGenerator(workerID int64) *IDGenerator {
	if workerID < 0 || workerID > maxWorkerID {
		panic(fmt.Sprintf("workerID must be between 0 and %d, got %d", maxWorkerID, workerID))
	}
	return &IDGenerator{
		workerID: workerID,
	}
}

// NewDefaultIDGenerator creates a default ID generator with random worker ID
func NewDefaultIDGenerator() *IDGenerator {
	once.Do(func() {
		// Generate random worker ID for better uniqueness
		workerID := generateRandomWorkerID()
		defaultGenerator = NewIDGenerator(workerID)
	})
	return defaultGenerator
}

// generateRandomWorkerID generates a random worker ID
func generateRandomWorkerID() int64 {
	b := make([]byte, 2)
	if _, err := rand.Read(b); err != nil {
		// Fallback to time-based worker ID if crypto/rand fails
		return time.Now().UnixNano() % (maxWorkerID + 1)
	}
	// Make sure it's within bounds
	randomVal := int64(b[0])<<8 | int64(b[1])
	return randomVal % (maxWorkerID + 1)
}

// Generate creates a new unique int64 ID - HAMESHA UNIQUE! KABHI WAIT NAHI!
func (g *IDGenerator) Generate() int64 {
	g.mu.Lock()
	defer g.mu.Unlock()

	now := time.Now().UnixMilli()

	if now == g.lastUnixTime {
		g.sequence = (g.sequence + 1) & maxSequence
		if g.sequence == 0 {
			now = g.lastUnixTime + 1
		}
	} else if now < g.lastUnixTime {
		now = g.lastUnixTime + 1
		g.sequence = 0
	} else {
		g.sequence = 0
	}

	g.lastUnixTime = now

	timestamp := now - epoch

	// ID banao - hamesha unique hoga, kabhi wait nahi karega!
	id := (timestamp << timestampShift) |
		(g.workerID << workerIDShift) |
		g.sequence

	return id
}

func (g *IDGenerator) GenerateCustom(now int64, sequence int64) int64 {
	timestamp := now - epoch
	id := (timestamp << timestampShift) |
		(g.workerID << workerIDShift) |
		sequence

	return id
}

func GenerateCustom(now int64, sequence int64) int64 {
	return NewDefaultIDGenerator().GenerateCustom(now, sequence)
}

func Generate() int64 {
	return NewDefaultIDGenerator().Generate()
}

func MustGenerate() int64 {
	return Generate()
}

func Decode(id int64) (timestamp int64, workerID int64, sequence int64) {
	sequence = id & maxSequence
	workerID = (id >> workerIDShift) & maxWorkerID
	timestamp = (id >> timestampShift) + epoch
	return
}

func IsValid(id int64) bool {
	if id <= 0 {
		return false
	}

	timestamp := (id >> timestampShift) + epoch
	now := time.Now().UnixMilli()

	if timestamp > now+1000 {
		return false
	}

	if timestamp < epoch {
		return false
	}

	return true
}
