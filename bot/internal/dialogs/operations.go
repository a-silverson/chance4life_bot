package dialogs

import (
	"bot/internal/apperror"
	"bot/internal/fsm"
	"bot/internal/messanger"
	"bot/internal/models"
	"bytes"
	"context"
	_ "embed"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"text/template"
	"time"
)

//go:embed templates/es/userInfo.gtpl
var userInfoTemplate string

const (
	welcomeState                = "operations.welcome"
	withdrawalRequest           = "operations.WithdrawalRequest"
	withdrawalChoosePhoneNumber = "operations.WithdrawalChosePhoneNumber"
	withdrawalConfirmation      = "operations.WithdrawalConfirmation"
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
			balance, err := od.db.GetSetBalance(context.Background(), user.ID, 70)
			if err != nil {
				return fsm.Message{
					Text: []string{"Error getting balance", err.Error()},
				}
			}
			withdrawals, err := od.db.GetWithdrawalsByUserIDLast(context.Background(), user.ID)
			if err != nil {
				return fsm.Message{
					Text: []string{"Error getting withdrawals", err.Error()},
				}
			}
			withdrawalsMessage := ""
			if withdrawals != nil {
				if withdrawals.Status == "pending" {
					if lang == "es" {
						withdrawalsMessage = "*Su solicitud de retiro está en revisión.*\n Puede escribir a soporte para conocer su estado."
					} else {
						withdrawalsMessage = "*Your withdrawal request is under review.*\n You can write to support to find out its status."
					}
				} else if withdrawals.Status == "rejected" {
					if lang == "es" {
						withdrawalsMessage = "*Su última solicitud de retiro fue rechazada.*\n Por favor, contacte a soporte para conocer el motivo e intentar nuevamente."
					} else {
						withdrawalsMessage = "*Your last withdrawal request was rejected.* Please contact support for the reason and try again."
					}
				} else if withdrawals.Status == "done" {
					if lang == "es" {
						withdrawalsMessage = "*Su solicitud de retiro ha sido completada exitosamente!*\n Gracias por usar nuestro servicio!\n Esperamos volver a escuchar de usted."
					} else {
						withdrawalsMessage = fmt.Sprintf("*You have an active withdrawal that you must return before* %s", withdrawals.CreatedAt.Format(time.DateOnly))
					}
				} else if withdrawals.Status == "refund" {
					if lang == "es" {
						withdrawalsMessage = "*Su devolución ha sido recibida exitosamente!*\n Gracias por usar nuestro servicio!\n Esperamos volver a escuchar de usted."
					} else {
						withdrawalsMessage = "*Your return has been received successfully!*\nThank you for using our service!\nWe look forward to hearing from you again."
					}
				}
			}
			withdrawalsStat, err := od.db.GetWithdrawalsStatByUserIDAndStatus(context.Background(), user.ID, []string{"refund, done"})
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

			Buttons := [][]string{}
			if balance > 0 && withdrawalsStat.Done == 0 && withdrawalsStat.Pending == 0 {
				Buttons = append(Buttons, []string{fmt.Sprintf("💸 Retirar fondos %d PEN", balance)})
			}
			if withdrawalsStat.Done > 0 {
				Buttons = append(Buttons, []string{"💸 Return funds"})
			}

			choseTheOption := `Please choose an option:`
			Buttons = [][]string{{"📝 How the service works", "ℹ️ Get current information"},
				{"✉️ Contact support"}}

			if lang == "es" {
				choseTheOption = `Por favor, elige una opción:`
				Buttons = [][]string{{"📝 ¿Cómo funciona el servicio?", "ℹ️ Obtener información actual"},
					{"✉️ Contactar soporte"}}

				if balance > 0 && withdrawalsStat.Done == 0 && withdrawalsStat.Pending == 0 {
					Buttons = append(Buttons, []string{fmt.Sprintf("💸 Retirar fondos %d PEN", balance)})
				}
				if withdrawalsStat.Done > 0 {
					Buttons = append(Buttons, []string{"💸 Devolver fondos"})
				}
			}

			return fsm.Message{
				Text:       []string{str1, withdrawalsMessage, choseTheOption},
				ButtonList: Buttons,
			}
		},
		func(user *models.User, msgr fsm.Messenger, pushedButton string) (string, error) {
			if strings.Contains(pushedButton, "How the service works") || strings.Contains(pushedButton, "¿Cómo funciona el servicio?") {
				return howDoesItWorkState, nil
			} else if strings.Contains(pushedButton, "Get current information") || strings.Contains(pushedButton, "ℹ️ Obtener información actual") {
				return welcomeState, nil
			} else if strings.Contains(pushedButton, "✉️ Contact support") || strings.Contains(pushedButton, "✉️ Contactar soporte") {
				return UploadUberIncome, nil
			}
			if strings.Contains(pushedButton, "Return funds") || strings.Contains(pushedButton, "Retirar fondos") {
				withdrawalsStat, _ := od.db.GetWithdrawalsStatByUserIDAndStatus(context.Background(), user.ID, []string{"refund, done"})
				if withdrawalsStat.Done == 0 && withdrawalsStat.Pending == 0 {
					return withdrawalRequest, nil
				}
			}
			return welcomeState, nil
		})

	od.AddState(withdrawalRequest,
		func(user *models.User, msgr fsm.Messenger) fsm.Message {

			text := []string{}
			buttonList := [][]string{{"🔙 Back"}}
			if lang == "es" {
				text = []string{"Seleccione billetera electrónica: (YAPE o PLIN):"}
				buttonList = [][]string{{"YAPE", "PLIN"}, {"🔙 Volver"}}

			} else {
				text = []string{"Select e-wallet: (YAPE or PLIN):"}
				buttonList = [][]string{{"YAPE", "PLIN"}, {"🔙 Back"}}
			}
			return fsm.Message{
				Text:       text,
				ButtonList: buttonList,
			}
		},
		func(user *models.User, msgr fsm.Messenger, pushedButton string) (string, error) {
			if pushedButton == "🔙 Back" || pushedButton == "🔙 Volver" {
				return welcomeState, nil
			}

			if strings.Contains(strings.ToLower(pushedButton), "yape") || strings.Contains(strings.ToLower(pushedButton), "plin") {
				eWallet := strings.ToLower(pushedButton)
				value, err := od.db.GetSetBalance(context.Background(), user.ID, 70)
				if err != nil {
					return withdrawalRequest, err
				}
				err = od.db.CreateWithdrawals(context.Background(), user.ID, value, eWallet)
				if err != nil {
					if errors.Is(err, apperror.ErrWithdrawalAlreadyExists) {
						if lang == "es" {
							return withdrawalRequest, fmt.Errorf("Ya tienes una solicitud de retiro activa")
						}
						return withdrawalRequest, fmt.Errorf("You already have an active withdrawal request")
					}
					return withdrawalRequest, nil
				}
				return withdrawalChoosePhoneNumber, nil
			}
			return withdrawalRequest, nil
		})

	od.AddState(withdrawalChoosePhoneNumber,
		func(user *models.User, msgr fsm.Messenger) fsm.Message {
			text := []string{}
			buttonList := [][]string{}
			if user.PhoneNumber != "" {
				buttonList = append(buttonList, []string{user.PhoneNumber})
			}

			if lang == "es" {
				text = []string{"Seleccione un número de teléfono o ingrese manualmente:"}
				buttonList = append(buttonList, []string{"🔙 Volver"})
			} else {
				text = []string{"Select a phone number or enter manually:"}
				buttonList = append(buttonList, []string{"🔙 Back"})
			}

			return fsm.Message{
				Text:       text,
				ButtonList: buttonList,
			}
		},
		func(user *models.User, msgr fsm.Messenger, pushedButton string) (string, error) {
			if pushedButton == "🔙 Back" || pushedButton == "🔙 Volver" {
				return welcomeState, nil
			}

			err := findAndVerifyPhoneNumber(pushedButton)
			if err != nil {
				msgr.SendMessageToUser([]string{err.Error()}, nil)
				return withdrawalRequest, nil
			}
			err = od.db.UpdateWithdrawalPhone(context.Background(), user.ID, pushedButton)
			if err != nil {
				return withdrawalChoosePhoneNumber, err
			}
			return withdrawalConfirmation, nil
		})

	od.AddState(withdrawalConfirmation,
		func(user *models.User, msgr fsm.Messenger) fsm.Message {
			w, err := od.db.GetWithdrawalsByUserIDAndStatus(context.Background(), user.ID, []string{"pending"})
			if err != nil || w == nil {
				return fsm.Message{
					Text: []string{"Error getting withdrawal", err.Error()},
				}
			}

			text := []string{}
			buttonList := [][]string{}

			if lang == "es" {
				text = []string{
					"Su solicitud de retiro está siendo procesada.",
					fmt.Sprintf("*Número de teléfono para salida*: %s", w.PhoneNumber),
					fmt.Sprintf("*Sistema de pago*: %s:", w.EWallet),
					fmt.Sprintf("*Cantidad PEN*: %d", w.Amount),
				}
				buttonList = append(buttonList, []string{"✅ ENVIAR SOLICITUD", "🔙 Volver"})
			} else {
				text = []string{
					"Your withdrawal request is being processed.",
					fmt.Sprintf("*Phone number for withdrawal*: %s", w.PhoneNumber),
					fmt.Sprintf("*Payment system*: %s:", w.EWallet),
					fmt.Sprintf("*Amount PEN*: %d ", w.Amount),
				}
				buttonList = append(buttonList, []string{"✅ SEND REQUEST", "🔙 Back"})
			}

			return fsm.Message{
				Text:       text,
				ButtonList: buttonList,
			}
		},
		func(user *models.User, msgr fsm.Messenger, pushedButton string) (string, error) {
			if pushedButton == "🔙 Back" || pushedButton == "🔙 Volver" {
				return welcomeState, nil
			}
			if strings.Contains(pushedButton, "SEND REQUEST") || strings.Contains(pushedButton, "ENVIAR SOLICITUD") {
				topic, err := od.db.GetOrCreateSupportTopic(user.ID)
				if err != nil {
					return withdrawalConfirmation, err
				}
				msgr.SendMessageToSupport(topic, []string{
					"Withdrawal request", fmt.Sprintf("User: %s", user.FullName), fmt.Sprintf("Phone number: %s", user.PhoneNumber), fmt.Sprintf("Amount: %d", user.Status)},
					[]messanger.ButtonWithCallback{{
						Text:         "Aprobar",
						CallbackData: "withdrawal-request:approve",
					}, {
						Text:         "Rechazar",
						CallbackData: "withdrawal-request:reject",
					}})
				return withdrawalConfirmation, nil
			}

			return withdrawalConfirmation, nil
		})
}

func findAndVerifyPhoneNumber(text string) error {
	idx := strings.Index(text, "+51")
	if idx == -1 {
		if lang == "es" {
			return fmt.Errorf("el número de teléfono tiene que empezar con +51")
		}
		return fmt.Errorf("phone number has to start with +51")
	}
	phoneNumber := text[idx:]
	if len(text[idx:]) < 12 {
		if lang == "es" {
			return fmt.Errorf("el número de teléfono tiene que tener 12 caracteres")
		}
		return fmt.Errorf("phone number has to be 12 characters long")
	}
	for i := 1; i < 12; i++ {
		if _, err := strconv.Atoi(string(phoneNumber[i])); err != nil {
			if lang == "es" {
				return fmt.Errorf("el número de teléfono tiene que ser un número")
			}
			return fmt.Errorf("phone number has to be a number")
		}
	}
	return nil
}
