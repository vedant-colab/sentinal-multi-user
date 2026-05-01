package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sentinal-backend/internal/realtime"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/rs/zerolog/log"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func WebSocketHandler(hub *realtime.Hub) gin.HandlerFunc {
	return func(c *gin.Context) {
		docID := c.Param("id")

		conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			return
		}

		client := &realtime.Client{
			Conn:     conn,
			Send:     make(chan []byte),
			Document: docID,
		}
		hub.AddClient(docID, client)
		go readPump(hub, client)
		go writePump(client)
		hub.EnsureLoaded(docID)

		hub.Mu.RLock()
		initial := hub.Contents[docID]
		hub.Mu.RUnlock()

		fmt.Print(1)
		client.Send <- []byte(initial)
		fmt.Print(2)

	}
}

func readPump(hub *realtime.Hub, client *realtime.Client) {

	defer func() {
		hub.RemoveClient(client.Document, client)
		client.Conn.Close()
	}()
	log.Info().Msg("READPUMP STARTED")

	for {
		var op realtime.Operation
		_, message, err := client.Conn.ReadMessage()
		if err != nil {
			break
		}
		err = json.Unmarshal(message, &op)
		if err != nil {
			continue
		}
		log.Info().Msg("received message from client")

		docID := client.Document

		// 1) update in-memory content
		hub.Mu.Lock()

		history := hub.History[docID]
		op = realtime.Transform(op, history)

		current := hub.Contents[docID]
		updated := realtime.ApplyOperation(current, op)

		hub.Contents[docID] = updated

		hub.History[docID] = append(hub.History[docID], op)
		if len(hub.History[docID]) > 100 {
			hub.History[docID] = hub.History[docID][50:]
		}
		// 2) debounce save
		if timer, ok := hub.Timers[docID]; ok {
			timer.Stop()
		}

		hub.Timers[docID] = time.AfterFunc(1*time.Second, func() {
			hub.Persist(docID)
		})

		hub.Mu.Unlock()

		// 3) broadcast to others
		transformedMsg, _ := json.Marshal(op)
		hub.Broadcast(docID, transformedMsg, client)
	}
}
func writePump(client *realtime.Client) {
	for msg := range client.Send {
		err := client.Conn.WriteMessage(websocket.TextMessage, msg)
		if err != nil {
			break
		}
	}
}
