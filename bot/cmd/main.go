package main

import (
	"bot/internal/config"
	"bot/internal/dialogs"
	"bot/internal/fsm"
	"bot/internal/messanger"
	"bot/internal/models"
	"bot/internal/storage"
	"log"

	tgbotapi "bot/internal/go-telegram-bot-api/telegram-bot-api/v5"
)

func main() {
	config := config.NewConfig()
	bot, err := tgbotapi.NewBotAPI(config.TelegramToken)
	if err != nil {
		log.Panic(err)
	}
	supportBot, err := tgbotapi.NewBotAPI(config.SupportBot)
	if err != nil {
		log.Panic(err)
	}

	bot.Debug = true

	log.Printf("Authorized on account %s", bot.Self.UserName)

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := bot.GetUpdatesChan(u)
	pg, err := storage.NewPCQ(storage.Config{
		Host:    config.PG_Host,
		Port:    config.PG_Port,
		User:    config.PG_User,
		Pass:    config.PG_Password,
		Dbname:  config.PG_DB,
		Sslmode: "disable",
	})
	if err != nil {
		log.Panic(err)
	}

	d, err := dialogs.NewDialogs(pg)
	if err != nil {
		log.Panic(err)
	}
	exchangeCh := make(chan models.User, 10)

	m := messanger.NewMessenger(bot, supportBot, config.SupportGroup, pg, exchangeCh)

	// for update := range updates {
	for {
		user := &models.User{}
		var contact *fsm.Contact
		photoID := ""
		docID := ""
		messageText := ""
		select {
		case update := <-updates:
			if update.Message == nil {
				continue
			}
			if update.Message.Chat.ID == config.SupportGroup {
				continue
			}
			user = &models.User{
				TgID:      update.Message.From.ID,
				FirstName: update.Message.From.FirstName,
				LastName:  update.Message.From.LastName,
				Username:  update.Message.From.UserName,
			}

			if len(update.Message.Photo) > 0 {
				maxPhoto := update.Message.Photo[len(update.Message.Photo)-1]
				photoID = maxPhoto.FileID
			}
			if update.Message.Document != nil {
				docID = update.Message.Document.FileID
			}
			if update.Message.Contact != nil {
				contact = &fsm.Contact{
					Phone: "+" + update.Message.Contact.PhoneNumber,
				}
			}
			messageText = update.Message.Text
		case u := <-exchangeCh:
			user = &u
		}

		state, err := d.Process(user, m, fsm.Event{
			Text:    messageText,
			PhotoID: photoID,
			DocID:   docID,
			Contact: contact,
		})
		if err != nil {
			log.Println(err.Error())
			continue
		}

		m.SendMessage(user.TgID, messanger.Message{
			Text:           state.Text,
			Buttons:        state.ButtonList,
			RequestContact: state.RequestContact,
			Photo:          state.Photo,
		})

	}
}
