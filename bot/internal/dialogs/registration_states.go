package dialogs

import (
	"bot/internal/fsm"
	"bot/internal/models"
	"strings"
)

func initMessage() func(user *models.User, msgr fsm.Messenger) fsm.Message {
	return func(user *models.User, msgr fsm.Messenger) fsm.Message {
		return fsm.Message{
			Text: []string{
				`*Hi*! 👋`,
				``,
				`Do you work in taxis or delivery and want to always have some money "on hand" 💰 for peace of mind? 😌 We've got you covered! `,
				`Our service provides money every day \- just confirm your work in the app and get access to the amount you need.`,
				` `,
				`Get started right now — it's easy and convenient! 🚀`,
				``,
				`If you have any questions, the bot is always ready to help!`},
			ButtonList: [][]string{{"Start registration", "🚀 How does the service work?"}},
		}
	}
}

func initCallback(user *models.User, msgr fsm.Messenger, pushedButton string) (string, error) {
	if pushedButton == "Start registration" {
		return RegistrationState, nil
	} else if strings.Contains(pushedButton, "How does the service work?") {
		return howDoesItWorkState, nil
	}
	return InitState, nil
}
