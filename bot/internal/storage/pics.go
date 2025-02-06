package storage

func (p *pcq) SaveRefundScreenshot(userID int64, path string, data []byte) error {
	var withdrawalsID int64
	err := p.db.Get(&withdrawalsID, "SELECT id FROM withdrawals WHERE client_id = $1 and status = 'done' order by created_at desc limit 1 ", userID)
	if err != nil {
		return err
	}
	_, err = p.db.Exec("INSERT INTO refund_screenshot (user_id, tg_link, withdrawals_id,  row, created_at) VALUES ($1, $2, $3, $4, now())", userID, path, withdrawalsID, data)
	return err
}

func (p *pcq) GetLastRefundScreenshot(userID int64) ([]byte, error) {
	var data []byte
	err := p.db.Get(&data, `SELECT row FROM refund_screenshot rs JOIN withdrawals  w on w.id = rs.withdrawals_id JOIN users u on u.id = w.client_id  WHERE u.id = $1 and w.status = 'done'`, userID)
	return data, err
}

func (p *pcq) GetPicture(fileID string) ([]byte, error) {
	var rowData []byte
	err := p.db.Get(&rowData, "SELECT row FROM refund_screenshot WHERE tg_link = $1", fileID)
	return rowData, err
}
