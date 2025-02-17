package messanger

import (
	"bot/internal/apperror"
	"bot/internal/callbacker"
	"bot/internal/models"
	"bytes"
	"context"
	"sync"

	tgbotapi "bot/internal/go-telegram-bot-api/telegram-bot-api/v5"
	"fmt"
	"log"
	"strings"
	"time"
)

var once sync.Once

type messenger struct {
	Bot           *tgbotapi.BotAPI
	supportBot    *tgbotapi.BotAPI
	db            Storage
	supportChatID int64
	mainBot       chan models.User
}

type Message struct {
	Text           []string
	Buttons        [][]string
	RequestContact bool
	Photo          []byte
	Doc            string
}

func NewMessenger(bot *tgbotapi.BotAPI, supportBot *tgbotapi.BotAPI, supportChat int64, db Storage, mainBot chan models.User) *messenger {
	m := &messenger{
		Bot:           bot,
		supportBot:    supportBot,
		supportChatID: supportChat,
		db:            db,
		mainBot:       mainBot,
	}
	once.Do(func() {
		go m.background()
	})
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
	if msg.RequestContact {
		msgBot.ReplyMarkup = tgbotapi.NewOneTimeReplyKeyboard([]tgbotapi.KeyboardButton{tgbotapi.NewKeyboardButtonContact("Compartir contacto")})
	}
	// if len(msg.Text) > 0 {
	_, err := m.Bot.Send(msgBot)
	if err != nil {
		log.Println(err)
	}
	// }
	if len(msg.Photo) > 0 {
		fileID := tgbotapi.FileReader{Name: "Name", Reader: bytes.NewBuffer(msg.Photo)}
		msg := tgbotapi.NewPhoto(chatID, fileID, 0)
		_, err := m.Bot.Send(msg)
		if err != nil {
			log.Println(err)
		}
	}
}

func prepareText(l []string) string {
	var res []string
	for _, s := range l {
		s1 := strings.Split(s, `\n`)
		for _, s := range s1 {
			res = append(res, tgbotapi.EscapeText(tgbotapi.ModeMarkdownV2, s))
		}
		res = append(res, "\n")
	}
	return strings.Join(res, ` `)
}

func (m *messenger) SendMessageToUser(userTgID int64, text []string, buttonsList [][]string, fun ...WithFunc) error {
	opt := operations{}
	for _, f := range fun {
		f(&opt)
	}
	picBytes, err := m.Bot.DownLoadPictureFile(opt.FilePath)
	if err != nil {
		log.Println(err)
	}

	msg := Message{
		Text:           text,
		Buttons:        buttonsList,
		RequestContact: opt.ContactRequest,
		Photo:          picBytes,
	}
	m.SendMessage(userTgID, msg)
	return nil
}

type WithFunc func(opt *operations)
type operations struct {
	FilePath       string
	ContactRequest bool
}

func WithFilePath(filePath string) WithFunc {
	return func(opt *operations) {
		opt.FilePath = filePath
	}
}

func WithContactRequest() WithFunc {
	return func(opt *operations) {
		opt.ContactRequest = true
	}
}

func (m *messenger) SendMessageToSupport(userID int64, text []string, buttonsList []ButtonWithCallback, optFuns ...WithFunc) error {
	opt := operations{}
	for _, f := range optFuns {
		f(&opt)
	}
	threadID, err := m.db.GetSupportTopicIDByUserID(userID)
	if err != nil {
		if err == apperror.NotFound {
			user, err := m.db.GetUserBySupportTopicID(threadID)
			if err != nil {
				return err
			}
			threadID, err = m.CreateForumTopic(user.FullName, userID)
			if err != nil {
				return err
			}
		}
		log.Println(err.Error())
		return err
	}
	botText := ""
	for _, t := range text {
		botText += tgbotapi.EscapeText(tgbotapi.ModeMarkdownV2, t) + "\n"
	}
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

	if msgBot.Text != "" {
		_, err = m.supportBot.Send(msgBot)
		if err != nil {
			panic(err)
		}
	}
	if opt.FilePath != "" {
		data, err := m.Bot.DownLoadPictureFile(opt.FilePath)
		if err != nil {
			log.Println(err)
			return err
		}
		reader := bytes.NewBuffer(data)
		fileID := tgbotapi.FileReader{Name: "Name", Reader: reader}
		msg := tgbotapi.NewPhoto(m.supportChatID, fileID, threadID)
		msg.MessageThreadId = threadID
		_, err = m.supportBot.Send(msg)
		if err != nil {
			log.Println(err)
			return err
		}
	}

	return nil
}

func (m *messenger) background() {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := m.supportBot.GetUpdatesChan(u)
	for update := range updates {
		if update.CallbackQuery != nil {
			if update.CallbackQuery.From.IsBot {
				continue
			}
			m.CallbackQueryHandler(update.CallbackQuery)
			continue
		}
		m.DialogWithUser(update)
		continue
	}
	panic("support bot stopped")
}

