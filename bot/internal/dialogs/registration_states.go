package dialogs

import (
	"bot/internal/fsm"
	"bot/internal/models"
	"strings"
)

var lang = "es"

func initMessage() func(user *models.User, msgr fsm.Messenger) fsm.Message {
	return func(user *models.User, msgr fsm.Messenger) fsm.Message {
		if lang == "es" {
			return fsm.Message{
				Text: []string{
					`¡Hola! 👋\n\n`,
					`¿Trabajas en taxis o entregas y quieres tener siempre un poco de dinero "en mano" 💰 para estar tranquilo? 😌 ¡Te ayudamos! `,
					`Nuestro servicio proporciona dinero cada día: simplemente confirma tu trabajo en la aplicación y obtén acceso a la suma que necesites.\n\n`,
					`¡Empieza ahora mismo — es fácil y conveniente! 🚀\n\n`,
					`Si tienes alguna pregunta, ¡el bot siempre está listo para ayudar! 🤖`,
				},
				ButtonList: [][]string{{"Comenzar registro", "🚀 ¿Cómo funciona el servicio?"}},
			}
		}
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
	if pushedButton == "Start registration" || pushedButton == "Comenzar registro" {
		return RegistrationState, nil
	} else if strings.Contains(pushedButton, "How does the service work?") || strings.Contains(pushedButton, "¿Cómo funciona el servicio?") {
		return howDoesItWorkState, nil
	}
	return InitState, nil
}
