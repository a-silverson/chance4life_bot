package main

import (
	"bot/internal/config"
	myModels "bot/internal/models"
	"fmt"

	"context"
	"os"
	"os/signal"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

// Send any text message to the bot after the bot has been started

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	opts := []bot.Option{
		bot.WithDefaultHandler(handler),
	}
	с := config.NewConfig()
	b, err := bot.New(с.TelegramToken, opts...)
	if err != nil {
		panic(err)
	}

	b.Start(ctx)
}

func handler(ctx context.Context, b *bot.Bot, update *models.Update) {

	user := &myModels.User{
		TgID:      update.Message.From.ID,
		FirstName: update.Message.From.FirstName,
		LastName:  update.Message.From.LastName,
		Username:  update.Message.From.Username,
	}
	fileLink := ""
	if len(update.Message.Photo) > 0 {
		// maxPhoto := update.Message.Photo[len(update.Message.Photo)-1]
		maxPhoto := update.Message.Photo[0]
		fmt.Println(maxPhoto)

		// fileLink, err =
		// if err != nil {
		// 	log.Println(err.Error())
		// }
	}
	fmt.Println(user)
	fmt.Println(fileLink)
	b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: update.Message.Chat.ID,
		Text:   update.Message.Text,
	})
}
