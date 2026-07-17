package handlers

import (
	"net/http"
	"strings"

	"golangapp/middleware"
	"golangapp/models"
	"golangapp/templates"

	"golang.org/x/crypto/bcrypt"
)

func RegisterGET(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUser(r)
	if user != nil {
		http.Redirect(w, r, "/member", http.StatusFound)
		return
	}
	templates.Render(w, r, "auth/register.html", map[string]interface{}{
		"Title": "Inscription",
		"Error": r.URL.Query().Get("error"),
	})
}

func RegisterPOST(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	username := strings.TrimSpace(r.FormValue("username"))
	email := strings.TrimSpace(r.FormValue("email"))
	password := r.FormValue("password")
	confirm := r.FormValue("confirm")

	if username == "" || email == "" || password == "" {
		http.Redirect(w, r, "/register?error=Tous+les+champs+sont+requis", http.StatusFound)
		return
	}
	if len(password) < 6 {
		http.Redirect(w, r, "/register?error=Mot+de+passe+trop+court+(6+min)", http.StatusFound)
		return
	}
	if password != confirm {
		http.Redirect(w, r, "/register?error=Les+mots+de+passe+ne+correspondent+pas", http.StatusFound)
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		http.Redirect(w, r, "/register?error=Erreur+serveur", http.StatusFound)
		return
	}

	// First user becomes admin
	role := "member"
	if models.CountUsers() == 0 {
		role = "admin"
	}

	id, err := models.CreateUser(username, email, string(hash), role)
	if err != nil {
		http.Redirect(w, r, "/register?error=Email+ou+nom+déjà+utilisé", http.StatusFound)
		return
	}

	token, _ := middleware.CreateSession(int(id))
	middleware.SetUserCookie(w, token)
	http.Redirect(w, r, "/member", http.StatusFound)
}

func LoginGET(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUser(r)
	if user != nil {
		http.Redirect(w, r, "/member", http.StatusFound)
		return
	}
	templates.Render(w, r, "auth/login.html", map[string]interface{}{
		"Title": "Connexion",
		"Error": r.URL.Query().Get("error"),
		"Next":  r.URL.Query().Get("next"),
	})
}

func LoginPOST(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	email := strings.TrimSpace(r.FormValue("email"))
	password := r.FormValue("password")
	next := r.FormValue("next")

	user, err := models.GetUserByEmail(email)
	if err != nil || user == nil {
		http.Redirect(w, r, "/login?error=Identifiants+incorrects", http.StatusFound)
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		http.Redirect(w, r, "/login?error=Identifiants+incorrects", http.StatusFound)
		return
	}

	token, _ := middleware.CreateSession(user.ID)
	middleware.SetUserCookie(w, token)

	if next != "" {
		http.Redirect(w, r, next, http.StatusFound)
	} else {
		http.Redirect(w, r, "/member", http.StatusFound)
	}
}

func Logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_token")
	if err == nil {
		middleware.DeleteSession(cookie.Value)
	}
	middleware.ClearUserCookie(w)
	http.Redirect(w, r, "/", http.StatusFound)
}
