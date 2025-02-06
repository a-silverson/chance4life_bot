package tgbotapi

import (
	"io"
	"net/http"
)

func DownLoadPictureFile(fileID string) ([]byte, error) {
	cl := http.Client{}
	resp, err := cl.Get(fileID)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, err
	}
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	return b, nil
}
