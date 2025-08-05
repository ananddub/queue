package service

import (
	"time"
)

func QueueWorker() {
	for _, ql := range Queue_Map {
		if ql.Queue.IsEmpty() {
			continue
		}
		item, err := ql.Queue.Dequeue()
		if err != nil {
			continue
		}
		if item.Value == "" {
			println("Empty item, skipping")
			continue
		}
		for _, conn := range ql.Listen {
			conn.Channel <- ChannelType{
				Msg:      item.Value,
				IsClosed: false,
			}
		}
	}
	// println("Queue worker finished processing ", flag)
}

func StartQueueWorker() {
	for {
		go QueueWorker()
		time.Sleep(1 * time.Second)
		// DeleteDiconectedClients()
	}
}
