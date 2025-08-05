package header

import (
	"fmt"
	"time"
)

func GetResponse(code int, jsonBody string) string {

	now := time.Now().UTC().Format("Mon, 02 Jan 2006 15:04:05 GMT")
	return fmt.Sprintf(
		"HTTP/1.1 %d OK\r\n"+
			"Server: das/1.18.0 (das)\r\n"+
			"Date: %s\r\n"+
			"Content-Type: application/json; charset=utf-8\r\n"+
			"Content-Length: %d\r\n"+
			"Connection: keep-alive\r\n"+
			"X-Powered-By: Das\r\n"+
			"Access-Control-Allow-Origin: *\r\n"+
			"Access-Control-Allow-Credentials: true\r\n"+
			"RateLimit-Limit: 5000\r\n"+
			"RateLimit-Remaining: 4998\r\n"+
			"RateLimit-Reset: 609\r\n"+
			"\r\n"+
			"%s",
		code,
		now, len(jsonBody), jsonBody,
	)
}

func GetResponseWithSSE(code int, jsonBody string) string {
	now := time.Now().UTC().Format("Mon, 02 Jan 2006 15:04:05 GMT")
	return fmt.Sprintf(
		"HTTP/1.1 %d OK\r\n"+
			"Server: das/1.18.0 (das)\r\n"+
			"Date: %s\r\n"+
			"Content-Type: text/event-stream;\r\n"+
			"Cache-Control: no-cache\r\n"+
			"Connection: keep-alive\r\n"+
			"X-Powered-By: Das\r\n"+
			"Access-Control-Allow-Origin: *\r\n"+
			"Access-Control-Allow-Credentials: true\r\n"+
			"\r\n"+
			"%s",
		code,
		now, jsonBody,
	)
}
