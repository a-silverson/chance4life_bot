package messanger

import (
	tgbotapi "bot/internal/go-telegram-bot-api/telegram-bot-api/v5"
	"strings"
)

type messenger struct {
	Bot           *tgbotapi.BotAPI
	supportChatID int64
	userChatID    int64
}

type Message struct {
	Text    []string
	Buttons [][]string
}

func NewMessenger(bot *tgbotapi.BotAPI, supportChat, userChat int64) *messenger {
	return &messenger{
		Bot:           bot,
		supportChatID: supportChat,
		userChatID:    userChat,
	}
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

func (m *messenger) SendMessageToSupport(text []string, buttonsList [][]string) error {
	msg := Message{
		Text:    text,
		Buttons: buttonsList,
	}
	m.SendMessage(m.supportChatID, msg)
	return nil
}
