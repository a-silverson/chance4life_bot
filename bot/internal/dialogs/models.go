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
}

//go:generate mockgen -destination=mock_db.go -package=dialogs -source=models.go Db
type Db interface {
	CreateUser(user *models.User) (*models.User, error)
	UpdateUser(user *models.User) error
	DeleteUser(tgId int64) error
	SetUserFsmState(userTgID int64, state string) error
	GetUserFsmState(userTgID int64) (string, error)
	UploadDriverLicense(userID string, pic []byte) error
	UploadIncomeScreenshot(userID string, company string, pic []byte) error

	GetSetBalance(ctx context.Context, userID string, defaultBalance int) (int, error)
	GetWithdrawalsByUserIDLast(ctx context.Context, userID string) (*models.Withdrawal, error)
	GetWithdrawalsByUserIDAndStatus(ctx context.Context, userID string, status []string) (*models.Withdrawal, error)
	GetWithdrawalsStatByUserIDAndStatus(ctx context.Context, userID string, status []string) (*models.WithdrawalStatusStat, error)
	CreateWithdrawals(ctx context.Context, userID string, value int, eWallet string) error

	UpdateWithdrawalPhone(ctx context.Context, userID string, phoneNumber string) error

	GetOrCreateSupportTopic(userID string) (int64, error)
}
