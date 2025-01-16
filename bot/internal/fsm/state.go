package fsm

import "bot/internal/models"

type ProcessResult struct {
	Message
	NextState string
}
type StateStruct struct {
	GetMessage   func(user *models.User, msgr Messenger) Message
	CallbackText func(user *models.User, msgr Messenger, pushedButton string) (string, error)
	CallbackPic  func(user *models.User, msgr Messenger, pushedButton string) (string, error)
}

type Message struct {
	Text       []string
	ButtonList [][]string
}

func (m *Message) GetText() []string {
	return m.Text
}

func (m *Message) GetButtonList() [][]string {
	return m.ButtonList
}
