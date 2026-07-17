package main

import (
	"log"
	"net/http"
	"os"

	"golangapp/database"
	"golangapp/handlers"
	"golangapp/middleware"
	"golangapp/models"

	"golang.org/x/crypto/bcrypt"
)

func withLogin(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		middleware.RequireLogin(http.HandlerFunc(h)).ServeHTTP(w, r)
	}
}

func withAdmin(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		middleware.RequireAdmin(http.HandlerFunc(h)).ServeHTTP(w, r)
	}
}

func main() {
	// Init database
	database.Init()

	// Seed hardcoded admin if missing
	users, _ := models.GetAllUsers()
	if len(users) == 0 {
		hash, _ := bcrypt.GenerateFromPassword([]byte("admin123"), 12)
		models.CreateUser("Admin", "admin@blog.com", string(hash), "admin")
		log.Println("🔑 Compte Administrateur par défaut sécurisé créé (admin@blog.com / admin123)")
	}

	mux := http.NewServeMux()

	// Static files
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	mux.Handle("GET /uploads/", http.StripPrefix("/uploads/", http.FileServer(http.Dir("static/uploads"))))

	// SEO
	mux.HandleFunc("GET /sitemap.xml", handlers.SitemapXML)
	mux.HandleFunc("GET /robots.txt", handlers.RobotsTxt)

	// Auth
	mux.HandleFunc("GET /login", handlers.LoginGET)
	mux.HandleFunc("POST /login", handlers.LoginPOST)
	mux.HandleFunc("GET /logout", handlers.Logout)
	mux.HandleFunc("POST /logout", handlers.Logout)

	// Blog (public)
	mux.HandleFunc("GET /", handlers.BlogIndex)
	mux.HandleFunc("GET /blog", handlers.BlogList)
	mux.HandleFunc("GET /article/{slug}", handlers.BlogArticle)
	mux.HandleFunc("GET /categorie/{slug}", handlers.BlogCategory)
	mux.HandleFunc("GET /p/{slug}", handlers.CustomPageView)

	// Member (requires login)
	mux.HandleFunc("GET /member", withLogin(handlers.MemberDashboard))

	// Admin (requires admin)
	mux.HandleFunc("GET /admin", withAdmin(handlers.AdminDashboard))
	mux.HandleFunc("GET /admin/settings", withAdmin(handlers.AdminSettings))
	mux.HandleFunc("POST /admin/settings/save", withAdmin(handlers.AdminSettingsSave))
	mux.HandleFunc("POST /admin/settings/password", withAdmin(handlers.AdminSettingsPassword))
	mux.HandleFunc("GET /admin/articles", withAdmin(handlers.AdminArticles))
	mux.HandleFunc("GET /admin/articles/new", withAdmin(handlers.AdminArticleNew))
	mux.HandleFunc("GET /admin/articles/{id}/edit", withAdmin(handlers.AdminArticleEdit))
	mux.HandleFunc("POST /admin/articles/{id}/save", withAdmin(handlers.AdminArticleSave))
	mux.HandleFunc("POST /admin/articles/{id}/delete", withAdmin(handlers.AdminArticleDelete))
	mux.HandleFunc("GET /admin/categories", withAdmin(handlers.AdminCategories))
	mux.HandleFunc("POST /admin/categories/{id}/save", withAdmin(handlers.AdminCategorySave))
	mux.HandleFunc("POST /admin/categories/{id}/delete", withAdmin(handlers.AdminCategoryDelete))
	mux.HandleFunc("GET /admin/pages", withAdmin(handlers.AdminPages))
	mux.HandleFunc("GET /admin/pages/new", withAdmin(handlers.AdminPageNew))
	mux.HandleFunc("GET /admin/pages/{id}/edit", withAdmin(handlers.AdminPageEdit))
	mux.HandleFunc("POST /admin/pages/{id}/save", withAdmin(handlers.AdminPageSave))
	mux.HandleFunc("POST /admin/pages/{id}/delete", withAdmin(handlers.AdminPageDelete))
	mux.HandleFunc("GET /admin/users", withAdmin(handlers.AdminUsers))
	mux.HandleFunc("POST /admin/users/new", withAdmin(handlers.AdminUserCreate))
	mux.HandleFunc("GET /admin/users/{id}/edit", withAdmin(handlers.AdminUserEdit))
	mux.HandleFunc("POST /admin/users/{id}/save", withAdmin(handlers.AdminUserSave))
	mux.HandleFunc("POST /admin/users/{id}/role", withAdmin(handlers.AdminUserUpdateRole))
	mux.HandleFunc("POST /admin/users/{id}/delete", withAdmin(handlers.AdminUserDelete))

	// Global middleware chain
	handler := middleware.AuthMiddleware(mux)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("🚀 Blog démarré sur le port %s", port)
	log.Println("📝 Premier compte créé = Admin automatiquement")
	if err := http.ListenAndServe(":"+port, handler); err != nil {
		log.Fatalf("Erreur serveur: %v", err)
	}
}
