package handlers

import (
	"database/sql"
	"html/template"
	"log"
	"net/http"
	"strings"
	"time"
)

type Handler struct {
	db        *sql.DB
	templates *template.Template
}

// this will create a new handler which contains the database and the templates
func NewHandler(db *sql.DB) *Handler {
	//creating a new template with the timezone function
	funcMap := template.FuncMap{
		"timezone": func(name string) *time.Location {
			//loads the timezone by name
			loc, err := time.LoadLocation(name)
			if err != nil {
				//if doesn't exist, then we will use UTC
				return time.UTC
			}
			return loc //returns the timezone
		},
	}

	//parsing the templates from the templates folder and adding the function map
	tmpl := template.Must(template.New("").Funcs(funcMap).ParseGlob("templates/*.html"))
	//returning the handler with the database and the templates
	return &Handler{
		db:        db,
		templates: tmpl,
	}
}

// func (h *Handler) Home(w http.ResponseWriter, r *http.Request) {
// 	if r.URL.Path != "/" {
// 		http.NotFound(w, r)
// 		return
// 	}

// 	user := h.GetSessionUser(r)

// 	// Получаем значения фильтров из URL
// 	selectedCategory, _ := strconv.ParseInt(r.URL.Query().Get("category"), 10, 64)
// 	showMyPosts := r.URL.Query().Get("my_posts") == "true"
// 	showLikedPosts := r.URL.Query().Get("liked_posts") == "true"

// 	// Получаем посты с учетом фильтров
// 	posts, err := h.GetPosts(w, r)
// 	if err != nil {
// 		http.Error(w, "Error loading posts", http.StatusInternalServerError)
// 		return
// 	}

// 	categories, err := h.getCategories()
// 	if err != nil {
// 		http.Error(w, "Error loading categories", http.StatusInternalServerError)
// 		return
// 	}

// 	data := &TemplateData{
// 		Title:            "Home",
// 		User:             user,
// 		Posts:            posts,
// 		Categories:       categories,
// 		SelectedCategory: selectedCategory,
// 		ShowMyPosts:      showMyPosts,
// 		ShowLikedPosts:   showLikedPosts,
// 	}

// 	if err := h.templates.ExecuteTemplate(w, "index.html", data); err != nil {
// 		http.Error(w, "Error rendering template", http.StatusInternalServerError)
// 	}
// }

// this function will get the categories from the database
func (h *Handler) getCategories() ([]Category, error) {
	//this will query the database to get the categories
	rows, err := h.db.Query(`
		SELECT c.id, c.name, c.description, 
		       COUNT(pc.post_id) as post_count 
		FROM categories c
		LEFT JOIN post_categories pc ON c.id = pc.category_id
		GROUP BY c.id, c.name, c.description
		ORDER BY c.name
	`)
	if err != nil {
		return nil, err
	}
	//this will close the rows after the function ends
	defer rows.Close()

	//iterating the results and adding them to the categories slice
	var categories []Category
	for rows.Next() {
		var cat Category
		if err := rows.Scan(&cat.ID, &cat.Name, &cat.Description, &cat.PostCount); err != nil {
			return nil, err
		}
		categories = append(categories, cat)
	}
	return categories, nil //returning all the received categories
}

