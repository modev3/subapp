package models

import (
	"database/sql"
	"time"

	"golangapp/database"
)

type Category struct {
	ID           int
	Name         string
	Slug         string
	Description  string
	MetaTitle    string
	MetaDesc     string
	Color        string
	ArticleCount int
	CreatedAt    time.Time
}

func GetAllCategories() ([]*Category, error) {
	rows, err := database.DB.Query(`
		SELECT c.id, c.name, c.slug, c.description, c.meta_title, c.meta_desc, c.color, c.created_at,
		       COUNT(a.id) as article_count
		FROM categories c
		LEFT JOIN articles a ON a.category_id = c.id AND a.status = 'published'
		GROUP BY c.id
		ORDER BY c.name ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var cats []*Category
	for rows.Next() {
		c := &Category{}
		rows.Scan(&c.ID, &c.Name, &c.Slug, &c.Description, &c.MetaTitle, &c.MetaDesc, &c.Color, &c.CreatedAt, &c.ArticleCount)
		cats = append(cats, c)
	}
	return cats, nil
}

func GetCategoryBySlug(slug string) (*Category, error) {
	c := &Category{}
	row := database.DB.QueryRow(`SELECT id, name, slug, description, meta_title, meta_desc, color, created_at FROM categories WHERE slug = ?`, slug)
	err := row.Scan(&c.ID, &c.Name, &c.Slug, &c.Description, &c.MetaTitle, &c.MetaDesc, &c.Color, &c.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return c, err
}

func GetCategoryByID(id int) (*Category, error) {
	c := &Category{}
	row := database.DB.QueryRow(`SELECT id, name, slug, description, meta_title, meta_desc, color, created_at FROM categories WHERE id = ?`, id)
	err := row.Scan(&c.ID, &c.Name, &c.Slug, &c.Description, &c.MetaTitle, &c.MetaDesc, &c.Color, &c.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return c, err
}

func CreateCategory(name, slug, description, metaTitle, metaDesc, color string) error {
	_, err := database.DB.Exec(`INSERT INTO categories (name, slug, description, meta_title, meta_desc, color) VALUES (?, ?, ?, ?, ?, ?)`,
		name, slug, description, metaTitle, metaDesc, color)
	return err
}

func UpdateCategory(id int, name, slug, description, metaTitle, metaDesc, color string) error {
	_, err := database.DB.Exec(`UPDATE categories SET name=?, slug=?, description=?, meta_title=?, meta_desc=?, color=? WHERE id=?`,
		name, slug, description, metaTitle, metaDesc, color, id)
	return err
}

func DeleteCategory(id int) error {
	_, err := database.DB.Exec(`DELETE FROM categories WHERE id = ?`, id)
	return err
}

func CountCategories() int {
	var n int
	database.DB.QueryRow(`SELECT COUNT(*) FROM categories`).Scan(&n)
	return n
}
