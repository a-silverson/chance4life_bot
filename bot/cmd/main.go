package main

import (
	"bot/internal/config"
	"bot/internal/dialogs"
	"bot/internal/fsm"
	"bot/internal/messanger"
	"bot/internal/models"
	"bot/internal/storage"
	"fmt"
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

	for update := range updates {
		if update.Message != nil { // If we got a message
			if update.Message.Chat.ID == config.SupportGroup {
				fmt.Println(update.Message.Chat.ID)
				fmt.Println(update.Message.Chat.Title)
				fmt.Println(update.Message.Chat.Title)
				fmt.Println(update.Message.Chat.UserName)
				fmt.Println(update.Message.Chat)
				fmt.Println(update.Message.MessageThreadId)
				msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Hello!2323123123123")
				msg.BaseChat.MessageThreadId = update.Message.MessageThreadId

				bot.Send(msg)

				continue
			}

			msg := tgbotapi.NewMessage(update.Message.Chat.ID, update.Message.Text)
			msg.ReplyToMessageID = update.Message.MessageID

			user := &models.User{
				TgID:      update.Message.From.ID,
				FirstName: update.Message.From.FirstName,
				LastName:  update.Message.From.LastName,
				Username:  update.Message.From.UserName,
			}
			fileLink := ""
			if len(update.Message.Photo) > 0 {
				// maxPhoto := update.Message.Photo[len(update.Message.Photo)-1]
				maxPhoto := update.Message.Photo[0]
				fileLink, err = bot.GetFileDirectURL(maxPhoto.FileID)
				if err != nil {
					log.Println(err.Error())
				}
			}
			m := messanger.NewMessenger(bot, supportBot, config.SupportGroup, update.Message.Chat.ID)

			state, err := d.Process(user, m, fsm.Event{
				Text: update.Message.Text,
				Pic:  fileLink,
			})
			if err != nil {
				log.Println(err.Error())
				continue
			}

			m.SendMessage(update.Message.Chat.ID, messanger.Message{
				Text:    state.Text,
				Buttons: state.ButtonList,
			})
		}
	}
}