func (h *Handler) GetPost(w http.ResponseWriter, r *http.Request) {
	// Получаем ID поста из URL
	postID := strings.TrimPrefix(r.URL.Path, "/post/")
	if postID == "" {
		log.Printf("Empty post ID")
		http.Error(w, "Invalid post ID", http.StatusBadRequest)
		return
	}
	log.Printf("Getting post with ID: %s", postID)
	var post Post
	err := h.db.QueryRow(`
		SELECT p.id, p.user_id, p.title, p.content, p.created_at,
			   u.username,
			   COUNT(DISTINCT CASE WHEN r.type = 'like' THEN r.id END) as likes,
			   COUNT(DISTINCT CASE WHEN r.type = 'dislike' THEN r.id END) as dislikes
		FROM posts p
		JOIN users u ON p.user_id = u.id
		LEFT JOIN reactions r ON p.id = r.post_id
		WHERE p.id = ?
		GROUP BY p.id, p.user_id, p.title, p.content, p.created_at, u.username
	`, postID).Scan(
		&post.ID, &post.UserID, &post.Title, &post.Content, &post.CreatedAt,
		&post.Username, &post.Likes, &post.Dislikes,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Printf("Post not found: %s", postID)
			http.Error(w, "Post not found", http.StatusNotFound)
		} else {
			log.Printf("Database error: %v", err)
			http.Error(w, "Database error", http.StatusInternalServerError)
		}
		return
	}
	// Получаем категории поста
	post.Categories, err = h.getPostCategories(post.ID)
	if err != nil {
		log.Printf("Error getting categories: %v", err)
		http.Error(w, "Error loading categories", http.StatusInternalServerError)
		return
	}
	// Получаем комментарии к посту
	log.Printf("Getting comments for post %s", postID)
	var comments []Comment
	rows, err := h.db.Query(`
		SELECT c.id, c.user_id, c.content, c.created_at, c.username,
			   COUNT(CASE WHEN r.type = 'like' THEN 1 END) as likes,
			   COUNT(CASE WHEN r.type = 'dislike' THEN 1 END) as dislikes
		FROM comments c
		LEFT JOIN reactions r ON c.id = r.comment_id
		WHERE c.post_id = ?
		GROUP BY c.id, c.user_id, c.content, c.created_at, c.username
		ORDER BY c.created_at DESC
	`, postID)
	if err != nil {
		log.Printf("Error getting comments: %v", err)
	} else {
		defer rows.Close()
		for rows.Next() {
			var c Comment
			err := rows.Scan(&c.ID, &c.UserID, &c.Content, &c.CreatedAt, &c.Username, &c.Likes, &c.Dislikes)
			if err != nil {
				log.Printf("Error scanning comment: %v", err)
				continue
			}
			comments = append(comments, c)
		}
		log.Printf("Found %d comments for post %s", len(comments), postID)
	}
	// Проверяем, существует ли пост
	var exists bool
	err = h.db.QueryRow("SELECT EXISTS(SELECT 1 FROM posts WHERE id = ?)", postID).Scan(&exists)
	if err != nil {
		log.Printf("Error checking post existence: %v", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	if !exists {
		log.Printf("Post %s does not exist", postID)
		http.Error(w, "Post not found", http.StatusNotFound)
		return
	}
	data := &TemplateData{
		Title:    post.Title,
		User:     h.GetSessionUser(r),
		Post:     &post,
		Comments: comments,
	}
	if err := h.templates.ExecuteTemplate(w, "post.html", data); err != nil {
		log.Printf("Template error: %v", err)
		http.Error(w, "Error rendering page", http.StatusInternalServerError)
	}
}

// function that will get the posts from the database
func (h *Handler) GetPosts(w http.ResponseWriter, r *http.Request) ([]Post, error) {
	query := `
		SELECT DISTINCT p.id, p.user_id, p.title, p.content, p.created_at,
			   p.username,
			   COUNT(DISTINCT CASE WHEN r.type = 'like' THEN r.id END) as likes,
			   COUNT(DISTINCT CASE WHEN r.type = 'dislike' THEN r.id END) as dislikes
		FROM posts p
		LEFT JOIN reactions r ON p.id = r.post_id
		LEFT JOIN post_categories pc ON p.id = pc.post_id
	`
	//collecting the conditions and the arguments
	var conditions []string
	var args []interface{}

	//if there is a category filter, then we will add it to the conditions
	categoryID := r.URL.Query().Get("category")
	if categoryID != "" {
		conditions = append(conditions, "EXISTS (SELECT 1 FROM post_categories pc2 WHERE pc2.post_id = p.id AND pc2.category_id = ?)")
		args = append(args, categoryID)
	}

	//if the user wants to see only their posts, then we will add the condition
	if r.URL.Query().Get("my_posts") == "true" {
		user := h.GetSessionUser(r)
		if user != nil {
			conditions = append(conditions, "p.user_id = ?")
			args = append(args, user.ID)
		}
	}

	//if the user wants to see only the liked posts, then we will add the condition
	if r.URL.Query().Get("liked_posts") == "true" {
		user := h.GetSessionUser(r)
		if user != nil {
			conditions = append(conditions, "EXISTS (SELECT 1 FROM reactions r2 WHERE r2.post_id = p.id AND r2.user_id = ? AND r2.type = 'like')")
			args = append(args, user.ID)
		}
	}

	//if there are conditions, then we will add them to the query
	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	//grouping the results by the post id and ordering them by the creation date
	query += `
		GROUP BY p.id, p.user_id, p.title, p.content, p.created_at, p.username
		ORDER BY p.created_at DESC
	`

	//executing the query with the arguments
	rows, err := h.db.Query(query, args...)
	if err != nil {
		log.Printf("Error querying posts: %v", err)
		return nil, err
	}
	defer rows.Close()

	//iterating the results and adding them to the posts slice
	var posts []Post
	for rows.Next() {
		var post Post
		err := rows.Scan(
			&post.ID,
			&post.UserID,
			&post.Title,
			&post.Content,
			&post.CreatedAt,
			&post.Username,
			&post.Likes,
			&post.Dislikes,
		)
		if err != nil {
			log.Printf("Error scanning post: %v", err)
			continue
		}

		// // Получаем категории для поста
		// post.Categories, err = h.getPostCategories(post.ID)
		// if err != nil {
		// 	log.Printf("Error getting categories for post %d: %v", post.ID, err)
		// 	continue
		// }

		//adding the post to the posts slice
		posts = append(posts, post)
	}

	//checking if there was an error while iterating the results
	if err = rows.Err(); err != nil {
		log.Printf("Error iterating posts: %v", err)
		return nil, err
	}

	return posts, nil //returning all the posts
}

// function that will get the categories for a certain post
func (h *Handler) getPostCategories(postID int64) ([]string, error) {
	//querying the database to get the categories for the post
	rows, err := h.db.Query(`
		SELECT c.name
		FROM categories c
		JOIN post_categories pc ON c.id = pc.category_id
		WHERE pc.post_id = ?
	`, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	//iterating the results and adding them to the categories slice
	var categories []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		categories = append(categories, name)
	}
	return categories, nil //returning all the categories
}

func (h *Handler) Rules(w http.ResponseWriter, r *http.Request) {
	//this will execute the rules template
	data := &TemplateData{
		Title: "Forum Rules",
		User:  h.GetSessionUser(r),
	}
	h.templates.ExecuteTemplate(w, "rules.html", data)
}

// // this function will display the categories page
// func (h *Handler) Categories(w http.ResponseWriter, r *http.Request) {
// 	//collecting the categories from the database
// 	categories, err := h.getCategories()
// 	if err != nil {
// 		http.Error(w, "Error loading categories", http.StatusInternalServerError)
// 		return
// 	}

// 	//creating the data for the template
// 	data := &TemplateData{
// 		Title:      "Categories",
// 		User:       h.GetSessionUser(r),
// 		Categories: categories,
// 	}

// 	//executing the categories template
// 	h.templates.ExecuteTemplate(w, "index.html", data)
// }