func (m *messenger) CallbackQueryHandler(query *tgbotapi.CallbackQuery) error {
	threadID := query.Message.MessageThreadId
	pushedBy := query.From.UserName
	operator, err := m.db.GetUserByTgId(query.From.ID)
	if err != nil {
		log.Println(err)
	}
	user, err := m.db.GetUserBySupportTopicID(threadID)
	if err != nil {
		log.Println(err)
		return err
	}
	data := query.Data
	result := callbacker.ParseCallbacker(data)
	if result.Request == callbacker.Withdrawal {
		switch result.Result {
		case callbacker.OK:
			query.Message.Text = query.Message.Text + "\n" + `Aprobado por ` + pushedBy + ` a las ` + time.Now().Format("2006/-01/-02 15:04:05")
			editMes := tgbotapi.NewEditMessageTextAndMarkup(query.Message.Chat.ID, query.Message.MessageID, query.Message.Text, query.Message.MessageThreadId,
				tgbotapi.InlineKeyboardMarkup{
					InlineKeyboard: [][]tgbotapi.InlineKeyboardButton{},
				})
			_, err := m.supportBot.Send(editMes)
			if err != nil {
				log.Println(err)
			}
			err = m.db.SetUserFsmState(user.TgID, "operations.WithdrawalReturn")
			if err != nil {
				log.Println(err)
			}
			m.mainBot <- user
			err = m.db.UpdateWithdrawalStatus(context.Background(), user.ID, "done", operator.ID, "pending")
			if err != nil {
				log.Println(err)
			}
		case callbacker.Decline:
			query.Message.Text = query.Message.Text + "\\n" + `Rechazado por  ` + pushedBy + ` a las ` + time.Now().Format("2006/-01/-02 15:04:05")
			editMes := tgbotapi.NewEditMessageTextAndMarkup(query.Message.Chat.ID, query.Message.MessageID, query.Message.Text, query.Message.MessageThreadId,
				tgbotapi.InlineKeyboardMarkup{
					InlineKeyboard: [][]tgbotapi.InlineKeyboardButton{},
				})
			_, err := m.supportBot.Send(editMes)
			if err != nil {
				log.Println(err)
			}
			m.db.SetUserFsmState(user.ID, "operations.welcome")
			m.SendMessageToUser(user.TgID, []string{"Su solicitud fue rechazada"}, nil)
		}
	} else {
		m.RefundProcess(user, *operator, result.Result, query)
	}
	return nil
}

func (m *messenger) RefundProcess(user, operator models.User, result callbacker.Result, query *tgbotapi.CallbackQuery) error {
	if result == callbacker.OK {
		err := m.db.UpdateWithdrawalStatus(context.Background(), user.ID, "refund", operator.ID, "done")
		if err != nil {
			log.Println(err)
		}
		err = m.db.SetUserFsmState(user.TgID, "operations.WithdrawalReturnApproved")
		if err != nil {
			log.Println(err)
		}
		query.Message.Text = query.Message.Text + "\n" + `Aprobado por ` + operator.Username + ` a las ` + time.Now().Format("2006/-01/-02 15:04:05")
		editMes := tgbotapi.NewEditMessageTextAndMarkup(query.Message.Chat.ID, query.Message.MessageID, query.Message.Text, query.Message.MessageThreadId,
			tgbotapi.InlineKeyboardMarkup{
				InlineKeyboard: [][]tgbotapi.InlineKeyboardButton{},
			})
		_, err = m.supportBot.Send(editMes)

		m.mainBot <- user
		return nil
	} else if result == callbacker.Decline {
		err := m.db.SetUserFsmState(user.TgID, "operations.WithdrawalReturnDeclined")
		if err != nil {
			log.Println(err)
		}
		err = m.db.UpdateWithdrawalStatus(context.Background(), user.ID, "refund", operator.ID, "rejected")
		if err != nil {
			log.Println(err)
		}
		query.Message.Text = query.Message.Text + "\n" + `Rechazado por ` + operator.Username + ` a las ` + time.Now().Format("2006/-01/-02 15:04:05")
		editMes := tgbotapi.NewEditMessageTextAndMarkup(query.Message.Chat.ID, query.Message.MessageID, query.Message.Text, query.Message.MessageThreadId,
			tgbotapi.InlineKeyboardMarkup{
				InlineKeyboard: [][]tgbotapi.InlineKeyboardButton{},
			})
		_, err = m.supportBot.Send(editMes)
		if err != nil {
			log.Println(err)
		}

		m.mainBot <- user
	}
	return nil
}

func (m *messenger) CreateForumTopic(userName string, chatID int64) (int64, error) {
	title := fmt.Sprintf("%s (%d)", userName, chatID)
	req := tgbotapi.NewForumTopic(m.supportChatID, title)
	resp, err := m.supportBot.NewForumTopic(req)
	if err != nil {
		return 0, err
	}
	return int64(resp.MessageThreadID), nil
}

func (m *messenger) GetPictureLink(fileID string) (string, error) {
	file, err := m.Bot.GetFile(tgbotapi.FileConfig{FileID: fileID})
	if err != nil {
		return "", err
	}
	return file.FilePath, nil
}

func (m *messenger) DownLoadPictureUserFile(fileID string) ([]byte, error) {
	data, err := m.Bot.DownLoadPictureFile(fileID)
	if err != nil {
		return nil, err
	}
	return data, nil
}

func (m *messenger) DialogWithUser(Update tgbotapi.Update) {
	if Update.Message == nil {
		return
	}
	if Update.Message != nil {

		user, err := m.db.GetUserBySupportTopicID(Update.Message.MessageThreadId)
		if err != nil {
			log.Println(err.Error())
			return
		}
		link := ""
		if Update.Message.Photo != nil {
			fileID := Update.Message.Photo[len(Update.Message.Photo)-1].FileID
			link, err = m.GetPictureLink(fileID)
			if err != nil {
				log.Println(err.Error())
				return
			}
		}
		if Update.Message.Document != nil {
			fileID := Update.Message.Document.FileID
			link, err = m.GetPictureLink(fileID)
			if err != nil {
				log.Println(err.Error())
				return
			}
		}

		m.SendMessageToUser(user.TgID, []string{Update.Message.Text}, [][]string{{"🔙 Volver"}}, WithFilePath(link))
	}
}
