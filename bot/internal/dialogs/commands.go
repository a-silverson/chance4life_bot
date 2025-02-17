package dialogs

import (
	"bot/internal/fsm"
	"bot/internal/models"
)

func (d *dialogs) Commands(user models.User, msgr fsm.Messenger, command string) (string, error) {
	if command == "/start" {
		return d.ProcessStart(user, msgr, command)
	}
	return "", nil
}

func (d *dialogs) ProcessStart(user models.User, msgr fsm.Messenger, command string) (string, error) {
	if user.Status == nil {
		return "", nil
	}
	if *user.Status == "REGISTERED" {
		return welcomeState, nil
	} else if *user.Status == "LEAD" {
		return RegistrationState, nil
	}
	return "", nil
}
