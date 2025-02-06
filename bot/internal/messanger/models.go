package messanger

import (
	"bot/internal/models"
	"context"
)

type Storage interface {
	GetUserBySupportTopicID(topicID int64) (models.User, error)
	SetUserFsmState(userTgID int64, state string) error
	UpdateWithdrawalStatus(ctx context.Context, userID int64, status string, by int64, curStatus string) error
	GetUserByTgId(tgId int64) (*models.User, error)
	GetPicture(fileID string) ([]byte, error)
	GetSupportTopicIDByUserID(userID int64) (int64, error)
}

type ButtonWithCallback struct {
	Text         string
	CallbackData string
}
