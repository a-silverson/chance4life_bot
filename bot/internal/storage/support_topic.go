package storage

import (
	"bot/internal/apperror"
	"bot/internal/models"
	"database/sql"
	"log"
)

func (s *pcq) GetOrCreateSupportTopic(userID int64, supportID uint64) error {
	_, err := s.db.Exec(`insert into support_topics(user_id) values(?);`, userID)
	if err != nil {
		return err
	}
	return nil
}

func (s *pcq) GetUserBySupportTopicID(topicID int64) (models.User, error) {
	u := models.User{}
	err := s.db.Get(&u, `select 
							u.*
							from support_topics st 
							join users u 
							on u.id = st.user_id 
						where  st.support_topic_id = $1;`, topicID)

	if err != nil {
		log.Println("GetTgIDBySupportTopicID: ", err)
		if err == sql.ErrNoRows {
			return u, apperror.NotFound
		}
		return u, err
	}
	return u, nil
}

func (s *pcq) GetSupportTopicIDByUserID(userID int64) (int64, error) {
	var supportTopicID int64
	err := s.db.Get(&supportTopicID, `select support_topic_id from support_topics where user_id = $1;`, userID)
	if err != nil && err == sql.ErrNoRows {
		return 0, apperror.NotFound
	}
	return supportTopicID, err
}

func (s *pcq) SetSupportTopicIDByUserID(userID int64, supportTopicID int64) error {
	_, err := s.db.Exec(`insert into support_topics (user_id, support_topic_id) values ($1, $2)
						ON CONFLICT (user_id) DO UPDATE SET support_topic_id = $2;`, userID, supportTopicID)

	return err
}
