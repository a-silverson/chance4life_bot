package tgbotapi

import (
	"fmt"
	"testing"
)

func TestXxx(t *testing.T) {
	b, err := NewBotAPI("567293979:AAFLb0nNx9dZti48qAJ-Oqxi08RqXL-sGZA")
	if err != nil {
		t.Fatal(err)
	}
	to, err := b.NewForumTopic(NewForumTopic(-1002404473460, "title"))
	if err != nil {
		t.Fatal(err)
	}
	fmt.Println(to.MessageThreadID)
}

func TestXxx2(t *testing.T) {
	b, err := NewBotAPI("567293979:AAFLb0nNx9dZti48qAJ-Oqxi08RqXL-sGZA")
	if err != nil {
		t.Fatal(err)
	}
	err = b.SendPhotoToUser(-1002404473460, "AgACAgIAAxkBAALNZ2efnapr3Xk4C9UqboVc-bgCrOkKAAK-6jEbbOX4SEegMjZK4yHzAQADAgADeAADNgQ", 577)
	if err != nil {
		t.Fatal(err)
	}
}

func TestXxx3(t *testing.T) {
	b, err := NewBotAPI("8134402219:AAEutpTjE6Lf1a72pb4JAeS8AdXwKpAUkvw")
	if err != nil {
		t.Fatal(err)
	}
	err = b.SendPhotoToUser(-1002404473460, "AgACAgIAAxkBAALNOmefdR9RkX5JMFtcLCwQJXBr2vYPAAKM6TEbbOX4SEN3ywFumnNGAQADAgADeQADNgQ", 577)
	if err != nil {
		t.Fatal(err)
	}
}
