package dialogs

import (
	"bot/internal/fsm"
	"bot/internal/models"
)

type FsmInterface interface {
	SetInitState(stateKey string) error
	AddState(stateKey string, text []string, buttons []string, callbackText func(*models.User, string) (string, error))
	Process(user *models.User, state string, event fsm.Event) (*fsm.ProcessResult, error)
}

type Db interface {
	CreateUser(user *models.User) (*models.User, error)
	UpdateUser(user *models.User) error
	DeleteUser(tgId int64) error
	SetUserFsmState(userTgID int64, state string) error
	GetUserFsmState(userTgID int64) (string, error)
	UploadDriverLicense(userID string, pic []byte) error
	UploadIncomeScreenshot(userID string, company string, pic []byte) error
}
