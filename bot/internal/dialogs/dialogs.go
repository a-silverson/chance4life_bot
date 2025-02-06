package dialogs

import (
	"bot/internal/fsm"
	"bot/internal/models"
	"log"
)

type dialogs struct {
	current FsmInterface
	db      Db
}

func NewDialogs(db Db) (*dialogs, error) {

	main, err := initRegistrationDialog(db)
	if err != nil {
		return nil, err
	}
	main.SetInitState(InitState)
	op := NewOperationsDialog(db)
	info := NewHowDoesItWorks(db)
	support := NewSupportDialog(db)
	main.Merge(op.Get())
	main.Merge(info.Get())
	main.Merge(support.Get())

	return &dialogs{
		current: main,
		db:      db,
	}, nil
}

func (d *dialogs) Process(user *models.User, msgr fsm.Messenger, event fsm.Event) (*fsm.ProcessResult, error) {
	user, err := d.db.CreateUser(user)
	if err != nil {
		return nil, err
	}

	current, err := d.db.GetUserFsmState(user.TgID)
	if err != nil {
		log.Println(err.Error())
	}

	result, err := d.current.Process(user, msgr, current, event)
	if err != nil {
		return nil, err
	}
	err = d.db.SetUserFsmState(user.TgID, result.NextState)
	if err != nil {
		return nil, err
	}
	return result, nil
}
