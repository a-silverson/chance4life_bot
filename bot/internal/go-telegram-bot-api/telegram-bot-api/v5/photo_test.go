package tgbotapi

import (
	"fmt"
	"testing"
)

func TestDownloadPic(t *testing.T) {
	pic, err := DownLoadPictureFile("https://api.telegram.org/file/bot567293979:AAFLb0nNx9dZti48qAJ-Oqxi08RqXL-sGZA/photos/file_60.jpg")
	if err != nil {
		t.Fatal(err)
	}
	if len(pic) == 0 {
		t.Fatal("empty pic")
	}
	fmt.Println("pic", len(pic)/1024, "kb")
}
