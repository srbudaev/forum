package handlers

import (
	"log"
	"net/http"
	"strconv"
)

// this function will handle the category page
func (h *Handler) CategoryHandler(w http.ResponseWriter, r *http.Request) {
	//getting the category ID from the URL
	categoryIDStr := r.URL.Path[len("/category/"):]
	log.Printf("Accessing category with ID: %s", categoryIDStr)

	//it will check if the category ID is empty
	if categoryIDStr == "" {
		log.Printf("Empty category ID")
		http.Error(w, "Category not found", http.StatusNotFound)
		return
	}

	//parsing the category ID from the string to an integer
	categoryID, err := strconv.ParseInt(categoryIDStr, 10, 64)
	if err != nil {
		log.Printf("Invalid category ID: %v", err)
		http.Error(w, "Invalid category ID", http.StatusBadRequest)
		return
	}

	//getting the category from the database
	var category Category
	err = h.db.QueryRow("SELECT id, name, description FROM categories WHERE id = ?", categoryID).
		Scan(&category.ID, &category.Name, &category.Description)
	if err != nil {
		log.Printf("Error getting category: %v", err)
		http.Error(w, "Category not found", http.StatusNotFound)
		return
	}
	log.Printf("Found category: %s", category.Name)

	//creating a query to get the posts in the category
	query := `
		SELECT p.id, p.title, p.content, p.username, p.created_at, p.user_id,
			   p.likes, p.dislikes, c.name as category_name,
			   COUNT(DISTINCT cm.id) as comment_count
		FROM posts p
		INNER JOIN post_categories pc ON p.id = pc.post_id
		INNER JOIN categories c ON pc.category_id = c.id
		LEFT JOIN comments cm ON p.id = cm.post_id
		WHERE c.id = ?
		GROUP BY p.id, p.title, p.content, p.username, p.created_at, p.user_id,
				 p.likes, p.dislikes, c.name
		ORDER BY p.created_at DESC
	`
	//starting the query
	rows, err := h.db.Query(query, categoryID)
	if err != nil {
		log.Printf("Error getting posts: %v", err)
		http.Error(w, "Error loading posts", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	//iterating the results and adding them to the posts slice
	var posts []Post
	for rows.Next() {
		var p Post
		var categoryName string
		err := rows.Scan(
			&p.ID, &p.Title, &p.Content, &p.Username, &p.CreatedAt, &p.UserID,
			&p.Likes, &p.Dislikes, &categoryName, &p.CommentCount,
		)
		if err != nil {
			log.Printf("Error scanning post: %v", err)
			continue
		}
		p.Categories = []string{categoryName}
		posts = append(posts, p)
	}
	log.Printf("Found %d posts in category", len(posts))

	//rendering the category page
	data := TemplateData{
		Posts:    posts,
		Category: &category,
	}

	//executing the template
	if err := h.templates.ExecuteTemplate(w, "category.html", data); err != nil {
		log.Printf("Template error: %v", err)
		http.Error(w, "Error rendering page", http.StatusInternalServerError)
	}
}

// this function will handle the home page
func (h *Handler) HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	//getting the categories
	categories, err := h.getCategories()
	if err != nil {
		log.Printf("Error getting categories: %v", err)
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}

	//getting the user
	user := h.GetSessionUser(r)

	data := TemplateData{
		User:       user,
		Categories: categories,
	}

	// //getting the selected category
	// categoryIDStr := r.URL.Query().Get("category")
	// var selectedCategoryID int64
	// if categoryIDStr != "" {
	// 	selectedCategoryID, err = strconv.ParseInt(categoryIDStr, 10, 64)
	// 	if err != nil {
	// 		log.Printf("Invalid category ID: %v", err)
	// 		selectedCategoryID = 0
	// 	}
	// }

	// showMyPosts := r.URL.Query().Get("my_posts") == "true"
	// showLikedPosts := r.URL.Query().Get("liked_posts") == "true"

	// //getting the posts
	// posts, err := h.GetPosts(w, r)
	// if err != nil {
	// 	log.Printf("Error getting posts: %v", err)
	// 	http.Error(w, "Server error", http.StatusInternalServerError)
	// 	return
	// }

	// // reaction from the user
	// if user != nil {
	// 	for i := range posts {
	// 		var reactionType string
	// 		err := h.db.QueryRow(`
	// 			SELECT type FROM reactions 
	// 			WHERE user_id = ? AND post_id = ?`,
	// 			user.ID, posts[i].ID,
	// 		).Scan(&reactionType)

	// 		if err == nil {
	// 			posts[i].UserLiked = reactionType == "like"
	// 			posts[i].UserDisliked = reactionType == "dislike"
	// 		}
	// 	}
	// }

	// data := TemplateData{
	// 	User:             user,
	// 	Posts:            posts,
	// 	Categories:       categories,
	// 	SelectedCategory: selectedCategoryID,
	// 	ShowMyPosts:      showMyPosts,
	// 	ShowLikedPosts:   showLikedPosts,
	// }

	if err := h.templates.ExecuteTemplate(w, "index.html", data); err != nil {
		log.Printf("Template error: %v", err)
		http.Error(w, "Error rendering page", http.StatusInternalServerError)
	}
}
