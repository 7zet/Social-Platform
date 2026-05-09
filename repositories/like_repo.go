package repositories

import (
	"social-platform/database"
	"social-platform/models"
)

// Like qoshish yoki yaratish
func CreateLike(like models.Like) (int, error) {
	query := "INSERT INTO likes (user_id, post_id) VALUES ($1, $2) RETURNING id"

	var id int
	err:= database.DB.QueryRow(query, like.UserID, like.PostID).Scan(&id)
	return id, err
}

// likeni olib tashlash
func DeleteLike(userID, PostID int)  error {
	query:= "DELETE FROM likes WHERE user_id =$1 AND post_id = $2"
	_, err := database.DB.Exec(query, userID, PostID)
	return err
}
// likelar sonini olish
func GetLikeCount(postID int) (int, error) {
	query := "SELECT COUNT(*) FROM likes WHERE post_id = $1"
	var count int

	err := database.DB.QueryRow(query, postID).Scan(&count)
	return count, err
}
// like bosilganmi?
func isLiked(userID, postID int) (bool, error)  {
	query := "SELECT COUNT(*) FROM like WHERE user_id = $1 AND post_id = $2"
	var count int
	err := database.DB.QueryRow(query, userID, postID).Scan(&count)
	return count>0, err

}