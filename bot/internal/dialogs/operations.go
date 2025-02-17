package dialogs

import (
	"bot/internal/apperror"
	"bot/internal/callbacker"
	"bot/internal/fsm"
	"bot/internal/messanger"
	"bot/internal/models"
	"bytes"
	"context"
	_ "embed"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"text/template"
	"time"
)

//go:embed templates/es/userInfo.gtpl
var userInfoTemplate string

const (
	welcomeState                   = "operations.welcome"
	withdrawalRequest              = "operations.WithdrawalRequest"
	withdrawalChoosePhoneNumber    = "operations.WithdrawalChosePhoneNumber"
	withdrawalConfirmation         = "operations.WithdrawalConfirmation"
	withdrawalConfirmed            = "operations.WithdrawalConfirmed"
	withdrawalWaitForConfirmation  = "operations.WaitForConfirmation"
	withdrawalReturn               = "operations.WithdrawalReturn"
	withdrawalSendReturnScreenShot = "operations.SendReturnScreenShot"
	withdrawalReturnConfirmation   = "operations.WaitReturnConfirmation"
	withdrawalReturnRefundApproved = "operations.WithdrawalReturnApproved"
	withdrawalReturnRefundDeclined = "operations.WithdrawalReturnDeclined"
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
			balance, err := od.db.GetSetBalance(context.Background(), user.ID, 70, 150)
			if err != nil {
				return fsm.Message{
					Text: []string{"Error getting balance", err.Error()},
				}
			}
			withdrawals, err := od.db.GetWithdrawalsByUserIDLast(context.Background(), user.ID)
			if err != nil && !errors.Is(err, apperror.NotFound) {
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
			withdrawalsStat, err := od.db.GetWithdrawalsStatByUserIDAndStatus(context.Background(), user.ID, []string{"refund", "done"})
			if err != nil {
				return fsm.Message{
					Text: []string{"s", err.Error()},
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
				FullName:          user.FullName,
				PhoneNumber:       user.PhoneNumber,
				Profession:        user.Profession,
				Balance:           balance,
				WithdrawalFee:     withdrawalFee,
				Debt:              debt,
				AdditionalMessage: "",
			})
			str1 := str.String()

			Buttons := [][]string{}
			choseTheOption := `Please choose an option:`

			if lang == "es" {
				choseTheOption = `Por favor, elige una opción:`
				Buttons = append(Buttons, []string{"📝 ¿Cómo funciona el servicio?", "ℹ️ Obtener información actual"})
				Buttons = append(Buttons, []string{"✉️ Contactar soporte"})

				if withdrawalsStat.Done == 0 && withdrawalsStat.Pending == 0 {
					Buttons = append(Buttons, []string{fmt.Sprintf("💸 Retirar fondos %d PEN", balance)})
				} else if withdrawalsStat.Done > 0 {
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
				msgr.SendMessageToUser(user.TgID, []string{"Escribe tu mensaje"}, [][]string{{"🔙 Volver"}})
				return supportChatState, nil
			}
			if strings.Contains(pushedButton, "Retirar fondos") {
				withdrawalsStat, _ := od.db.GetWithdrawalsStatByUserIDAndStatus(context.Background(), user.ID, []string{"refund, done"})
				if withdrawalsStat.Done == 0 && withdrawalsStat.Pending == 0 {
					return withdrawalRequest, nil
				}
			}
			if strings.Contains(pushedButton, "Devolver fondos") {
				withdrawalsStat, _ := od.db.GetWithdrawalsStatByUserIDAndStatus(context.Background(), user.ID, []string{"done"})
				if withdrawalsStat.Done > 0 {
					return withdrawalReturn, nil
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
				value, err := od.db.GetSetBalance(context.Background(), user.ID, 70, 150)
				if err != nil {
					return withdrawalRequest, err
				}
				err = od.db.CreateWithdrawals(context.Background(), user.ID, value, eWallet)
				if err != nil {
					if errors.Is(err, apperror.ErrWithdrawalAlreadyExists) {
						if lang == "es" {

							return withdrawalChoosePhoneNumber, nil
						}
						return withdrawalChoosePhoneNumber, nil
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
				msgr.SendMessageToUser(user.TgID, []string{err.Error()}, nil)
				return withdrawalRequest, nil
			}
			phoneNumber := pushedButton
			err = od.db.UpdateWithdrawalPhone(context.Background(), user.ID, phoneNumber)
			if err != nil {
				return withdrawalChoosePhoneNumber, err
			}

			return withdrawalConfirmation, nil
		})

	od.AddState(withdrawalConfirmation,
		func(user *models.User, msgr fsm.Messenger) fsm.Message {
			w, err := od.db.GetWithdrawalsByUserIDAndStatus(context.Background(), user.ID, []string{"pending"})
			if err != nil {
				if errors.Is(err, apperror.NotFound) {
					return fsm.Message{
						Text: []string{"Error getting withdrawal", err.Error()},
					}
				}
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
					fmt.Sprintf("*Cantidad PEN*: %d", w.Value),
				}
				buttonList = append(buttonList, []string{"✅ ENVIAR SOLICITUD", "🔙 Volver"})
			} else {
				text = []string{
					"Your withdrawal request is being processed.",
					fmt.Sprintf("*Phone number for withdrawal*: %s", w.PhoneNumber),
					fmt.Sprintf("*Payment system*: %s:", w.EWallet),
					fmt.Sprintf("*Amount PEN*: %d ", w.Value),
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
				w, err := od.db.GetWithdrawalsByUserIDLast(context.Background(), user.ID)
				if err != nil {
					return withdrawalChoosePhoneNumber, err
				}

				if lang == "es" {
					text := []string{}
					text = append(text, `💸 Nuevo retiro solicitado`)
					text = append(text, fmt.Sprintf(`👤 Usuario: %s (@%s | ID: %d)`, user.FullName, user.Username, user.TgID))
					text = append(text, fmt.Sprintf(`💰 Cantidad: %d PEN`, w.Value))
					text = append(text, `📝 Detalles de pago:`)
					text = append(text, w.PhoneNumber+` | `+w.EWallet)
					msgr.SendMessageToSupport(user.ID, text, []messanger.ButtonWithCallback{
						{Text: "✅ Aprobar", CallbackData: callbacker.BuildCallbacker(callbacker.Withdrawal, callbacker.OK)},
						{Text: "❌ Rechazar", CallbackData: callbacker.BuildCallbacker(callbacker.Withdrawal, callbacker.Decline)},
					})

					msgr.SendMessageToUser(user.TgID, []string{"Su solicitud de retiro ha sido enviada"}, nil)

				}
				return withdrawalWaitForConfirmation, nil
			}

			return withdrawalConfirmed, nil
		})

	od.AddState(withdrawalWaitForConfirmation,
		func(user *models.User, msgr fsm.Messenger) fsm.Message {
			return fsm.Message{
				Text:       []string{"Su solicitud de retiro está siendo procesada"},
				ButtonList: [][]string{},
			}

		},
		func(user *models.User, msgr fsm.Messenger, pushedButton string) (string, error) {
			msgr.SendMessageToSupport(user.ID, []string{pushedButton}, nil)
			return withdrawalWaitForConfirmation, nil
		})
	od.AddState(withdrawalConfirmed,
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
					fmt.Sprintf("*Cantidad PEN*: %d", w.Value),
					fmt.Sprintf("*Creado en*: %s", w.CreatedAt.Format(`2006-01-02 15:04:05`)),
				}
				buttonList = append(buttonList, []string{"Cancelar"})
			} else {
				text = []string{
					"Your withdrawal request is being processed.",
					fmt.Sprintf("*Phone number for withdrawal*: %s", w.PhoneNumber),
					fmt.Sprintf("*Payment system*: %s:", w.EWallet),
					fmt.Sprintf("*Amount PEN*: %d ", w.Value),
					fmt.Sprintf("*Created at*: %s", w.CreatedAt.Format(`2006-01-02 15:04:05`)),
				}
				buttonList = append(buttonList, []string{"Cancel"})
			}

			return fsm.Message{
				Text:       text,
				ButtonList: buttonList,
			}
		},
		func(u *models.User, m fsm.Messenger, s string) (string, error) {
			if strings.Contains(s, "Cancelar") || strings.Contains(s, "Cancel") {
				err := od.db.UpdateWithdrawalStatus(context.Background(), u.ID, "canceled", u.ID, "pending")
				if err != nil {
					return welcomeState, err
				}
				return welcomeState, nil
			}
			return withdrawalConfirmation, nil
		},
	)

	od.AddState(withdrawalReturn,
		func(user *models.User, msgr fsm.Messenger) fsm.Message {
			w, err := od.db.GetWithdrawalsByUserIDAndStatus(context.Background(), user.ID, []string{"done"})
			if err != nil || w == nil {
				log.Println(err)
			}
			text := []string{
				"Recibiste fondos:",
				fmt.Sprintf("*Número de teléfono para salida*: %s", w.PhoneNumber),
				fmt.Sprintf("*Sistema de pago*: %s:", w.EWallet),
				fmt.Sprintf("*Cantidad PEN*: %d", w.Value),
				fmt.Sprintf("*Creado en*: %s", w.CreatedAt.Format(`2006-01-02 15:04:05`)),
			}
			return fsm.Message{
				Text: text,
				ButtonList: [][]string{
					{"✅ Devolver fondos", "✉️ Contactar soporte"},
				},
			}
		},
		func(user *models.User, msgr fsm.Messenger, pushedButton string) (string, error) {
			if strings.Contains(pushedButton, "Return funds") || strings.Contains(pushedButton, "Devolver fondos") {
				return withdrawalSendReturnScreenShot, nil
			}
			if strings.Contains(pushedButton, "Contact support") || strings.Contains(pushedButton, "✉️ Contactar soporte") {
				msgr.SendMessageToUser(user.TgID, []string{"Escribe tu mensaje"}, [][]string{{"🔙 Volver"}})
				return supportChatState, nil
			}
			return withdrawalReturn, nil
		})

	od.AddState(withdrawalSendReturnScreenShot,
		func(user *models.User, msgr fsm.Messenger) fsm.Message {

			buttonList := [][]string{}
			text := []string{"Envíe una captura de pantalla de la devolución de fondos."}
			buttonList = append(buttonList, []string{"🔙 Volver"})

			return fsm.Message{
				Text:       text,
				ButtonList: buttonList,
			}
		},
		func(user *models.User, msgr fsm.Messenger, pushedButton string) (string, error) {
			if pushedButton == "🔙 Back" || pushedButton == "🔙 Volver" {
				return welcomeState, nil
			}
			return withdrawalReturn, nil
		})
	od.SetPhotoCallback(withdrawalSendReturnScreenShot, func(user *models.User, msgr fsm.Messenger, fileLink string) (string, error) {
		filePath, err := msgr.GetPictureLink(fileLink)
		if err != nil {
			log.Println(err)
			return withdrawalSendReturnScreenShot, nil
		}
		data, err := msgr.DownLoadPictureUserFile(filePath)
		if err != nil {
			log.Println(err)
			return withdrawalSendReturnScreenShot, nil
		}
		err = od.db.SaveRefundScreenshot(user.ID, fileLink, data)
		if err != nil {
			log.Println(err)
			return withdrawalSendReturnScreenShot, nil
		}
		data, err = od.db.GetLastRefundScreenshot(user.ID)
		if err != nil {
			log.Println(err)
			return withdrawalSendReturnScreenShot, nil
		}
		w, err := od.db.GetWithdrawalsByUserIDAndStatus(context.Background(), user.ID, []string{"done"})
		if err != nil {
			log.Println(err)
			return withdrawalSendReturnScreenShot, nil
		}
		msgr.SendMessageToSupport(user.ID, []string{
			"Solicitud de reembolso",
			fmt.Sprintf("Fecha de contratación de la deuda %s", w.UpdatedAt.Format("2006-01-02 15:04:05")),
			fmt.Sprintf("Cantidad PEN: %d", w.Value),
			fmt.Sprintf("Número de teléfono para salida: %s", w.PhoneNumber),
			fmt.Sprintf("Sistema de pago: %s", w.EWallet),
			"Captura de pantalla de la devolución de fondos",
		}, []messanger.ButtonWithCallback{
			{Text: "✅ Aprobar", CallbackData: callbacker.BuildCallbacker(callbacker.Refund, callbacker.OK)},
			{Text: "❌ Rechazar", CallbackData: callbacker.BuildCallbacker(callbacker.Refund, callbacker.Decline)},
		}, messanger.WithFilePath(filePath))
		return withdrawalReturnConfirmation, nil
	})

	od.AddState(withdrawalReturnConfirmation,
		func(user *models.User, msgr fsm.Messenger) fsm.Message {

			return fsm.Message{
				Text: []string{"Su devolución está siendo procesada"},
				ButtonList: [][]string{
					{"🔙 Volver"},
				},
			}

		},
		func(user *models.User, msgr fsm.Messenger, pushedButton string) (string, error) {
			msgr.SendMessageToSupport(user.ID, []string{pushedButton}, nil)
			return withdrawalReturnConfirmation, nil
		},
	)

	od.AddState(withdrawalReturnRefundApproved,
		func(user *models.User, msgr fsm.Messenger) fsm.Message {
			if lang == "es" {
				return fsm.Message{
					Text: []string{"Su devolución ha sido aprobada"},
					ButtonList: [][]string{
						{"🔙 Volver"},
					},
				}
			}
			return fsm.Message{
				Text: []string{"Your return has been approved"},
				ButtonList: [][]string{
					{"🔙 Back"},
				},
			}
		},
		func(user *models.User, msgr fsm.Messenger, pushedButton string) (string, error) {
			return welcomeState, nil
		})

	od.AddState(withdrawalReturnRefundDeclined,
		func(user *models.User, msgr fsm.Messenger) fsm.Message {
			if lang == "es" {
				return fsm.Message{
					Text: []string{"Su devolución ha sido rechazada"},
					ButtonList: [][]string{
						{"🔙 Volver"},
					},
				}
			}
			return fsm.Message{
				Text: []string{"Your return has been rejected"},
				ButtonList: [][]string{
					{"🔙 Back"},
				},
			}
		},
		func(user *models.User, msgr fsm.Messenger, pushedButton string) (string, error) {
			return withdrawalReturn, nil
		})
}

func findAndVerifyPhoneNumber(text string) error {
	idx := strings.Index(text, "+")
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
