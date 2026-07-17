package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"golangapp/middleware"
	"golangapp/models"
	"golangapp/templates"

	"golang.org/x/crypto/bcrypt"
)

func AdminSettings(w http.ResponseWriter, r *http.Request) {
	settings := models.GetAllSettings()
	data := map[string]interface{}{
		"Title":    "Paramètres Généraux",
		"Settings": settings,
	}
	if r.URL.Query().Get("success") == "1" {
		data["Flash"] = "Paramètres enregistrés avec succès."
	}
	templates.Render(w, r, "admin/settings.html", data)
}

func AdminSettingsSave(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	settings := map[string]string{
		"site_name":        r.FormValue("site_name"),
		"site_logo":        r.FormValue("site_logo"),
		"site_favicon":     r.FormValue("site_favicon"),
		"hero_title":       r.FormValue("hero_title"),
		"hero_subtitle":    r.FormValue("hero_subtitle"),
		"custom_head_code": r.FormValue("custom_head_code"),
	}

	if err := models.UpdateSettings(settings); err != nil {
		http.Error(w, "Erreur lors de la sauvegarde : "+err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/admin/settings?success=1", http.StatusSeeOther)
}

func AdminSettingsPassword(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}
	user := middleware.GetUser(r)
	newPass := r.FormValue("new_password")
	if len(newPass) >= 6 {
		hash, _ := bcrypt.GenerateFromPassword([]byte(newPass), 12)
		models.UpdateUserPassword(user.ID, string(hash))
		http.Redirect(w, r, "/admin/settings?success=2", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/admin/settings?error=Mot+de+passe+trop+court", http.StatusSeeOther)
}

func AdminDashboard(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUser(r)
	navPages, _ := models.GetNavPages()
	templates.Render(w, r, "admin/dashboard.html", map[string]interface{}{
		"Title":         "Dashboard Admin",
		"User":          user,
		"NavPages":      navPages,
		"ArticleCount":  models.CountArticlesAll(),
		"CategoryCount": models.CountCategories(),
		"UserCount":     models.CountUsers(),
		"PageCount":     models.CountCustomPages(),
	})
}

// ---- Articles ----

func AdminArticles(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUser(r)

	pageStr := r.URL.Query().Get("page")
	page, _ := strconv.Atoi(pageStr)
	if page < 1 {
		page = 1
	}
	limit := 20
	offset := (page - 1) * limit
	articles, _ := models.GetAllArticlesAdminPaginated(limit, offset)
	total := models.CountArticlesAll()
	totalPages := total / limit
	if total%limit != 0 {
		totalPages++
	}

	navPages, _ := models.GetNavPages()
	templates.Render(w, r, "admin/articles.html", map[string]interface{}{
		"Title":      "Gérer les articles",
		"User":       user,
		"Articles":   articles,
		"NavPages":   navPages,
		"Page":       page,
		"TotalPages": totalPages,
		"Flash":      r.URL.Query().Get("flash"),
	})
}

func AdminArticleNew(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUser(r)
	categories, _ := models.GetAllCategories()
	navPages, _ := models.GetNavPages()
	templates.Render(w, r, "admin/article_edit.html", map[string]interface{}{
		"Title":      "Nouvel article",
		"User":       user,
		"Categories": categories,
		"NavPages":   navPages,
		"Article":    nil,
		"Error":      r.URL.Query().Get("error"),
	})
}

func AdminArticleEdit(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUser(r)
	id, _ := strconv.Atoi(r.PathValue("id"))
	article, err := models.GetArticleByID(id)
	if err != nil || article == nil {
		http.NotFound(w, r)
		return
	}
	categories, _ := models.GetAllCategories()
	navPages, _ := models.GetNavPages()
	templates.Render(w, r, "admin/article_edit.html", map[string]interface{}{
		"Title":      "Modifier: " + article.Title,
		"User":       user,
		"Article":    article,
		"Categories": categories,
		"NavPages":   navPages,
		"Error":      r.URL.Query().Get("error"),
	})
}

func AdminArticleSave(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	user := middleware.GetUser(r)

	idStr := r.PathValue("id")
	title := strings.TrimSpace(r.FormValue("title"))
	slug := strings.TrimSpace(r.FormValue("slug"))
	content := r.FormValue("content")
	excerpt := strings.TrimSpace(r.FormValue("excerpt"))
	featuredImage := strings.TrimSpace(r.FormValue("featured_image"))
	catIDStr := r.FormValue("category_id")
	status := r.FormValue("status")
	metaTitle := strings.TrimSpace(r.FormValue("meta_title"))
	metaDesc := strings.TrimSpace(r.FormValue("meta_desc"))
	ogImage := strings.TrimSpace(r.FormValue("og_image"))
	tagsRaw := strings.TrimSpace(r.FormValue("tags"))

	if title == "" {
		http.Redirect(w, r, r.Referer()+"?error=Le+titre+est+requis", http.StatusFound)
		return
	}
	if slug == "" {
		slug = models.Slugify(title)
	}
	// Add timestamp uniqueness if needed
	if slug == "" {
		slug = fmt.Sprintf("article-%d", time.Now().Unix())
	}

	var catID *int
	if catIDStr != "" && catIDStr != "0" {
		cid, err := strconv.Atoi(catIDStr)
		if err == nil {
			catID = &cid
		}
	}

	var tagNames []string
	if tagsRaw != "" {
		for _, t := range strings.Split(tagsRaw, ",") {
			tagNames = append(tagNames, strings.TrimSpace(t))
		}
	}

	if idStr == "" || idStr == "0" {
		// Create
		articleID, err := models.CreateArticle(title, slug, content, excerpt, featuredImage, user.ID, catID, status, metaTitle, metaDesc, ogImage)
		if err != nil {
			http.Redirect(w, r, "/admin/articles/new?error="+err.Error(), http.StatusFound)
			return
		}
		models.SetArticleTags(int(articleID), tagNames)
	} else {
		// Update
		id, _ := strconv.Atoi(idStr)
		err := models.UpdateArticle(id, title, slug, content, excerpt, featuredImage, catID, status, metaTitle, metaDesc, ogImage)
		if err != nil {
			http.Redirect(w, r, fmt.Sprintf("/admin/articles/%d/edit?error=%s", id, err.Error()), http.StatusFound)
			return
		}
		models.SetArticleTags(id, tagNames)
	}

	http.Redirect(w, r, "/admin/articles?flash=Article+sauvegardé+✓", http.StatusFound)
}

func AdminArticleDelete(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	models.DeleteArticle(id)
	http.Redirect(w, r, "/admin/articles?flash=Article+supprimé", http.StatusFound)
}

// ---- Categories ----

func AdminCategories(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUser(r)
	categories, _ := models.GetAllCategories()
	navPages, _ := models.GetNavPages()
	templates.Render(w, r, "admin/categories.html", map[string]interface{}{
		"Title":      "Gérer les catégories",
		"User":       user,
		"Categories": categories,
		"NavPages":   navPages,
		"Flash":      r.URL.Query().Get("flash"),
		"Error":      r.URL.Query().Get("error"),
	})
}

func AdminCategorySave(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	idStr := r.PathValue("id")
	name := strings.TrimSpace(r.FormValue("name"))
	slug := strings.TrimSpace(r.FormValue("slug"))
	description := r.FormValue("description")
	metaTitle := r.FormValue("meta_title")
	metaDesc := r.FormValue("meta_desc")
	color := r.FormValue("color")
	if color == "" {
		color = "#7c3aed"
	}
	if name == "" {
		http.Redirect(w, r, "/admin/categories?error=Nom+requis", http.StatusFound)
		return
	}
	if slug == "" {
		slug = models.Slugify(name)
	}

	if idStr == "" || idStr == "0" {
		err := models.CreateCategory(name, slug, description, metaTitle, metaDesc, color)
		if err != nil {
			http.Redirect(w, r, "/admin/categories?error="+err.Error(), http.StatusFound)
			return
		}
	} else {
		id, _ := strconv.Atoi(idStr)
		err := models.UpdateCategory(id, name, slug, description, metaTitle, metaDesc, color)
		if err != nil {
			http.Redirect(w, r, "/admin/categories?error="+err.Error(), http.StatusFound)
			return
		}
	}
	http.Redirect(w, r, "/admin/categories?flash=Catégorie+sauvegardée+✓", http.StatusFound)
}

func AdminCategoryDelete(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	models.DeleteCategory(id)
	http.Redirect(w, r, "/admin/categories?flash=Catégorie+supprimée", http.StatusFound)
}

// ---- Custom Pages ----

func AdminPages(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUser(r)
	pages, _ := models.GetAllCustomPages()
	navPages, _ := models.GetNavPages()
	templates.Render(w, r, "admin/pages.html", map[string]interface{}{
		"Title":    "Gérer les pages",
		"User":     user,
		"Pages":    pages,
		"NavPages": navPages,
		"Flash":    r.URL.Query().Get("flash"),
	})
}

func AdminPageNew(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUser(r)
	navPages, _ := models.GetNavPages()
	templates.Render(w, r, "admin/page_edit.html", map[string]interface{}{
		"Title":    "Nouvelle page",
		"User":     user,
		"Page":     nil,
		"NavPages": navPages,
		"Error":    r.URL.Query().Get("error"),
	})
}

func AdminPageEdit(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUser(r)
	id, _ := strconv.Atoi(r.PathValue("id"))
	page, err := models.GetCustomPageByID(id)
	if err != nil || page == nil {
		http.NotFound(w, r)
		return
	}
	navPages, _ := models.GetNavPages()
	templates.Render(w, r, "admin/page_edit.html", map[string]interface{}{
		"Title":    "Modifier: " + page.Title,
		"User":     user,
		"Page":     page,
		"NavPages": navPages,
		"Error":    r.URL.Query().Get("error"),
	})
}

func AdminPageSave(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	idStr := r.PathValue("id")
	title := strings.TrimSpace(r.FormValue("title"))
	slug := strings.TrimSpace(r.FormValue("slug"))
	content := r.FormValue("content")
	metaTitle := r.FormValue("meta_title")
	metaDesc := r.FormValue("meta_desc")
	status := r.FormValue("status")
	showInNav := r.FormValue("show_in_nav") == "1"
	navOrder, _ := strconv.Atoi(r.FormValue("nav_order"))

	if title == "" {
		http.Redirect(w, r, r.Referer()+"?error=Titre+requis", http.StatusFound)
		return
	}
	if slug == "" {
		slug = models.Slugify(title)
	}

	if idStr == "" || idStr == "0" {
		err := models.CreateCustomPage(title, slug, content, metaTitle, metaDesc, status, showInNav, navOrder)
		if err != nil {
			http.Redirect(w, r, "/admin/pages/new?error="+err.Error(), http.StatusFound)
			return
		}
	} else {
		id, _ := strconv.Atoi(idStr)
		err := models.UpdateCustomPage(id, title, slug, content, metaTitle, metaDesc, status, showInNav, navOrder)
		if err != nil {
			http.Redirect(w, r, fmt.Sprintf("/admin/pages/%d/edit?error=%s", id, err.Error()), http.StatusFound)
			return
		}
	}
	http.Redirect(w, r, "/admin/pages?flash=Page+sauvegardée+✓", http.StatusFound)
}

func AdminPageDelete(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	models.DeleteCustomPage(id)
	http.Redirect(w, r, "/admin/pages?flash=Page+supprimée", http.StatusFound)
}

// ---- Users ----

func AdminUsers(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUser(r)
	users, _ := models.GetAllUsers()
	navPages, _ := models.GetNavPages()
	templates.Render(w, r, "admin/users.html", map[string]interface{}{
		"Title":    "Gérer les utilisateurs",
		"User":     user,
		"Users":    users,
		"NavPages": navPages,
		"Flash":    r.URL.Query().Get("flash"),
		"Error":    r.URL.Query().Get("error"),
	})
}

func AdminUserCreate(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	username := strings.TrimSpace(r.FormValue("username"))
	email := strings.TrimSpace(r.FormValue("email"))
	password := r.FormValue("password")
	role := r.FormValue("role")

	if username == "" || email == "" || password == "" {
		http.Redirect(w, r, "/admin/users?error=Tous+les+champs+sont+requis", http.StatusFound)
		return
	}
	if role != "admin" && role != "member" {
		role = "member"
	}

	hash, _ := bcrypt.GenerateFromPassword([]byte(password), 12)
	_, err := models.CreateUser(username, email, string(hash), role)
	if err != nil {
		http.Redirect(w, r, "/admin/users?error=Email+ou+nom+déjà+utilisé", http.StatusFound)
		return
	}
	http.Redirect(w, r, "/admin/users?flash=Utilisateur+créé+✓", http.StatusFound)
}

func AdminUserUpdateRole(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	id, _ := strconv.Atoi(r.PathValue("id"))
	role := r.FormValue("role")
	if role != "admin" && role != "member" {
		http.Redirect(w, r, "/admin/users?flash=Rôle+invalide", http.StatusFound)
		return
	}
	models.UpdateUserRole(id, role)
	http.Redirect(w, r, "/admin/users?flash=Rôle+mis+à+jour+✓", http.StatusFound)
}

func AdminUserDelete(w http.ResponseWriter, r *http.Request) {
	currentUser := middleware.GetUser(r)
	id, _ := strconv.Atoi(r.PathValue("id"))
	if id == currentUser.ID {
		http.Redirect(w, r, "/admin/users?flash=Impossible+de+supprimer+votre+propre+compte", http.StatusFound)
		return
	}
	if id == 1 {
		http.Redirect(w, r, "/admin/users?flash=Impossible+de+supprimer+le+compte+principal", http.StatusFound)
		return
	}
	models.DeleteUser(id)
	http.Redirect(w, r, "/admin/users?flash=Utilisateur+supprimé", http.StatusFound)
}

func AdminUserEdit(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUser(r)
	id, _ := strconv.Atoi(r.PathValue("id"))
	editUser, err := models.GetUserByID(id)
	if err != nil || editUser == nil {
		http.NotFound(w, r)
		return
	}

	navPages, _ := models.GetNavPages()
	templates.Render(w, r, "admin/user_edit.html", map[string]interface{}{
		"Title":    "Modifier Utilisateur",
		"User":     user,
		"EditUser": editUser,
		"NavPages": navPages,
		"Error":    r.URL.Query().Get("error"),
	})
}

func AdminUserSave(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	id, _ := strconv.Atoi(r.PathValue("id"))

	username := strings.TrimSpace(r.FormValue("username"))
	email := strings.TrimSpace(r.FormValue("email"))
	role := r.FormValue("role")
	password := r.FormValue("password")

	editUser, _ := models.GetUserByID(id)
	if editUser == nil {
		http.NotFound(w, r)
		return
	}

	if id != 1 {
		if username == "" || email == "" {
			http.Redirect(w, r, fmt.Sprintf("/admin/users/%d/edit?error=Nom+et+email+requis", id), http.StatusFound)
			return
		}
		if role != "admin" && role != "member" {
			role = "member"
		}
		models.UpdateUser(id, username, email, role)
	}

	if password != "" && len(password) >= 6 {
		hash, _ := bcrypt.GenerateFromPassword([]byte(password), 12)
		models.UpdateUserPassword(id, string(hash))
	}

	http.Redirect(w, r, "/admin/users?flash=Utilisateur+mis+à+jour+✓", http.StatusFound)
}
