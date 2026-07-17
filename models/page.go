package models

import (
	"database/sql"
	"time"

	"golangapp/database"
)

type CustomPage struct {
	ID        int
	Title     string
	Slug      string
	Content   string
	MetaTitle string
	MetaDesc  string
	Status    string
	ShowInNav bool
	NavOrder  int
	CreatedAt time.Time
	UpdatedAt time.Time
}

func GetCustomPageBySlug(slug string) (*CustomPage, error) {
	p := &CustomPage{}
	row := database.DB.QueryRow(`SELECT id, title, slug, content, meta_title, meta_desc, status, show_in_nav, nav_order, created_at, updated_at FROM custom_pages WHERE slug = ?`, slug)
	var showInNav int
	err := row.Scan(&p.ID, &p.Title, &p.Slug, &p.Content, &p.MetaTitle, &p.MetaDesc, &p.Status, &showInNav, &p.NavOrder, &p.CreatedAt, &p.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	p.ShowInNav = showInNav == 1
	return p, err
}

func GetCustomPageByID(id int) (*CustomPage, error) {
	p := &CustomPage{}
	row := database.DB.QueryRow(`SELECT id, title, slug, content, meta_title, meta_desc, status, show_in_nav, nav_order, created_at, updated_at FROM custom_pages WHERE id = ?`, id)
	var showInNav int
	err := row.Scan(&p.ID, &p.Title, &p.Slug, &p.Content, &p.MetaTitle, &p.MetaDesc, &p.Status, &showInNav, &p.NavOrder, &p.CreatedAt, &p.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	p.ShowInNav = showInNav == 1
	return p, err
}

func GetAllCustomPages() ([]*CustomPage, error) {
	rows, err := database.DB.Query(`SELECT id, title, slug, meta_title, meta_desc, status, show_in_nav, nav_order, created_at, updated_at FROM custom_pages ORDER BY nav_order ASC, created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var pages []*CustomPage
	for rows.Next() {
		p := &CustomPage{}
		var showInNav int
		rows.Scan(&p.ID, &p.Title, &p.Slug, &p.MetaTitle, &p.MetaDesc, &p.Status, &showInNav, &p.NavOrder, &p.CreatedAt, &p.UpdatedAt)
		p.ShowInNav = showInNav == 1
		pages = append(pages, p)
	}
	return pages, nil
}

func GetNavPages() ([]*CustomPage, error) {
	rows, err := database.DB.Query(`SELECT id, title, slug, show_in_nav, nav_order FROM custom_pages WHERE show_in_nav = 1 AND status = 'published' ORDER BY nav_order ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var pages []*CustomPage
	for rows.Next() {
		p := &CustomPage{}
		var showInNav int
		rows.Scan(&p.ID, &p.Title, &p.Slug, &showInNav, &p.NavOrder)
		p.ShowInNav = showInNav == 1
		pages = append(pages, p)
	}
	return pages, nil
}

func CreateCustomPage(title, slug, content, metaTitle, metaDesc, status string, showInNav bool, navOrder int) error {
	nav := 0
	if showInNav {
		nav = 1
	}
	_, err := database.DB.Exec(`INSERT INTO custom_pages (title, slug, content, meta_title, meta_desc, status, show_in_nav, nav_order) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		title, slug, content, metaTitle, metaDesc, status, nav, navOrder)
	return err
}

func UpdateCustomPage(id int, title, slug, content, metaTitle, metaDesc, status string, showInNav bool, navOrder int) error {
	nav := 0
	if showInNav {
		nav = 1
	}
	_, err := database.DB.Exec(`UPDATE custom_pages SET title=?, slug=?, content=?, meta_title=?, meta_desc=?, status=?, show_in_nav=?, nav_order=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`,
		title, slug, content, metaTitle, metaDesc, status, nav, navOrder, id)
	return err
}

func DeleteCustomPage(id int) error {
	_, err := database.DB.Exec(`DELETE FROM custom_pages WHERE id = ?`, id)
	return err
}

func CountCustomPages() int {
	var n int
	database.DB.QueryRow(`SELECT COUNT(*) FROM custom_pages`).Scan(&n)
	return n
}
