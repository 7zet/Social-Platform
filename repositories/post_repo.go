package repositories

import (
	"social-platform/database"
	"social-platform/models"
)

// Post yaratish funksiyasi
func CreatePost(post models.Post) (int, error) {
	query := "INSERT INTO posts (user_id, content) VALUES ($1, $2) RETURNING id"
	var id int
	err := database.DB.QueryRow(query, post.UserID, post.Content).Scan(&id)
	return id, err
	
}




// Hamma Postni olish funksiyasi
func GetAllPosts() ([]models.Post, error) {
	query := "SELECT id, user_id, content, created_at FROM posts ORDER BY created_at DESC"
	rows, err := database.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []models.Post

	for rows.Next() {
		var post models.Post
		err := rows.Scan(&post.ID, &post.UserID, &post.Content, &post.CreatedAt)

		if err != nil {
			continue
		}
		posts = append(posts, post)
	}
	return posts, nil
}



// Postni ID bilan olish funksiyasi
func GetPostByID(id int) (models.Post, error) {
	query := "SELECT id, user_id, content, created_at FROM posts WHERE id = $1"

	var post models.Post
	err := database.DB.QueryRow(query, id).Scan(&post.ID, &post.UserID, &post.Content, &post.CreatedAt)
	return post, err
}


// Postni ID bilan o'chirish funksiyasi
func DeletePostByID(id int)  error {
	query := "DELETE FROM posts WHERE id = $1"
	_, err := database.DB.Exec(query, id)
	return err
}

