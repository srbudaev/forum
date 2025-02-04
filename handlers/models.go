package handlers

import (
	"time"
)

type User struct {
	ID           int64  
	Email        string 
	Username     string 
	PasswordHash string 
	IsAdmin      bool   
}

type Post struct {
	ID           int64     
	UserID       int64     
	Username     string    
	Title        string    
	Content      string    
	CreatedAt    time.Time 
	Categories   []string  
	Likes        int       
	Dislikes     int       
	UserLiked    bool      
	UserDisliked bool      
	Comments     []Comment 
	CommentCount int       
}

type Category struct {
	ID          int64  
	Name        string 
	Description string 
	PostCount   int    
}

type Comment struct {
	ID           int64     
	PostID       int64     
	UserID       int64     
	Username     string    
	Content      string    
	CreatedAt    time.Time 
	Likes        int       
	Dislikes     int       
	UserLiked    bool      
	UserDisliked bool      
}

type TemplateData struct {
	Title            string
	User             *User
	Post             *Post
	Posts            []Post
	Categories       []Category
	Category         *Category
	Error            string
	SelectedCategory int64
	ShowMyPosts      bool
	ShowLikedPosts   bool
	Comments         []Comment
}
