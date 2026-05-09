package repositories

import (
	
	"social-platform/database"
	"social-platform/models"
)

func CreateMessage(message *models.Message) (int, error) {
	query := `
	INSERT INTO messages (sender_id, receiver_id, content)
	VALUES ($1, $2, $3)
	RETURNING id
	`
 

	var id int

	err := database.DB.QueryRow(
		query, 
		message.SenderID,
		message.ReceiverID,
		message.Content,
		).Scan(&id)

	return id, err
}

func GetMessage(id int) (models.Message, error) {
	query := `
	SELECT id, sender_id, receiver_id, content, created_at 
	FROM messages 
	WHERE id = $1
	`
	
	var messages models.Message

	err := database.DB.QueryRow(query, id).Scan(
		&messages.ID,
		&messages.SenderID,
		&messages.ReceiverID,
		&messages.Content,
		&messages.CreatedAt,
	)

	return messages, err

}

func GetMessages(senderID, receiverID int) ([]models.Message, error) {
	query := `
	SELECT id, sender_id, receiver_id, content, created_at
	FROM messages
	WHERE sender_id = $1 AND receiver_id = $2
	ORDER BY created_at DESC
	`
	
	rows, err := database.DB.Query(query, senderID, receiverID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var messages []models.Message
	for rows.Next() {
		var message models.Message
		err := rows.Scan(&message.ID, &message.SenderID, &message.ReceiverID, &message.Content, &message.CreatedAt)
		if err != nil {
			continue
		}
		messages = append(messages, message)
	}
	
	return messages, nil
}


func DeleteMessage(id int) error {
	query := "DELETE FROM messages WHERE id = $1"

	_, err := database.DB.Exec(query, id)

	return err
}