package dialogs

import (
	"bot/internal/fsm"
	"bot/internal/models"
)

const (
	howDoesItWorkState = "howDoesItWork"
)

type howDoesItWorks struct {
	db Db
	FsmInterface
}

func NewHowDoesItWorks(db Db) *howDoesItWorks {
	main := fsm.NewFSM()

	od := &howDoesItWorks{
		db:           db,
		FsmInterface: main,
	}
	od.howDoesItWork()
	return od
}

func (h *howDoesItWorks) howDoesItWork() {
	h.AddState(howDoesItWorkState,
		func(user *models.User, msgr fsm.Messenger) fsm.Message {
			ButtonList := [][]string{{"Start registration"}}
			status := "REGISTERED"
			if user.Status != nil && *user.Status == status {
				ButtonList = [][]string{{"Go to the main menu"}}
			}
			return fsm.Message{
				Text: []string{
					`🔑 *Enter your personal details:*`,
					`First, you need to provide us with your *full name* and *phone number* 📱`,
					` `,

					`🪪 *Upload a photo of your documents:*`,
					`We need a *photo of your driving license* to confirm that you are a driver`,
					` `,

					`🚕 *Choose your favorite aggregator:*`,
					`Select the *transportation platform* you work on the most, such as *InDriver*, *Yango* or *Uber*`,

					` `,

					`📈 *Confirm your earnings:*`,
					`Upload a *screenshot of your earnings in the app* to confirm that you work and generate income`,
				},

				ButtonList: ButtonList,
			}
		},
		func(user *models.User, msgr fsm.Messenger, pushedButton string) (string, error) {
			status := "REGISTERED"
			if user.Status != nil && *user.Status == status && pushedButton == "Go to the main menu" {
				return welcomeState, nil
			} else if pushedButton == "Start registration" {
				return RegistrationState, nil
			}
			return howDoesItWorkState, nil
		})
}
