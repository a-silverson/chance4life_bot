package messanger

import (
	tgbotapi "bot/internal/go-telegram-bot-api/telegram-bot-api/v5"
	"fmt"
	"strings"
)

type messenger struct {
	Bot           *tgbotapi.BotAPI
	supportBot    *tgbotapi.BotAPI
	supportChatID int64
	userChatID    int64
}

type Message struct {
	Text    []string
	Buttons [][]string
}

func NewMessenger(bot *tgbotapi.BotAPI, supportBot *tgbotapi.BotAPI, supportChat, userChat int64) *messenger {
	m := &messenger{
		Bot:           bot,
		supportBot:    supportBot,
		supportChatID: supportChat,
		userChatID:    userChat,
	}
	go m.background()
	return m
}

func (m *messenger) SendMessage(chatID int64, msg Message) {
	botText := prepareText(msg.Text)
	msgBot := tgbotapi.NewMessage(chatID, botText)
	msgBot.ParseMode = tgbotapi.ModeMarkdownV2

	matrix := make([][]tgbotapi.KeyboardButton, 0)
	for _, row := range msg.Buttons {
		buttons := make([]tgbotapi.KeyboardButton, 0)
		for _, button := range row {
			buttons = append(buttons, tgbotapi.NewKeyboardButton(button))
		}
		matrix = append(matrix, buttons)

	}

	msgBot.ReplyMarkup = tgbotapi.NewOneTimeReplyKeyboard(matrix...)
	if len(matrix) == 0 {
		msgBot.ReplyMarkup = tgbotapi.NewRemoveKeyboard(true)
	}
	m.Bot.Send(msgBot)
}

func prepareText(l []string) string {
	var res []string
	for _, s := range l {
		s1 := strings.Split(s, `\n`)
		for _, s := range s1 {
			res = append(res, escapeEverything(s))
		}
		res = append(res, "\n")
	}
	return strings.Join(res, ` `)
}
func escapeEverything(text string) string {
	text = strings.ReplaceAll(text, "{", "\\{")
	text = strings.ReplaceAll(text, "}", "\\}")
	text = strings.ReplaceAll(text, ".", "\\.")
	text = strings.ReplaceAll(text, "(", "\\(")
	text = strings.ReplaceAll(text, ")", "\\)")
	text = strings.ReplaceAll(text, "!", "\\!")
	text = strings.Replace(text, "+", "\\+", 1)

	return text
}

func (m *messenger) SendMessageToUser(text []string, buttonsList [][]string) error {
	msg := Message{
		Text:    text,
		Buttons: buttonsList,
	}
	m.SendMessage(m.userChatID, msg)
	return nil
}

func (m *messenger) SendMessageToSupport(threadID int64, text []string, buttonsList []ButtonWithCallback) error {
	threadID = 470
	msg := Message{
		Text: text,
		// Buttons: buttonsList,
	}
	botText := prepareText(msg.Text)
	msgBot := tgbotapi.NewMessage(m.supportChatID, botText)
	msgBot.MessageThreadId = threadID
	msgBot.ParseMode = tgbotapi.ModeMarkdownV2
	btns := []tgbotapi.InlineKeyboardButton{}
	for _, btn := range buttonsList {
		btns = append(btns, tgbotapi.InlineKeyboardButton{
			Text:         btn.Text,
			CallbackData: &btn.CallbackData,
		})
	}
	msgBot.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(btns)

	mes, err := m.supportBot.Send(msgBot)
	if err != nil {
		panic(err)
	}
	fmt.Println(mes)
	// m.SendMessage(m.supportChatID, msg)
	return nil
}

func (m *messenger) background() {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := m.supportBot.GetUpdatesChan(u)
	for update := range updates {
		if update.CallbackQuery == nil {
			continue
		}
		chatID := update.CallbackQuery.Message.Chat.ID
		messageID := update.CallbackQuery.Message.MessageID
		data := update.CallbackQuery.Data
		msg := tgbotapi.NewEditMessageText(chatID, messageID, update.CallbackQuery.Message.Text+"|"+data)
		m.supportBot.Send(msg)
		fmt.Println(msg)
		// update.EditedMessage = &tgbotapi.Message{
		// 	Chat: &tgbotapi.Chat{
		// 		ID: m.supportChatID,
		// 	},
		// }
		// if update.Message != nil {
		// 	if update.Message.Chat.ID == m.supportChatID {

		// 		// return m.supportBot.Send(msg)
		// 	}
		// }
	}
}
