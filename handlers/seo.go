package handlers

import (
	"fmt"
	"net/http"
	"time"

	"golangapp/models"
)

func SitemapXML(w http.ResponseWriter, r *http.Request) {
	baseURL := "http://" + r.Host

	articles, _ := models.GetPublishedArticles(1000, 0)
	categories, _ := models.GetAllCategories()
	pages, _ := models.GetAllCustomPages()

	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	fmt.Fprint(w, `<?xml version="1.0" encoding="UTF-8"?>`)
	fmt.Fprint(w, "\n<urlset xmlns=\"http://www.sitemaps.org/schemas/sitemap/0.9\">")

	// Static pages
	staticURLs := []struct {
		loc      string
		priority string
		freq     string
	}{
		{"/", "1.0", "daily"},
		{"/blog", "0.9", "daily"},
	}
	for _, u := range staticURLs {
		fmt.Fprintf(w, "\n  <url><loc>%s%s</loc><changefreq>%s</changefreq><priority>%s</priority></url>",
			baseURL, u.loc, u.freq, u.priority)
	}

	// Articles
	for _, a := range articles {
		fmt.Fprintf(w, "\n  <url><loc>%s/article/%s</loc><lastmod>%s</lastmod><changefreq>weekly</changefreq><priority>0.8</priority></url>",
			baseURL, a.Slug, a.UpdatedAt.Format(time.RFC3339))
	}

	// Categories
	for _, c := range categories {
		fmt.Fprintf(w, "\n  <url><loc>%s/categorie/%s</loc><changefreq>weekly</changefreq><priority>0.7</priority></url>",
			baseURL, c.Slug)
	}

	// Custom pages
	for _, p := range pages {
		if p.Status == "published" {
			fmt.Fprintf(w, "\n  <url><loc>%s/p/%s</loc><lastmod>%s</lastmod><changefreq>monthly</changefreq><priority>0.6</priority></url>",
				baseURL, p.Slug, p.UpdatedAt.Format(time.RFC3339))
		}
	}

	fmt.Fprint(w, "\n</urlset>")
}

func RobotsTxt(w http.ResponseWriter, r *http.Request) {
	baseURL := "http://" + r.Host
	w.Header().Set("Content-Type", "text/plain")
	fmt.Fprintf(w, "User-agent: *\nAllow: /\nDisallow: /admin/\nDisallow: /member/\nSitemap: %s/sitemap.xml\n", baseURL)
}
