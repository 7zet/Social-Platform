package repositories

import (
	"social-platform/database"
	"social-platform/models"
)


func CreateComment(comment models.Comment) (int, error) {
	query := `
	INSERT INTO comments (user_id, post_id, content)
	VALUES ($1, $2, $3)
	RETURNING id
	`
	var id int

	err := database.DB.QueryRow(query, comment.UserID, comment.PostID, comment.Content).Scan(&id)

	return id, err
}


func GetCommentByPostID(id int) (models.Comment, error) {

	query := `
	SELECT id, user_id, post_id, content, created_at
	FROM comments
	WHERE id = $1
	`

	var comment models.Comment

	err := database.DB.QueryRow(query, id).Scan(
		&comment.ID, 
		&comment.UserID, 
		&comment.PostID, 
		&comment.Content, 
		&comment.CreatedAt)
	return comment, err
}

func DeleteComment(id int) error {
	query:=`
	DELETE FROM comments WHERE id= $1
	`

	
	_, err:= database.DB.Exec(query, id)
	return err
}