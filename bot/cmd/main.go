package main

import (
	"bot/internal/config"
	"bot/internal/dialogs"
	"bot/internal/fsm"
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
		fmt.Println(update)
		// fmt.Println(update.Message.SenderChat)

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

			state, err := d.Process(user, fsm.Event{
				Text: update.Message.Text,
				Pic:  fileLink,
			})
			if err != nil {
				log.Println(err.Error())
				continue
			}
			msg.Text = ""
			for _, text := range state.GetText() {
				msg.Text += text
				msg.Text += "\n"
			}

			rows := make([]tgbotapi.KeyboardButton, 0)
			for _, button := range state.GetButtonList() {
				rows = append(rows, tgbotapi.NewKeyboardButton(button))
			}

			msg.ReplyMarkup = tgbotapi.NewOneTimeReplyKeyboard(
				rows,
			)
			// msg.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(
			// 	tgbotapi.NewInlineKeyboardRow(
			// 		tgbotapi.NewInlineKeyboardButtonData("Подробнее", "more"),
			// 		tgbotapi.NewInlineKeyboardButtonData("Ну так подробно", "less"),
			// 	),
			// )
			// msg.ReplyMarkup = tgbotapi.NewKeyboardButtonContact("Отправить контакт")

			msg.ParseMode = tgbotapi.ModeMarkdownV2
			bot.Send(msg)
		}
	}
}
