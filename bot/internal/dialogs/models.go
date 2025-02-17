package dialogs

import (
	"bot/internal/fsm"
	"bot/internal/models"
	"context"
)

type FsmInterface interface {
	SetInitState(stateKey string) error
	AddState(string, func(*models.User, fsm.Messenger) fsm.Message, func(*models.User, fsm.Messenger, string) (string, error))
	Process(user *models.User, msgr fsm.Messenger, state string, event fsm.Event) (*fsm.ProcessResult, error)
	Get() map[string]fsm.StateStruct
	Merge(map[string]fsm.StateStruct)
	SetPhotoCallback(stateKey string, callbackPic func(user *models.User, msgr fsm.Messenger, fileLink string) (string, error)) error
	SetDocCallback(stateKey string, callbackPic func(user *models.User, msgr fsm.Messenger, fileLink string) (string, error)) error
}

//go:generate mockgen -destination=mock_db.go -package=dialogs -source=models.go Db
type Db interface {
	CreateUser(user *models.User) (*models.User, error)
	UpdateUser(user *models.User) error
	DeleteUser(tgId int64) error

	SetUserFsmState(userTgID int64, state string) error
	GetUserFsmState(userTgID int64) (string, error)
	GetUserFsmPrevState(userTgID int64) (string, error)

	UploadDriverLicense(userID int64, pic []byte) error
	UploadIncomeScreenshot(userID int64, company string, pic []byte) error

	GetSetBalance(ctx context.Context, userID int64, initBalance, permanentBalance int) (int, error)
	GetWithdrawalsByUserIDLast(ctx context.Context, userID int64) (*models.Withdrawal, error)
	GetWithdrawalsByUserIDAndStatus(ctx context.Context, userID int64, status []string) (*models.Withdrawal, error)
	GetWithdrawalsStatByUserIDAndStatus(ctx context.Context, userID int64, status []string) (*models.WithdrawalStatusStat, error)
	CreateWithdrawals(ctx context.Context, userID int64, value int, eWallet string) error
	UpdateWithdrawalStatus(ctx context.Context, userID int64, status string, by int64, curStatus string) error

	UpdateWithdrawalPhone(ctx context.Context, userID int64, phoneNumber string) error

	GetSupportTopicIDByUserID(userID int64) (int64, error)
	SetSupportTopicIDByUserID(userID int64, supportTopicID int64) error

	SaveRefundScreenshot(userID int64, path string, data []byte) error
	GetLastRefundScreenshot(userID int64) ([]byte, error)
}
