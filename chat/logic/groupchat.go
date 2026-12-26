package logic

import (
	"Shat/chat/client"
	"Shat/history"
	"Shat/logs"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

func (cs *ManageChat) GroupChat(text string, username string, saveChat bool, sendedFile *string) {

	client.ClientsMu.RLock()
	clientsCopy := make([]*client.Client, 0, len(client.Clients))
	for _, client := range client.Clients {
		if client != nil && client.Conn != nil {
			clientsCopy = append(clientsCopy, client)
		}
	}
	client.ClientsMu.RUnlock()

	if saveChat {
		history.ChatStoreMu.Lock()
		history.ChatHistory["Group"] = append(history.ChatHistory["Group"], history.ChatMessage{
			Type:     "group",
			FromIp:   cs.IP,
			Message:  text,
			RoomId:   "Group",
			UserName: username,
			FileB64:  *sendedFile,
		})
		history.ChatStoreMu.Unlock()
	}

	for _, client := range clientsCopy {
		outMsg := ChatMessage{
			Type:     "group",
			From:     cs.IP,
			To:       client.IP,
			Text:     text,
			RoomID:   "Group",
			UserName: username,
			FileB64:  *sendedFile,
		}

		err := client.Conn.WriteJSON(outMsg)
		if err != nil {
			fyne.Do(func() {
				logs.Logs.Add(widget.NewLabel("Failed to send group message: " + err.Error()))
			})
		}
	}
}
