package routes

import (
	"encoding/json"
	"net"
	"queue/internal/header"
	"queue/internal/service"
	"strings"
)

type QueueMessage struct {
	Message string `json:"message"`
}

func PostHandleSender(data string, conn net.Conn) {
	defer conn.Close()
	parts := strings.SplitN(data, "\r\n\r\n", 2)
	splitvalue := strings.Split(parts[0], " ")
	path := strings.TrimSpace(splitvalue[1])
	raw := parts[len(parts)-1]
	var jsonBody QueueMessage
	if err := json.Unmarshal([]byte(strings.Trim(raw, "\x00 \n\r\t")), &jsonBody); err != nil {
		jsonObj, _ := json.Marshal(map[string]string{
			"message": "Invalid JSON body",
		})
		println("Error unmarshalling JSON:", err)
		conn.Write([]byte(header.GetResponse(400, string(jsonObj))))
		return
	}
	if _, exists := service.Queue_Map[path]; !exists {
		jsonObj, _ := json.Marshal(map[string]string{
			"message": "Queue not found",
		})
		conn.Write([]byte(header.GetResponse(404, string(jsonObj))))
		return
	}
	message := jsonBody.Message
	if message == "" {
		jsonObj, _ := json.Marshal(map[string]string{
			"message": "Invalid message type",
		})
		conn.Write([]byte(header.GetResponse(400, string(jsonObj))))
		return
	}
	service.Queue_Map[path].Queue.Enqueue(
		service.ProcessItem{
			Value:       message,
			Retry:       0,
			IsCompleted: false,
			IsFailed:    false,
		},
	)

}
