package dialogs

import (
	"bot/internal/models"
)

const (
	howDoesItWorkState = "howDoesItWork"
)

func howDoesItWork(f FsmInterface) {
	f.AddState(howDoesItWorkState,
		[]string{
			`🔑 *Enter your personal details:*`,
			`First, you need to provide us with your *full name* and *phone number* 📱`,
			` `,

			`🪪 *Upload a photo of your documents:*`,
			`We need a *photo of your driving license* to confirm that you are a driver`,
			` `,

			`🚕 *Choose your favorite aggregator:*`,
			`Select the *transportation platform* you work on the most, such as *InDriver*, *Yango* or *Uber*`,

			` `,

			`📈 *Confirm your earnings:*`,
			`Upload a *screenshot of your earnings in the app* to confirm that you work and generate income`,
		},

		[]string{"Start registration"},
		func(user *models.User, pushedButton string) (string, error) {
			return "init", nil
		})
}
