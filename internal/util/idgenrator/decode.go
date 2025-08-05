package idgenrator

import (
	"time"
)

const (
	sequenceMask = int64(-1) ^ (int64(-1) << sequenceBits)
	workerIDMask = int64(-1) ^ (int64(-1) << workerIDBits)
)

func DecodeID(id int64) (timestamp time.Time, workerID, sequence int64) {
	sequence = id & sequenceMask
	workerID = (id >> workerShift) & workerIDMask
	timestampMillis := (id >> timeShift) + epoch
	timestamp = time.UnixMilli(timestampMillis)
	return
}
