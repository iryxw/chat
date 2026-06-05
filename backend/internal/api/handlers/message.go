package handlers

import (
    "database/sql"
    "encoding/json"
    "net/http"
    "strconv"
)

type MessageHandler struct {
    db *sql.DB
}

func NewMessageHandler(db *sql.DB) *MessageHandler {
    return &MessageHandler{db: db}
}

func (h *MessageHandler) GetMessages(w http.ResponseWriter, r *http.Request) {
    roomIDStr := r.URL.Query().Get("room_id")
    if roomIDStr == "" {
        http.Error(w, "room_id required", http.StatusBadRequest)
        return
    }
    roomID, err := strconv.Atoi(roomIDStr)
    if err != nil {
        http.Error(w, "invalid room_id", http.StatusBadRequest)
        return
    }

    limit := 50
    limitStr := r.URL.Query().Get("limit")
    if limitStr != "" {
        if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 200 {
            limit = l
        }
    }

    // ИСПРАВЛЕНО: JOIN с таблицей users, чтобы получить username
    rows, err := h.db.Query(`
        SELECT m.id, m.user_id, u.username, m.content, m.type, m.created_at
        FROM messages m
        JOIN users u ON m.user_id = u.id
        WHERE m.room_id = $1
        ORDER BY m.created_at DESC
        LIMIT $2
    `, roomID, limit)
    if err != nil {
        http.Error(w, "failed to fetch messages", http.StatusInternalServerError)
        return
    }
    defer rows.Close()

    type HistoryMessage struct {
        ID        int    `json:"id"`
        UserID    int    `json:"user_id"`
        Username  string `json:"username"`
        Content   string `json:"content"`
        Type      string `json:"type"`
        CreatedAt string `json:"created_at"`
    }

    var messages []HistoryMessage
    for rows.Next() {
        var m HistoryMessage
        err := rows.Scan(&m.ID, &m.UserID, &m.Username, &m.Content, &m.Type, &m.CreatedAt)
        if err != nil {
            continue
        }
        messages = append(messages, m)
    }

    // Возвращаем в порядке возрастания времени (от старых к новым)
    for i, j := 0, len(messages)-1; i < j; i, j = i+1, j-1 {
        messages[i], messages[j] = messages[j], messages[i]
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(messages)
}