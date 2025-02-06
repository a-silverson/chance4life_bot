package dialogs

import (
	"bot/internal/apperror"
	"bot/internal/fsm"
	"bot/internal/messanger"
	"bot/internal/models"
	_ "embed"
	"errors"
	"log"
	"strings"
)

const (
	InitState                       = "init"
	RegistrationState               = "registration.registration"
	TheNameIsToShortState           = "registration.the name is too short"
	GetPhoneState                   = "registration.get phone"
	GetProfessionState              = "registration.get profession"
	GetDriverLicenseState           = "registration.get driver license"
	IncomeVerificationState         = "registration.income verification"
	IncomeVerificationOrFinishState = "registration.income verification or finish"
	UploadIndriveIncome             = "registration.upload indrive income"
	UploadYangoIncome               = "registration.upload yango income"
	UploadUberIncome                = "registration.upload uber income"

	WrongProfessionState = "registration.wrong profession"
	WrongPhoneState      = "registration.wrong phone number"
	WrongDriverLicense   = "registration.wrong driver license"
)

//go:embed assets/paddington.png
var driverLicense []byte

func initRegistrationDialog(db Db) (FsmInterface, error) {
	fMain := fsm.NewFSM()
	fMain.AddState(InitState, initMessage(), initCallback)

	fMain.AddState(RegistrationState,
		func(user *models.User, msgr fsm.Messenger) fsm.Message {
			if lang == "es" {
				return fsm.Message{
					Text: []string{`😊 ¡Conozcámonos primero! Por favor, indica tu nombre completo, por ejemplo, Pedro Leone.`},
				}
			}
			return fsm.Message{
				Text: []string{`Let's get to know each other first! Please state your full name, for example, Pedro Leone.`},
			}
		},
		func(user *models.User, msgr fsm.Messenger, pushedButton string) (string, error) {
			if len(pushedButton) < 3 {
				return TheNameIsToShortState, nil
			}
			user.FullName = pushedButton
			err := db.UpdateUser(user)
			if err != nil {
				log.Printf("update user error: %v", err.Error())
				return RegistrationState, err
			}
			return GetPhoneState, nil
		})

	fMain.AddState(TheNameIsToShortState,
		func(user *models.User, msgr fsm.Messenger) fsm.Message {
			if lang == "es" {
				return fsm.Message{
					Text: []string{`¡Lamentablemente, el nombre es demasiado corto! Por favor, indica tu nombre completo, por ejemplo, Pedro Leone.`},
				}
			}
			return fsm.Message{
				Text: []string{`Unfortunately, the name is too short! Please enter your full name, for example, Pedro Leone.`},
			}
		},
		func(user *models.User, msgr fsm.Messenger, pushedButton string) (string, error) {
			if len(pushedButton) < 3 {
				return TheNameIsToShortState, nil
			}
			user.FullName = pushedButton
			db.UpdateUser(user)
			return GetPhoneState, nil
		})

	fMain.AddState(GetProfessionState,
		func(user *models.User, msgr fsm.Messenger) fsm.Message {
			if lang == "es" {
				return fsm.Message{
					Text:       []string{`¡Cuéntanos, ¿a qué te dedicas?`},
					ButtonList: [][]string{{`📦 Soy repartidor`, `🚖 Soy taxista`}},
				}
			}
			return fsm.Message{
				Text:       []string{`Tell us, what do you do?`},
				ButtonList: [][]string{{`📦 I am a deliver`, `🚖 I am a driver`}},
			}
		},

		func(user *models.User, msgr fsm.Messenger, pushedButton string) (string, error) {

			if strings.Contains(pushedButton, "driver") || strings.Contains(pushedButton, "taxista") {
				user.Profession = "taxi"
				db.UpdateUser(user)
				return GetDriverLicenseState, nil
			} else {
				return WrongProfessionState, nil
			}
		})

	fMain.AddState(GetPhoneState,
		func(user *models.User, msgr fsm.Messenger) fsm.Message {
			if lang == "es" {
				return fsm.Message{
					Text: []string{
						`Comparte tu número de teléfono (por ejemplo, +51987654321):`,
						``,
						`⚠️ Asegúrate de que el número de teléfono esté en el formato: +51 y nueve dígitos consecutivos, como en el ejemplo.`,
						``,
						`💳 Ten en cuenta que el número de teléfono debe estar vinculado a una cuenta bancaria, ya que transferiremos el dinero allí.`},
					RequestContact: true,
				}
			}
			return fsm.Message{
				Text: []string{
					`Please share your phone number (e.g. +51987654321):`,
					``,
					`⚠️ Make sure the phone number is in the format: +51 and nine consecutive digits, as in the example.`,
					``,
					`💳 Please note that the phone number must be linked to a bank account, as we will transfer the money there.`},
			}
		}, nil)
	fMain.SetContactCallback(GetPhoneState, func(user *models.User, msgr fsm.Messenger, contact fsm.Contact) (string, error) {
		if findAndVerifyPhoneNumber(contact.Phone) != nil {
			msgr.SendMessageToUser(user.TgID, []string{`⚠️ The phone number is incorrect!`}, nil, messanger.WithContactRequest())

			return GetPhoneState, nil
		}
		user.PhoneNumber = contact.Phone
		err := db.UpdateUser(user)
		if err != nil {
			log.Printf("update user error: %v", err.Error())
			return GetPhoneState, err
		}
		return GetProfessionState, nil
	})

	fMain.AddState(GetDriverLicenseState,
		func(user *models.User, msgr fsm.Messenger) fsm.Message {

			if lang == "es" {
				return fsm.Message{
					Text: []string{
						`¡Ahora necesitamos confirmar que eres conductor! 🚗 Sube una foto de tu licencia de conducir, como en el ejemplo.`,
						``,
						`(La fotografía y todas las inscripciones deben ser claramente visibles)`},
					Photo: driverLicense,
				}
			}
			return fsm.Message{
				Text: []string{
					`Now we need to confirm that you are a driver. 🚗 Please upload a photo of your driver's license as in the example.'`,
					``,
					`(The photograph and all inscriptions must be clearly visible)`},
				Photo: driverLicense,
			}
		},
		nil)

	fMain.SetPhotoCallback(GetDriverLicenseState, func(user *models.User, msgr fsm.Messenger, fileLink string) (string, error) {
		filePath, err := msgr.GetPictureLink(fileLink)
		if err != nil {
			log.Println(err)
			return withdrawalSendReturnScreenShot, nil
		}
		binary, err := msgr.DownLoadPictureUserFile(filePath)
		if err != nil {
			return WrongDriverLicense, err
		}
		err = db.UploadDriverLicense(user.ID, binary)
		if err != nil {
			log.Printf("upload driver license error: %v", err)
		}
		if verifyDriverLicense(fileLink) {
			status := "REGISTERED"
			user.Status = &status
			err := db.UpdateUser(user)
			if err != nil {
				log.Printf("update user error: %v", err.Error())
			}
			_, err = db.GetSupportTopicIDByUserID(user.ID)
			if errors.Is(err, apperror.NotFound) {
				topicID, err := msgr.CreateForumTopic(user.FullName, user.TgID)
				if err != nil {
					return InitState, err
				}
				err = db.SetSupportTopicIDByUserID(user.ID, int64(topicID))
				if err != nil {
					return InitState, err
				}
				return IncomeVerificationState, err
			}

			return IncomeVerificationState, nil
		}
		return GetDriverLicenseState, nil
	})

	fMain.AddState(IncomeVerificationState,
		func(user *models.User, msgr fsm.Messenger) fsm.Message {
			if lang == "es" {
				return fsm.Message{
					Text: []string{
						`¡Imagen cargada sucessamentomente! ✅ Solo confirma tus ingresos en una de las aplicaciones y comienza a recibir dinero. 💰`,
					},
					ButtonList: [][]string{{`🚕 Indrive`, `🚕 Yango`, `🚕 Uber`}},
				}
			}
			return fsm.Message{

				Text: []string{
					`Imagen cargada sucessamentomente! ✅ Just confirm your income in one of the applications and start receiving money. 💰`,
				},
				ButtonList: [][]string{{`🚕 Indrive`, `🚕 Yango`, `🚕 Uber`}},
			}
		},
		func(user *models.User, msgr fsm.Messenger, pushedButton string) (string, error) {
			if pushedButton == "🚕 Indrive" {
				return UploadIndriveIncome, nil
			} else if pushedButton == "🚕 Yango" {
				return UploadYangoIncome, nil
			} else if pushedButton == "🚕 Uber" {
				return UploadUberIncome, nil
			}
			return IncomeVerificationState, nil
		})
	fMain.AddState(IncomeVerificationOrFinishState,
		func(user *models.User, msgr fsm.Messenger) fsm.Message {
			if lang == "es" {
				return fsm.Message{
					Text:       []string{`Agrega más confirmaciones o finaliza el proceso de registro.`},
					ButtonList: [][]string{{`🚕 Indrive`, `🚕 Yango`, `🚕 Uber`}, {`FINISH`}},
				}
			}

			return fsm.Message{
				Text:       []string{`Add more confirmations or finish the registration process.`},
				ButtonList: [][]string{{`🚕 Indrive`, `🚕 Yango`, `🚕 Uber`}, {`FINISH`}},
			}
		},
		func(user *models.User, msgr fsm.Messenger, pushedButton string) (string, error) {
			if pushedButton == "🚕 Indrive" {
				return UploadIndriveIncome, nil
			} else if pushedButton == "🚕 Yango" {
				return UploadYangoIncome, nil
			} else if pushedButton == "🚕 Uber" {
				return UploadUberIncome, nil
			} else if pushedButton == "FINISH" {
				status := "REGISTERED"
				user.Status = &status
				db.UpdateUser(user)
				return welcomeState, nil
			}
			return IncomeVerificationState, nil
		})
	fMain.AddState(UploadIndriveIncome,
		func(user *models.User, msgr fsm.Messenger) fsm.Message {
			if lang == "es" {
				return fsm.Message{
					Text: []string{`Por favor, sube una captura de pantalla de tus ingresos de la aplicación Indrive como en el ejemplo.`},
				}
			}
			return fsm.Message{
				Text: []string{`Please upload a screenshot of your income from the Indrive app as in the example.'`},
			}
		},
		nil)
	fMain.SetPhotoCallback(UploadIndriveIncome,
		func(user *models.User, msgr fsm.Messenger, pushedButton string) (string, error) {
			binary, err := msgr.DownLoadPictureUserFile(pushedButton)
			if err != nil {
				return "upload indrive income error", err
			}
			db.UploadIncomeScreenshot(user.ID, "indrive", binary)
			return IncomeVerificationOrFinishState, nil
		})

	fMain.AddState(UploadYangoIncome,

		func(user *models.User, msgr fsm.Messenger) fsm.Message {
			if lang == "es" {
				return fsm.Message{
					Text: []string{`Por favor, sube una captura de pantalla de tus ingresos de la aplicación Yango como en el ejemplo.`},
				}
			}
			return fsm.Message{
				Text: []string{`Please upload a screenshot of your income from the Yango app as in the example.'`},
			}
		},
		nil)

	fMain.SetPhotoCallback(UploadYangoIncome,
		func(user *models.User, msgr fsm.Messenger, pushedButton string) (string, error) {
			binary, err := msgr.DownLoadPictureUserFile(pushedButton)
			if err != nil {
				return "upload yango income error", err
			}
			err = db.UploadIncomeScreenshot(user.ID, "yango", binary)
			if err != nil {
				log.Printf("upload yango income error: %v", err)
			}
			return IncomeVerificationOrFinishState, nil
		})

	fMain.AddState(UploadUberIncome,
		func(user *models.User, msgr fsm.Messenger) fsm.Message {
			if lang == "es" {
				return fsm.Message{
					Text: []string{`Por favor, sube una captura de pantalla de tus ingresos de la aplicación Uber como en el ejemplo.`},
				}
			}
			return fsm.Message{
				Text: []string{`Please upload a screenshot of your income from the Uber app as in the example.'`},
			}
		},
		nil)
	fMain.SetPhotoCallback(UploadUberIncome,
		func(user *models.User, msgr fsm.Messenger, pushedButton string) (string, error) {
			binary, err := msgr.DownLoadPictureUserFile(pushedButton)
			if err != nil {
				return "upload uber income error", err
			}
			err = db.UploadIncomeScreenshot(user.ID, "uber", binary)
			if err != nil {
				log.Printf("upload yango income error: %v", err)
			}
			return IncomeVerificationOrFinishState, nil
		})
	fMain.SetPhotoCallback("upload uber income error",
		func(user *models.User, msgr fsm.Messenger, pushedButton string) (string, error) {
			binary, err := msgr.DownLoadPictureUserFile(pushedButton)
			if err != nil {
				return "upload uber income error", err
			}
			err = db.UploadIncomeScreenshot(user.ID, "uber", binary)
			if err != nil {
				log.Printf("upload yango income error: %v", err)
			}
			return IncomeVerificationState, nil
		})
	fMain.AddState(WrongDriverLicense,

		func(user *models.User, msgr fsm.Messenger) fsm.Message {
			if lang == "es" {
				return fsm.Message{
					Text:       []string{`¡Desafortunadamente, la foto de la licencia de conducir no se cargó correctamente!`},
					ButtonList: [][]string{{"Intentar de nuevo", "Eliminar cuenta"}},
				}
			}
			return fsm.Message{
				Text:       []string{`Unfortunately, the photo of the driver's license was not uploaded correctly!`},
				ButtonList: [][]string{{"Try again", "Delete account"}},
			}
		},
		func(user *models.User, msgr fsm.Messenger, pushedButton string) (string, error) {
			if pushedButton == "Try again" || pushedButton == "Intentar de nuevo" {
				return GetDriverLicenseState, nil
			} else if pushedButton == "Delete account" || pushedButton == "Eliminar cuenta" {
				db.DeleteUser(user.TgID)
				return InitState, nil
			}
			return WrongDriverLicense, nil
		})

	fMain.AddState(WrongProfessionState,
		func(user *models.User, msgr fsm.Messenger) fsm.Message {
			if lang == "es" {
				return fsm.Message{
					Text: []string{
						`¡Desafortunadamente, esta profesión aún no está disponible en nuestro servicio, pero estamos trabajando activamente en su lanzamiento! ¡Gracias por tu paciencia!`,
					},
					ButtonList: [][]string{{"Establecer profesión", "Eliminar cuenta"}},
				}
			}
			return fsm.Message{
				Text: []string{
					`Unfortunately, this profession is not yet available on our service, but we are actively working on launching it! Thank you for your patience!`,
				},
				ButtonList: [][]string{{"Set profession", "Delete account"}},
			}
		},
		func(user *models.User, msgr fsm.Messenger, pushedButton string) (string, error) {

			if pushedButton == "Set profession" || pushedButton == "Establecer profesión" {
				return GetProfessionState, nil
			} else if pushedButton == "Delete account" || pushedButton == "Eliminar cuenta" {
				db.DeleteUser(user.TgID)
				return InitState, nil
			}
			return WrongPhoneState, nil
		})
	fMain.AddState(WrongPhoneState,
		func(user *models.User, msgr fsm.Messenger) fsm.Message {
			if lang == "es" {
				return fsm.Message{
					Text: []string{
						`⚠️ ¡El número de teléfono es incorrecto!`,
						``,
						`Por favor, indica tu número de teléfono (por ejemplo, +51987654321):`},
					RequestContact: true,
				}
			}
			return fsm.Message{
				Text: []string{
					`⚠️ The phone number is incorrect!`,
					``,
					`Please enter your phone number (e.g. +51987654321):`},
			}
		},
		func(user *models.User, msgr fsm.Messenger, pushedButton string) (string, error) {
			if findAndVerifyPhoneNumber(pushedButton) != nil {
				return WrongPhoneState, nil
			}
			user.PhoneNumber = pushedButton
			db.UpdateUser(user)
			return GetProfessionState, nil
		})

	fMain.SetInitState(InitState)
	return fMain, nil
}

func verifyDriverLicense(fileLink string) bool {
	return len(fileLink) > 0
}
