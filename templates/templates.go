package templates

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"golangapp/middleware"
	"golangapp/models"
)

var funcMap = template.FuncMap{
	"safeHTML": func(s string) template.HTML { return template.HTML(s) },
	"truncate": func(s string, n int) string {
		if len(s) <= n {
			return s
		}
		return s[:n] + "..."
	},
	"formatDate": func(t time.Time) string {
		months := []string{"jan", "fév", "mar", "avr", "mai", "jun", "jul", "aoû", "sep", "oct", "nov", "déc"}
		return fmt.Sprintf("%d %s %d", t.Day(), months[t.Month()-1], t.Year())
	},
	"add":   func(a, b int) int { return a + b },
	"sub":   func(a, b int) int { return a - b },
	"int64": func(i int) int64 { return int64(i) },
	"seq": func(n int) []int {
		s := make([]int, n)
		for i := range s {
			s[i] = i + 1
		}
		return s
	},
	"joinTags": func(tags interface{}) string {
		type Tag struct{ Name string }
		if ts, ok := tags.([]interface{}); ok {
			var names []string
			for _, t := range ts {
				if tag, ok2 := t.(Tag); ok2 {
					names = append(names, tag.Name)
				}
			}
			return strings.Join(names, ", ")
		}
		return ""
	},
	"hasPrefix": strings.HasPrefix,
}

func Render(w http.ResponseWriter, r *http.Request, tmplName string, data map[string]interface{}) {
	user := middleware.GetUser(r)
	if data == nil {
		data = make(map[string]interface{})
	}
	// Inject global runtime settings
	settings := models.GetAllSettings()
	data["Settings"] = settings

	data["CurrentUser"] = user
	data["CurrentPath"] = r.URL.Path
	data["Year"] = time.Now().Year()

	siteName, ok := settings["site_name"]
	if !ok || siteName == "" {
		siteName = "Mon Blog"
	}
	if _, ok := data["SiteName"]; !ok {
		data["SiteName"] = siteName
	}

	// Determine layout
	layout := "layout/base.html"
	if strings.HasPrefix(tmplName, "admin/") {
		layout = "layout/admin.html"
	}

	patterns := []string{
		filepath.Join("templates", layout),
		filepath.Join("templates", tmplName),
	}

	tmpl, err := template.New(filepath.Base(layout)).Funcs(funcMap).ParseFiles(patterns...)
	if err != nil {
		log.Printf("Template error [%s]: %v", tmplName, err)
		http.Error(w, "Erreur de template: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.Execute(w, data); err != nil {
		log.Printf("Template execute error [%s]: %v", tmplName, err)
	}
}
