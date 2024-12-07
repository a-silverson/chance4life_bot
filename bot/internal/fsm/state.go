package fsm

import "bot/internal/models"

type ProcessResult struct {
	StateStruct
	NextState string
}
type StateStruct struct {
	Text         []string
	ButtonList   []string
	CallbackText func(user *models.User, pushedButton string) (string, error)
	CallbackPic  func(user *models.User, pushedButton string) (string, error)
}

func (p *StateStruct) GetText() []string {
	return p.Text
}

func (p *StateStruct) GetButtonList() []string {
	return p.ButtonList
}
