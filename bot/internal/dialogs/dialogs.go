package dialogs

import (
	"bot/internal/fsm"
	"bot/internal/models"
)

type dialogs struct {
	// fsmMap  map[string]FsmInterface
	current FsmInterface
	db      Db
}

func NewDialogs(db Db) (*dialogs, error) {

	main, err := initRegistrationDialog(db)
	if err != nil {
		return nil, err
	}
	howDoesItWork(main)
	operations(main)

	return &dialogs{
		current: main,
		db:      db,
	}, nil
}

func (d *dialogs) Process(user *models.User, event fsm.Event) (*fsm.StateStruct, error) {
	user, err := d.db.CreateUser(user)
	if err != nil {
		return nil, err
	}

	current, _ := d.db.GetUserFsmState(user.TgID)

	result, err := d.current.Process(user, current, event)
	if err != nil {
		return nil, err
	}
	err = d.db.SetUserFsmState(user.TgID, result.NextState)
	if err != nil {
		return nil, err
	}
	return &result.StateStruct, nil
}
