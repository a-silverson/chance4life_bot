package fsm

import "bot/internal/messanger"

type Messenger interface {
	SendMessageToUser(text []string, buttonsList [][]string) error
	SendMessageToSupport(threadID int64, text []string, buttonsList []messanger.ButtonWithCallback) error
}
