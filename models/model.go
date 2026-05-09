package models

type User struct {
	ID int `json:"id"`
	Username string `json:"username"`
	Email string `json:"email"`
	Password string `json:"-"`
	Coins int `json:"coins"`
	// Bio string
	// Is_Online bool

}

type Post struct {
	ID 		int `json:"id"`
	UserID  int `json:"user_id"`
	Content string `json:"content"`
	CreatedAt string `json:"created_at"` 
}

type Like struct {
	ID int `json:"id"`
	UserID int `json:"user_id"`
	PostID int `json:"post_id"`
}

type Comment struct {
	ID int `json:"id"`
	UserID int `json:"user_id"`
	PostID int `json:"post_id"`
	Content string `json:"content"`
	CreatedAt string `json:"created_at"`
}

type Message struct {
	ID int `json:"id"`
	SenderID int `json:"sender_id"`
	ReceiverID int `json:"receiver_id"`
	Content string `json:"content"`
	CreatedAt string `json:"created_at"`
}

// type Coin struct {
// 	ID int `json:"id"`
// 	UserID int `json:"user_id"`
// 	Amount int `json:"amount"`
// 	Type string `json:"type"`
// 	CreatedAt string `json:"created_at"`
// }