package handlers

import (
	"net/http"
	"strconv"

	"golangapp/middleware"
	"golangapp/models"
	"golangapp/templates"
)

func BlogIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	articles, _ := models.GetPublishedArticles(9, 0)
	categories, _ := models.GetAllCategories()
	navPages, _ := models.GetNavPages()

	templates.Render(w, r, "blog/index.html", map[string]interface{}{
		"Title":      "Accueil — Mon Blog",
		"MetaDesc":   "Découvrez nos derniers articles, tutoriels et actualités.",
		"Articles":   articles,
		"Categories": categories,
		"NavPages":   navPages,
		"Active":     "home",
	})
}

func BlogList(w http.ResponseWriter, r *http.Request) {
	pageStr := r.URL.Query().Get("page")
	page, _ := strconv.Atoi(pageStr)
	if page < 1 {
		page = 1
	}
	limit := 9
	offset := (page - 1) * limit

	articles, _ := models.GetPublishedArticles(limit, offset)
	total := models.TotalPublishedArticles()
	categories, _ := models.GetAllCategories()
	navPages, _ := models.GetNavPages()

	totalPages := (total + limit - 1) / limit

	templates.Render(w, r, "blog/list.html", map[string]interface{}{
		"Title":      "Blog",
		"MetaDesc":   "Tous les articles du blog.",
		"Articles":   articles,
		"Categories": categories,
		"NavPages":   navPages,
		"Page":       page,
		"TotalPages": totalPages,
		"Total":      total,
		"Active":     "blog",
	})
}

func BlogArticle(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	article, err := models.GetArticleBySlug(slug)
	if err != nil || article == nil || article.Status != "published" {
		http.NotFound(w, r)
		return
	}

	models.IncrementViews(article.ID)

	categories, _ := models.GetAllCategories()
	navPages, _ := models.GetNavPages()
	recent, _ := models.GetRecentArticles(5)

	metaTitle := article.MetaTitle
	if metaTitle == "" {
		metaTitle = article.Title
	}
	metaDesc := article.MetaDesc
	if metaDesc == "" {
		metaDesc = article.Excerpt
	}

	templates.Render(w, r, "blog/article.html", map[string]interface{}{
		"Title":      metaTitle + " — Mon Blog",
		"MetaTitle":  metaTitle,
		"MetaDesc":   metaDesc,
		"OgImage":    article.OgImage,
		"Article":    article,
		"Categories": categories,
		"NavPages":   navPages,
		"Recent":     recent,
		"Canonical":  "/article/" + article.Slug,
	})
}

func BlogCategory(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	cat, err := models.GetCategoryBySlug(slug)
	if err != nil || cat == nil {
		http.NotFound(w, r)
		return
	}

	pageStr := r.URL.Query().Get("page")
	page, _ := strconv.Atoi(pageStr)
	if page < 1 {
		page = 1
	}
	limit := 9
	offset := (page - 1) * limit

	articles, _ := models.GetArticlesByCategorySlug(slug, limit, offset)
	categories, _ := models.GetAllCategories()
	navPages, _ := models.GetNavPages()

	templates.Render(w, r, "blog/category.html", map[string]interface{}{
		"Title":      cat.Name + " — Mon Blog",
		"MetaDesc":   cat.MetaDesc,
		"Category":   cat,
		"Articles":   articles,
		"Categories": categories,
		"NavPages":   navPages,
		"Page":       page,
	})
}

func MemberDashboard(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUser(r)
	navPages, _ := models.GetNavPages()
	templates.Render(w, r, "member/dashboard.html", map[string]interface{}{
		"Title":    "Mon espace",
		"User":     user,
		"NavPages": navPages,
	})
}

func CustomPageView(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	page, err := models.GetCustomPageBySlug(slug)
	if err != nil || page == nil || page.Status != "published" {
		http.NotFound(w, r)
		return
	}
	navPages, _ := models.GetNavPages()
	metaTitle := page.MetaTitle
	if metaTitle == "" {
		metaTitle = page.Title
	}
	templates.Render(w, r, "blog/custom_page.html", map[string]interface{}{
		"Title":     metaTitle + " — Mon Blog",
		"MetaDesc":  page.MetaDesc,
		"Page":      page,
		"NavPages":  navPages,
		"Canonical": "/p/" + page.Slug,
	})
}
