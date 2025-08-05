package routes

import (
	"encoding/json"
	"net"
	"queue/internal/header"
	"strings"
)

func HandleConnection(conn net.Conn) {
	buf := make([]byte, 1024)
	_, err := conn.Read(buf)
	if err != nil {
		body := map[string]interface{}{
			"message": "invalid format request",
		}
		jsonBody, _ := json.Marshal(body)
		conn.Write([]byte(header.GetResponse(400, string(jsonBody))))
		conn.Close()
		return
	}

	value := strings.Split(string(buf), "\r")
	println("Received request:", string(buf))
	if len(value) > 0 {
		splitvalue := strings.Split(value[0], " ")
		if len(splitvalue) < 2 {
			println("Invalid request")
			obj := map[string]string{
				"message": "Invalid request",
			}
			jsonObj, _ := json.Marshal(obj)
			conn.Write([]byte(header.GetResponse(404, string(jsonObj))))
			conn.Close()
			return
		}
		method := strings.TrimSpace(splitvalue[0])
		if method != "GET" && method != "POST" {
			println("Unsupported method:", method)
			obj := map[string]string{
				"message": "Unsupported method only GET and POST are allowed",
			}
			jsonObj, _ := json.Marshal(obj)
			conn.Write([]byte(header.GetResponse(405, string(jsonObj))))
			conn.Close()
			return
		}
		switch method {
		case "GET":
			go GetHandleSender(string(buf), conn)
			return
		case "POST":
			go PostHandleSender(string(buf), conn)
			return
		}
	}

	body := map[string]interface{}{
		"message": "invalid format request",
	}

	jsonBody, _ := json.Marshal(body)

	conn.Write([]byte(header.GetResponse(400, string(jsonBody))))
	conn.Close()

}
