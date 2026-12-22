package util

import (
	"log"
	"net/http"
	"os"
	"strings"
	"encoding/json"
	"html/template"

	"github.com/govwa/user/session"
)

func SafeRender(w http.ResponseWriter, r *http.Request, name string, data map[string]interface{}) {

	s := session.New()
	sid := s.GetSession(r, "id")//make uid available to all page
	data["uid"] = sid

	template := template.Must(template.ParseGlob("templates/*"))
	err := template.ExecuteTemplate(w, name, data)
	if err != nil{
		log.Println(err.Error())
	}
}

// originAllowed reports whether origin is in the comma separated
// GOVWA_ALLOWED_ORIGINS allowlist (exact match, "*" is never honoured).
func originAllowed(origin string) bool {
	if origin == "" {
		return false
	}
	for _, o := range strings.Split(os.Getenv("GOVWA_ALLOWED_ORIGINS"), ",") {
		o = strings.TrimSpace(o)
		if o != "" && o != "*" && o == origin {
			return true
		}
	}
	return false
}

func RenderAsJson(w http.ResponseWriter, r *http.Request, data ...interface{}) {
	// Default is same-origin: CORS headers are emitted only for allowlisted origins.
	w.Header().Add("Vary", "Origin")
	if origin := r.Header.Get("Origin"); originAllowed(origin) {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Credentials", "true")
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET")
	}
	w.Header().Set("Content-Type", "application/json")
	b, err := json.Marshal(data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Write(b)
}

func UnSafeRender(w http.ResponseWriter, name string, data ...interface{}) {

	template := template.Must(template.ParseGlob("templates/*"))
	template.ExecuteTemplate(w, name, data)
}

func ToHTML(text string)template.HTML{
	return template.HTML(text)
}
