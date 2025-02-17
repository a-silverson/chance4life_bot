package dialogs

import (
	"bot/internal/fsm"
	"bot/internal/messanger"
	"bot/internal/models"
	"fmt"
	"log"
	"strings"
)

type supportDialog struct {
	db Db
	// userInfoTemplate *template.Template
	FsmInterface
}

const supportChatState = "support.supportChat"

func NewSupportDialog(db Db) *supportDialog {
	s := &supportDialog{
		db:           db,
		FsmInterface: fsm.NewFSM(),
	}
	s.initSupportDialog(db)
	return s
}

func (s supportDialog) initSupportDialog(db Db) (*supportDialog, error) {
	s.AddState(supportChatState,
		func(user *models.User, msgr fsm.Messenger) fsm.Message {
			return fsm.Message{
				// Text: []string{`Espera una respuesta...`},
				ButtonList: [][]string{
					{"🔙 Volver"}},
			}
		},
		func(user *models.User, msgr fsm.Messenger, pushedButton string) (string, error) {
			if strings.Contains(pushedButton, "Volver") {
				state, err := db.GetUserFsmPrevState(user.TgID)
				if err != nil {
					log.Println(err.Error())
					return supportChatState, nil
				}
				return state, nil
			}

			msgr.SendMessageToSupport(user.ID, []string{pushedButton}, nil)
			buttons := [][]string{
				{"🔙 Volver"},
			}
			msgr.SendMessageToUser(user.ID, []string{}, buttons)
			return "", nil
		},
	)
	s.SetPhotoCallback(supportChatState, func(user *models.User, msgr fsm.Messenger, fileID string) (string, error) {
		filePath, err := msgr.GetPictureLink(fileID)
		if err != nil {
			log.Println(err.Error())
			return supportChatState, nil
		}
		msgr.SendMessageToSupport(user.ID, nil, nil, messanger.WithFilePath(filePath))
		buttons := [][]string{
			{"🔙 Volver"},
		}
		msgr.SendMessageToUser(user.ID, []string{}, buttons)
		return supportChatState, nil
	})
	s.SetDocCallback(supportChatState, func(user *models.User, msgr fsm.Messenger, docID string) (string, error) {
		filePath, err := msgr.GetPictureLink(docID)
		if err != nil {
			log.Println(err.Error())
			return supportChatState, nil
		}
		fmt.Println(filePath)
		buttons := [][]string{
			{"🔙 Volver"},
		}
		msgr.SendMessageToUser(user.ID, []string{}, buttons)
		return supportChatState, nil
	})
	return &s, nil
}
