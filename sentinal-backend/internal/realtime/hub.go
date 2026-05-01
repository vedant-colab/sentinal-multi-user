package realtime

import (
	"sentinal-backend/internal/repository"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/rs/zerolog/log"
)

type Client struct {
	Conn     *websocket.Conn
	Send     chan []byte
	Document string
}

type Hub struct {
	Rooms    map[string]map[*Client]bool
	Contents map[string]string
	Timers   map[string]*time.Timer
	Mu       sync.RWMutex
	History  map[string][]Operation
	Repo     *repository.DocumentRepository
}

func NewHub(repo *repository.DocumentRepository) *Hub {
	return &Hub{
		Rooms:    make(map[string]map[*Client]bool),
		Contents: make(map[string]string),
		Timers:   make(map[string]*time.Timer),
		History:  make(map[string][]Operation),
		Repo:     repo,
	}
}

func (h *Hub) EnsureLoaded(docID string) {
	h.Mu.Lock()
	defer h.Mu.Unlock()

	if _, ok := h.Contents[docID]; ok {
		return
	}

	_, _, content, err := h.Repo.GetDocument(docID)
	if err != nil {
		h.Contents[docID] = "" // default
		return
	}

	h.Contents[docID] = content
}

func (h *Hub) AddClient(docID string, client *Client) {
	h.Mu.Lock()
	defer h.Mu.Unlock()

	if h.Rooms[docID] == nil {
		h.Rooms[docID] = make(map[*Client]bool)
	}

	h.Rooms[docID][client] = true
}

func (h *Hub) RemoveClient(docID string, client *Client) {
	h.Mu.Lock()
	defer h.Mu.Unlock()

	delete(h.Rooms[docID], client)
	close(client.Send)
}

func (h *Hub) Broadcast(docID string, message []byte, sender *Client) {
	h.Mu.RLock()
	defer h.Mu.RUnlock()
	log.Info().Msg("BROADCAST: sending to clients")
	for client := range h.Rooms[docID] {
		if client == sender {
			continue
		}
		select {
		case client.Send <- message:
		default:
			close(client.Send)
			delete(h.Rooms[docID], client)
		}
	}
}

func (h *Hub) Persist(docID string) {
	h.Mu.RLock()
	content := h.Contents[docID]
	h.Mu.RUnlock()

	err := h.Repo.UpdateDocument(docID, content)
	if err != nil {
		// log error (don’t panic)
		log.Error().Msgf("Error in updating %v", err)
	}
}
