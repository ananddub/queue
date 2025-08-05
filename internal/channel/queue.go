package channel

type QueueItem struct {
	Path string
	Data string
}

var Queue_Channel = make(chan QueueItem)
