package dialogs

import (
	"bot/internal/fsm"
	"bot/internal/models"
	"bytes"
	"context"
	_ "embed"
	"fmt"
	"strconv"
	"strings"
	"text/template"
	"time"
)

//go:embed templates/en/userInfo.gtpl
var userInfoTemplate string

const (
	welcomeState           = "operations.welcome"
	withdrawalRequest      = "operations.WithdrawalRequest"
	withdrawalConfirmation = "operations.WithdrawalConfirmation"
)

type UserInfo struct {
	FullName          string
	PhoneNumber       string
	Profession        string
	AggregatorList    string
	Balance           int
	Debt              int
	WithdrawalFee     int
	AdditionalMessage string
}
type operationsDialog struct {
	db               Db
	userInfoTemplate *template.Template
	FsmInterface
}

func NewOperationsDialog(db Db) *operationsDialog {
	main := fsm.NewFSM()

	od := &operationsDialog{
		db:               db,
		userInfoTemplate: template.Must(template.New("userInfo").Parse(userInfoTemplate)),
		FsmInterface:     main,
	}
	od.operations()
	return od
}

func (od *operationsDialog) operations() {
	od.AddState(welcomeState,
		func(user *models.User, msgr fsm.Messenger) fsm.Message {
			str := bytes.NewBuffer([]byte{})
			balance, err := od.db.GetSetBalance(context.Background(), user.ID, 20)
			if err != nil {
				return fsm.Message{
					Text: []string{"Error getting balance", err.Error()},
				}
			}
			withdrawals, err := od.db.GetWithdrawalsByUserID(context.Background(), user.ID)
			if err != nil {
				return fsm.Message{
					Text: []string{"Error getting withdrawals", err.Error()},
				}
			}
			withdrawalsMessage := ""
			if withdrawals != nil {
				if withdrawals.Status == "pending" {
					withdrawalsMessage = "*Your withdrawal request is under review.*\n You can write to support to find out its status."
				} else if withdrawals.Status == "rejected" {
					withdrawalsMessage = "*Your last withdrawal request was rejected.* Please contact support for the reason and try again."
				} else if withdrawals.Status == "done" {
					withdrawalsMessage = fmt.Sprintf("*You have an active withdrawal that you must return before* %s", withdrawals.CreatedAt.Format(time.DateOnly))
				} else if withdrawals.Status == "refund" {
					withdrawalsMessage = "*Your return has been received successfully!*\nThank you for using our service!\nWe look forward to hearing from you again."
				}
			}
			withdrawalsStat, err := od.db.GetWithdrawalsByUserIDandStatus(context.Background(), user.ID, []string{"refund, done"})
			if err != nil {
				return fsm.Message{
					Text: []string{"Error getting withdrawals", err.Error()},
				}
			}
			withdrawalFee := 15
			if withdrawalsStat.Refund == 0 {
				withdrawalFee = 0
			}
			debt := 0
			if withdrawalsStat.Done > 0 {
				debt = withdrawalsStat.Done + withdrawalFee
			}
			od.userInfoTemplate.Execute(str, UserInfo{
				FullName:    user.FullName,
				PhoneNumber: user.PhoneNumber,
				Profession:  user.Profession,
				// AggregatorList:    user.,
				Balance:           balance,
				WithdrawalFee:     withdrawalFee,
				Debt:              debt,
				AdditionalMessage: "",
			})
			str1 := str.String()
			choseTheOption := `Please choose an option:`

			Buttons := [][]string{{"📝 How the service works", "ℹ️ Get current information"},
				{"✉️ Contact support"}}
			if balance > 0 && withdrawalsStat.Done == 0 && withdrawalsStat.Pending == 0 {
				Buttons = append(Buttons, []string{fmt.Sprintf("💸 Retirar fondos %d PEN", balance)})
			}
			if withdrawalsStat.Done > 0 {
				Buttons = append(Buttons, []string{"💸 Return funds"})
			}
			return fsm.Message{
				Text:       []string{str1, withdrawalsMessage, choseTheOption},
				ButtonList: Buttons,
			}
		},
		func(user *models.User, msgr fsm.Messenger, pushedButton string) (string, error) {
			if strings.Contains(pushedButton, "How the service works") {
				return howDoesItWorkState, nil
			} else if strings.Contains(pushedButton, "Get current information") {
				return welcomeState, nil
			} else if strings.Contains(pushedButton, "✉️ Contact support") {
				return UploadUberIncome, nil
			}
			if strings.Contains(pushedButton, "Return funds") {
				withdrawalsStat, _ := od.db.GetWithdrawalsByUserIDandStatus(context.Background(), user.ID, []string{"refund, done"})
				if withdrawalsStat.Done > 0 {
					return withdrawalRequest, nil
				}
			}
			return welcomeState, nil
		})

	od.AddState(withdrawalRequest,
		func(user *models.User, msgr fsm.Messenger) fsm.Message {
			text := []string{"To withdraw funds, please provide *your e-wallet name (YAPE or PLIN)* and *the linked phone number* in a single message.\n\n",
				"For example:\n",
				"`YAPE\n",
				"+51999848455\n"}
			return fsm.Message{
				Text:       text,
				ButtonList: [][]string{{"🔙 Back"}},
			}
		},
		func(user *models.User, msgr fsm.Messenger, pushedButton string) (string, error) {
			if pushedButton == "🔙 Back" {
				return welcomeState, nil
			}

			if strings.Contains(strings.ToLower(pushedButton), "yape") || strings.Contains(strings.ToLower(pushedButton), "plin") {
				return withdrawalRequest, nil
			}
			err := findAndVerifyPhoneNumber(pushedButton)
			if err != nil {
				msgr.SendMessageToUser([]string{err.Error()}, nil)
				return withdrawalRequest, nil
			}
			return withdrawalConfirmation, nil
		})
}

func findAndVerifyPhoneNumber(text string) error {
	idx := strings.Index(text, "+51")
	if idx == -1 {
		return fmt.Errorf("phone number has to start with +51")
	}
	phoneNumber := text[idx:]
	if len(text[idx:]) < 12 {
		return fmt.Errorf("phone number has to be 12 characters long")
	}
	for i := 0; i < 12; i++ {
		if _, err := strconv.Atoi(string(phoneNumber[i])); err != nil {
			return fmt.Errorf("phone number has to be a number")
		}
	}
	return nil
}
