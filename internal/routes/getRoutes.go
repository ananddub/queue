package routes

import (
	"net"
	"queue/internal/service"
	"strings"
)

func GetHandleSender(data string, conn net.Conn) {
	defer func() {
		conn.Close()
	}()
	headers := "HTTP/1.1 200 OK\r\n" +
		"Content-Type: text/event-stream\r\n" +
		"Cache-Control: no-cache\r\n" +
		"Connection: keep-alive\r\n" +
		"Access-Control-Allow-Origin: *\r\n" +
		"\r\n"

	conn.Write([]byte(headers))
	parts := strings.SplitN(data, "\r\n\r\n", 2)
	splitvalue := strings.Split(parts[0], " ")
	path := strings.TrimSpace(splitvalue[1])
	channel := make(chan service.ChannelType)
	closeChannel := service.AddQueueListen(
		path,
		service.ChannelQueue{
			Path:    path,
			Channel: channel,
		},
	)
	go func() {
		buf := make([]byte, 1)
		for {
			_, err := conn.Read(buf)
			if err != nil {
				value := service.ChannelType{
					IsClosed: true,
				}
				channel <- value
				closeChannel <- value
				return
			}
		}
	}()
	for msg := range channel {
		if msg.IsClosed {
			return
		}
		conn.Write([]byte("data: " + msg.Msg + "\n"))
	}

}
