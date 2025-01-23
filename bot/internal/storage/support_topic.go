package storage

func (s *pcq) GetOrCreateSupportTopic(userID string) (int64, error) {
	row := s.db.QueryRow("SELECT id FROM support_topics WHERE user_id = $1", userID)
	var id int64
	err := row.Scan(&id)
	if err != nil {
		return 0, err
		// if err.Error() == "sql: no rows in result set" {
		// 	row = s.db.QueryRow("INSERT INTO support_topics (user_id) VALUES ($1) RETURNING id", userID)
		// 	err = row.Scan(&id)
		// 	if err != nil {
		// 		return 0, err
		// 	}
		// } else {
		// 	return 0, err
		// }
	}
	return id, nil
}
