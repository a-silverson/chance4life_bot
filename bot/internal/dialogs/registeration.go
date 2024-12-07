package dialogs

import (
	"bot/internal/fsm"
	"bot/internal/models"
	"io"
	"log"
	"net/http"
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

func initRegistrationDialog(db Db) (FsmInterface, error) {
	fMain := fsm.NewFSM()
	fMain.AddState(InitState,
		[]string{
			`*Hi*\! 👋`,
			``,
			`Do you work in taxis or delivery and want to always have some money "on hand" 💰 for peace of mind? 😌 We've got you covered\! `,
			`Our service provides money every day \- just confirm your work in the app and get access to the amount you need\.`,
			` `,
			`Get started right now — it's easy and convenient\! 🚀`,
			``,
			`If you have any questions, the bot is always ready to help\!`,
		},
		[]string{"Start registration", "🚀 How does the service work?"},
		func(user *models.User, pushedButton string) (string, error) {
			if pushedButton == "Start registration" {
				return RegistrationState, nil
			} else if strings.Contains(pushedButton, "How does the service work?") {
				return howDoesItWorkState, nil
			}
			return InitState, nil
		},
	)
	fMain.AddState(RegistrationState,
		[]string{`Let's get to know each other first\! Please state your full name, for example, Pedro Leone\.`},
		[]string{},
		func(user *models.User, pushedButton string) (string, error) {
			if len(pushedButton) < 3 {
				return TheNameIsToShortState, nil
			}
			user.FullName = pushedButton
			db.UpdateUser(user)
			return GetPhoneState, nil
		})

	fMain.AddState(TheNameIsToShortState,
		[]string{
			`Unfortunately, the name is too short\! Please enter your full name, for example, Pedro Leone\.`},
		[]string{},
		func(user *models.User, pushedButton string) (string, error) {
			if len(pushedButton) < 3 {
				return TheNameIsToShortState, nil
			}
			user.FullName = pushedButton
			db.UpdateUser(user)
			return GetPhoneState, nil
		})

	fMain.AddState(GetProfessionState,
		[]string{`Tell us, what do you do?\.`},
		[]string{`📦 I deliver`, `🚖 I driver`},
		func(user *models.User, pushedButton string) (string, error) {

			if strings.Contains(pushedButton, "driver") {
				user.Profession = "taxi"
				db.UpdateUser(user)
				return GetDriverLicenseState, nil
			} else {
				return WrongProfessionState, nil
			}
		})

	fMain.AddState(GetPhoneState,
		[]string{
			`Please enter your phone number \(e\.g\. \+51987654321\):`,
			``,
			`⚠️ Make sure the phone number is in the format: \+51 and nine consecutive digits, as in the example\.`,
			``,
			`💳 Please note that the phone number must be linked to a bank account, as we will transfer the money there\.`},
		[]string{},
		func(user *models.User, pushedButton string) (string, error) {
			if !verifyPhoneNumber(pushedButton) {
				return WrongPhoneState, nil
			}
			user.PhoneNumber = pushedButton
			db.UpdateUser(user)
			return GetProfessionState, nil
		})

	fMain.AddState(GetDriverLicenseState,
		[]string{
			`Now we need to confirm that you are a driver\. 🚗 Please upload a photo of your driver's license as in the example\.'`,
		},
		[]string{},
		nil)

	fMain.SetPhotoCallback(GetDriverLicenseState, func(user *models.User, fileLink string) (string, error) {
		binary, err := DownLoadPicture(fileLink)
		if err != nil {
			return WrongDriverLicense, err
		}
		db.UploadDriverLicense(user.ID, binary)
		if verifyDriverLicense(fileLink) {
			user.Status = "registered"
			db.UpdateUser(user)
			return IncomeVerificationState, nil
		}
		return GetDriverLicenseState, nil
	})

	fMain.AddState(IncomeVerificationState,
		[]string{
			`Imagen cargada sucessamentomente\! ✅ Just confirm your income in one of the applications and start receiving money\. 💰`,
		},
		[]string{`🚕 Indrive`, `🚕 Yango`, `🚕 Uber`},
		func(user *models.User, pushedButton string) (string, error) {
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
		[]string{
			`Add more confirmations or finish the registration process\.`,
		},
		[]string{`🚕 Indrive`, `🚕 Yango`, `🚕 Uber`, `FINISH`},
		func(user *models.User, pushedButton string) (string, error) {
			if pushedButton == "🚕 Indrive" {
				return UploadIndriveIncome, nil
			} else if pushedButton == "🚕 Yango" {
				return UploadYangoIncome, nil
			} else if pushedButton == "🚕 Uber" {
				return UploadUberIncome, nil
			} else if pushedButton == "FINISH" {
				user.Status = welcomeState
				db.UpdateUser(user)
				return "init", nil
			}
			return IncomeVerificationState, nil
		})
	fMain.AddState(UploadIndriveIncome,
		[]string{
			`Please upload a screenshot of your income from the Indrive app as in the example\.'`,
		},
		[]string{},
		nil)
	fMain.SetPhotoCallback(UploadIndriveIncome,
		func(user *models.User, pushedButton string) (string, error) {
			binary, err := DownLoadPicture(pushedButton)
			if err != nil {
				return "upload indrive income error", err
			}
			db.UploadIncomeScreenshot(user.ID, "indrive", binary)
			return IncomeVerificationOrFinishState, nil
		})

	fMain.AddState(UploadYangoIncome,
		[]string{
			`Please upload a screenshot of your income from the Yango app as in the example\.'`,
		},
		[]string{},
		nil)

	fMain.SetPhotoCallback(UploadYangoIncome,
		func(user *models.User, pushedButton string) (string, error) {
			binary, err := DownLoadPicture(pushedButton)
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
		[]string{
			`Please upload a screenshot of your income from the Uber app as in the example\.'`,
		},
		[]string{},
		nil)
	fMain.SetPhotoCallback(UploadUberIncome,
		func(user *models.User, pushedButton string) (string, error) {
			binary, err := DownLoadPicture(pushedButton)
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
		func(user *models.User, pushedButton string) (string, error) {
			binary, err := DownLoadPicture(pushedButton)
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
		[]string{
			`Unfortunately, the photo of the driver's license was not uploaded correctly\!`,
		},
		[]string{"Try again", "Delete account"},
		func(user *models.User, pushedButton string) (string, error) {
			if pushedButton == "Try again" {
				return GetDriverLicenseState, nil
			} else if pushedButton == "Delete account" {
				db.DeleteUser(user.TgID)
				return "init", nil
			}
			return WrongDriverLicense, nil
		})

	fMain.AddState(WrongProfessionState,
		[]string{
			`Unfortunately, this profession is not yet available on our service, but we are actively working on launching it\! Thank you for your patience\!`,
		},
		[]string{"Set profession", "Delete account"},
		func(user *models.User, pushedButton string) (string, error) {

			if pushedButton == "Set profession" {
				return GetProfessionState, nil
			} else if pushedButton == "Delete account" {
				db.DeleteUser(user.TgID)
				return "init", nil
			}
			return WrongPhoneState, nil
		})
	fMain.AddState(WrongPhoneState,
		[]string{
			`⚠️ The phone number is incorrect\!`,
			``,
			`Please enter your phone number \(e\.g\. \+51987654321\):`,
		},
		[]string{},
		func(user *models.User, pushedButton string) (string, error) {
			if !verifyPhoneNumber(pushedButton) {
				return WrongPhoneState, nil
			}
			user.PhoneNumber = pushedButton
			db.UpdateUser(user)
			return GetProfessionState, nil
		})

	fMain.SetInitState("init")
	return fMain, nil
}

func verifyPhoneNumber(phoneNumber string) bool {
	phoneNumber = strings.ReplaceAll(phoneNumber, " ", "")
	if strings.HasPrefix(phoneNumber, "+51") && len(phoneNumber) == 12 {
		return true
	}
	return false
}

func verifyDriverLicense(fileLink string) bool {
	return len(fileLink) > 0
}

func DownLoadPicture(fileLink string) ([]byte, error) {
	req, err := http.NewRequest("GET", fileLink, nil)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}
