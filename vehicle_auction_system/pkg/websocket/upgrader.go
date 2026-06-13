package websocket

import (
	"net/http"

	"github.com/gorilla/websocket"
)

func GetUpgrader() websocket.Upgrader {
	return websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		CheckOrigin: func(r *http.Request) bool {
			return true // In production, restrict origins
		},
	}
}
