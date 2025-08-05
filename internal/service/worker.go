package service

type ChannelType struct {
	Msg      string
	IsClosed bool
}

type ChannelQueue struct {
	Path    string
	Channel chan ChannelType
}

type QueueListen struct {
	Queue  Queue
	Listen []ChannelQueue
}

var Queue_Map = make(map[string]QueueListen)

func AddQueueListen(name string, ch ChannelQueue) chan ChannelType {
	if _, exists := Queue_Map[name]; !exists {
		Queue_Map[name] = QueueListen{
			Queue:  NewQueue(),
			Listen: []ChannelQueue{},
		}
	}
	ql := Queue_Map[name]
	ql.Listen = append(ql.Listen, ch)
	index := len(ql.Listen) - 1
	Queue_Map[name] = ql
	channel := make(chan ChannelType)
	go RemoveQueueListen(&ql.Listen, channel, index)
	return channel

}

func RemoveQueueListen(listen *[]ChannelQueue, channel chan ChannelType, index int) {
	for ch := range channel {
		if ch.IsClosed {
			*listen = append((*listen)[:index], (*listen)[index+1:]...)
			return
		}
	}
}
func GetQueueListen(name string) (QueueListen, bool) {
	ql, exists := Queue_Map[name]
	return ql, exists
}
