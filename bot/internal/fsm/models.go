package fsm

import "bot/internal/messanger"

type Messenger interface {
	SendMessageToUser(userID int64, text []string, buttonsList [][]string, fun ...messanger.WithFunc) error
	SendMessageToSupport(threadID int64, text []string, buttonsList []messanger.ButtonWithCallback, fun ...messanger.WithFunc) error
	CreateForumTopic(userName string, chatID int64) (int64, error)
	GetPictureLink(fileID string) (string, error)
	DownLoadPictureUserFile(fileID string) ([]byte, error)
}
