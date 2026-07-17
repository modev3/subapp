package models

import (
	"database/sql"
	"strings"
	"time"

	"golangapp/database"
)

type Article struct {
	ID            int
	Title         string
	Slug          string
	Content       string
	Excerpt       string
	FeaturedImage string
	AuthorID      int
	AuthorName    string
	CategoryID    sql.NullInt64
	CategoryName  string
	CategorySlug  string
	CategoryColor string
	Status        string
	MetaTitle     string
	MetaDesc      string
	OgImage       string
	Views         int
	Tags          []Tag
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type Tag struct {
	ID   int
	Name string
	Slug string
}

func GetPublishedArticles(limit, offset int) ([]*Article, error) {
	rows, err := database.DB.Query(`
		SELECT a.id, a.title, a.slug, a.excerpt, a.featured_image, a.author_id, u.username,
		       a.category_id, COALESCE(c.name,''), COALESCE(c.slug,''), COALESCE(c.color,'#7c3aed'),
		       a.status, a.views, a.created_at, a.updated_at
		FROM articles a
		JOIN users u ON u.id = a.author_id
		LEFT JOIN categories c ON c.id = a.category_id
		WHERE a.status = 'published'
		ORDER BY a.created_at DESC
		LIMIT ? OFFSET ?`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var arts []*Article
	for rows.Next() {
		a := &Article{}
		rows.Scan(&a.ID, &a.Title, &a.Slug, &a.Excerpt, &a.FeaturedImage, &a.AuthorID, &a.AuthorName,
			&a.CategoryID, &a.CategoryName, &a.CategorySlug, &a.CategoryColor,
			&a.Status, &a.Views, &a.CreatedAt, &a.UpdatedAt)
		arts = append(arts, a)
	}
	return arts, nil
}

func GetArticlesByCategorySlug(categorySlug string, limit, offset int) ([]*Article, error) {
	rows, err := database.DB.Query(`
		SELECT a.id, a.title, a.slug, a.excerpt, a.featured_image, a.author_id, u.username,
		       a.category_id, COALESCE(c.name,''), COALESCE(c.slug,''), COALESCE(c.color,'#7c3aed'),
		       a.status, a.views, a.created_at, a.updated_at
		FROM articles a
		JOIN users u ON u.id = a.author_id
		LEFT JOIN categories c ON c.id = a.category_id
		WHERE a.status = 'published' AND c.slug = ?
		ORDER BY a.created_at DESC
		LIMIT ? OFFSET ?`, categorySlug, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var arts []*Article
	for rows.Next() {
		a := &Article{}
		rows.Scan(&a.ID, &a.Title, &a.Slug, &a.Excerpt, &a.FeaturedImage, &a.AuthorID, &a.AuthorName,
			&a.CategoryID, &a.CategoryName, &a.CategorySlug, &a.CategoryColor,
			&a.Status, &a.Views, &a.CreatedAt, &a.UpdatedAt)
		arts = append(arts, a)
	}
	return arts, nil
}

func GetArticleBySlug(slug string) (*Article, error) {
	a := &Article{}
	row := database.DB.QueryRow(`
		SELECT a.id, a.title, a.slug, a.content, a.excerpt, a.featured_image, a.author_id, u.username,
		       a.category_id, COALESCE(c.name,''), COALESCE(c.slug,''), COALESCE(c.color,'#7c3aed'),
		       a.status, a.meta_title, a.meta_desc, a.og_image, a.views, a.created_at, a.updated_at
		FROM articles a
		JOIN users u ON u.id = a.author_id
		LEFT JOIN categories c ON c.id = a.category_id
		WHERE a.slug = ?`, slug)
	err := row.Scan(&a.ID, &a.Title, &a.Slug, &a.Content, &a.Excerpt, &a.FeaturedImage, &a.AuthorID, &a.AuthorName,
		&a.CategoryID, &a.CategoryName, &a.CategorySlug, &a.CategoryColor,
		&a.Status, &a.MetaTitle, &a.MetaDesc, &a.OgImage, &a.Views, &a.CreatedAt, &a.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	// Load tags
	tagRows, _ := database.DB.Query(`SELECT t.id, t.name, t.slug FROM tags t JOIN article_tags at ON at.tag_id = t.id WHERE at.article_id = ?`, a.ID)
	if tagRows != nil {
		defer tagRows.Close()
		for tagRows.Next() {
			var t Tag
			tagRows.Scan(&t.ID, &t.Name, &t.Slug)
			a.Tags = append(a.Tags, t)
		}
	}
	return a, nil
}

func GetArticleByID(id int) (*Article, error) {
	a := &Article{}
	row := database.DB.QueryRow(`
		SELECT a.id, a.title, a.slug, a.content, a.excerpt, a.featured_image, a.author_id, u.username,
		       a.category_id, COALESCE(c.name,''), COALESCE(c.slug,''), COALESCE(c.color,'#7c3aed'),
		       a.status, a.meta_title, a.meta_desc, a.og_image, a.views, a.created_at, a.updated_at
		FROM articles a
		JOIN users u ON u.id = a.author_id
		LEFT JOIN categories c ON c.id = a.category_id
		WHERE a.id = ?`, id)
	err := row.Scan(&a.ID, &a.Title, &a.Slug, &a.Content, &a.Excerpt, &a.FeaturedImage, &a.AuthorID, &a.AuthorName,
		&a.CategoryID, &a.CategoryName, &a.CategorySlug, &a.CategoryColor,
		&a.Status, &a.MetaTitle, &a.MetaDesc, &a.OgImage, &a.Views, &a.CreatedAt, &a.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	// Load tags
	tagRows, _ := database.DB.Query(`SELECT t.id, t.name, t.slug FROM tags t JOIN article_tags at ON at.tag_id = t.id WHERE at.article_id = ?`, a.ID)
	if tagRows != nil {
		defer tagRows.Close()
		for tagRows.Next() {
			var t Tag
			tagRows.Scan(&t.ID, &t.Name, &t.Slug)
			a.Tags = append(a.Tags, t)
		}
	}
	return a, nil
}

func GetAllArticlesAdminPaginated(limit, offset int) ([]*Article, error) {
	rows, err := database.DB.Query(`
		SELECT a.id, a.title, a.slug, a.excerpt, a.featured_image, a.author_id, u.username,
		       a.category_id, COALESCE(c.name,''), COALESCE(c.slug,''), COALESCE(c.color,'#7c3aed'),
		       a.status, a.views, a.created_at, a.updated_at
		FROM articles a
		JOIN users u ON u.id = a.author_id
		LEFT JOIN categories c ON c.id = a.category_id
		ORDER BY a.created_at DESC
		LIMIT ? OFFSET ?`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var arts []*Article
	for rows.Next() {
		a := &Article{}
		rows.Scan(&a.ID, &a.Title, &a.Slug, &a.Excerpt, &a.FeaturedImage, &a.AuthorID, &a.AuthorName,
			&a.CategoryID, &a.CategoryName, &a.CategorySlug, &a.CategoryColor,
			&a.Status, &a.Views, &a.CreatedAt, &a.UpdatedAt)
		arts = append(arts, a)
	}
	return arts, nil
}

func CreateArticle(title, slug, content, excerpt, featuredImage string, authorID int, categoryID *int, status, metaTitle, metaDesc, ogImage string) (int64, error) {
	var catID interface{}
	if categoryID != nil {
		catID = *categoryID
	}
	res, err := database.DB.Exec(`
		INSERT INTO articles (title, slug, content, excerpt, featured_image, author_id, category_id, status, meta_title, meta_desc, og_image)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		title, slug, content, excerpt, featuredImage, authorID, catID, status, metaTitle, metaDesc, ogImage)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func UpdateArticle(id int, title, slug, content, excerpt, featuredImage string, categoryID *int, status, metaTitle, metaDesc, ogImage string) error {
	var catID interface{}
	if categoryID != nil {
		catID = *categoryID
	}
	_, err := database.DB.Exec(`
		UPDATE articles SET title=?, slug=?, content=?, excerpt=?, featured_image=?, category_id=?, status=?,
		meta_title=?, meta_desc=?, og_image=?, updated_at=CURRENT_TIMESTAMP
		WHERE id=?`,
		title, slug, content, excerpt, featuredImage, catID, status, metaTitle, metaDesc, ogImage, id)
	return err
}

func DeleteArticle(id int) error {
	_, err := database.DB.Exec(`DELETE FROM articles WHERE id = ?`, id)
	return err
}

func IncrementViews(id int) {
	database.DB.Exec(`UPDATE articles SET views = views + 1 WHERE id = ?`, id)
}

func CountArticles() int {
	var n int
	database.DB.QueryRow(`SELECT COUNT(*) FROM articles WHERE status='published'`).Scan(&n)
	return n
}

func CountArticlesAll() int {
	var n int
	database.DB.QueryRow(`SELECT COUNT(*) FROM articles`).Scan(&n)
	return n
}

func GetOrCreateTag(name string) (int, error) {
	slug := Slugify(name)
	var id int
	err := database.DB.QueryRow(`SELECT id FROM tags WHERE slug = ?`, slug).Scan(&id)
	if err == sql.ErrNoRows {
		res, err2 := database.DB.Exec(`INSERT INTO tags (name, slug) VALUES (?, ?)`, name, slug)
		if err2 != nil {
			return 0, err2
		}
		lid, _ := res.LastInsertId()
		return int(lid), nil
	}
	return id, err
}

func SetArticleTags(articleID int, tagNames []string) error {
	database.DB.Exec(`DELETE FROM article_tags WHERE article_id = ?`, articleID)
	for _, name := range tagNames {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		tagID, err := GetOrCreateTag(name)
		if err != nil {
			continue
		}
		database.DB.Exec(`INSERT OR IGNORE INTO article_tags (article_id, tag_id) VALUES (?, ?)`, articleID, tagID)
	}
	return nil
}

func Slugify(s string) string {
	s = strings.ToLower(s)
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		} else if r == ' ' || r == '-' || r == '_' {
			b.WriteRune('-')
		}
	}
	slug := strings.Trim(b.String(), "-")
	// Collapse multiple dashes
	for strings.Contains(slug, "--") {
		slug = strings.ReplaceAll(slug, "--", "-")
	}
	return slug
}

func GetRecentArticles(limit int) ([]*Article, error) {
	return GetPublishedArticles(limit, 0)
}

func TotalPublishedArticles() int {
	var n int
	database.DB.QueryRow(`SELECT COUNT(*) FROM articles WHERE status='published'`).Scan(&n)
	return n
}
