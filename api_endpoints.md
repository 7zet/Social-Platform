# Social Platform API Endpoints

## Users
- POST /register - username, email, password
- POST /login - email, password → token
- GET /users/:id - user info

## Posts
- POST /posts - user_id, content
- GET /posts - barcha posts
- GET /posts/:id - bitta post
- DELETE /posts/:id - o'chirish

## Likes
- POST /likes - user_id, post_id
- DELETE /likes/:post_id - like o'chirish
- GET /posts/:id/likes - post'ning like soni

## Comments
- POST /comments - user_id, post_id, content
- GET /posts/:id/comments - post'ning comments
- DELETE /comments/:id - comment o'chirish

## Messages (Chat)
- POST /messages - sender_id, receiver_id, content
- GET /messages/:user_id - barcha messages

## Coins
- GET /users/:id/coins - coins soni
- POST /users/:id/coins/add - coin qo'shish (admin)

---

Priority: Posts, Likes, Comments first. Messages/Coins after.
