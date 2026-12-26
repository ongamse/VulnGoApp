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

// originAllowed reports whether origin exactly matches an entry of the
// comma-separated GOVWA_CORS_ALLOWED_ORIGINS allowlist. Fails closed: when the
// variable is unset or empty, no cross-origin caller is allowed.
func originAllowed(origin string) bool {
	if origin == "" || origin == "*" || origin == "null" {
		return false
	}
	for _, allowed := range strings.Split(os.Getenv("GOVWA_CORS_ALLOWED_ORIGINS"), ",") {
		allowed = strings.TrimSpace(allowed)
		if allowed != "" && allowed != "*" && allowed == origin {
			return true
		}
	}
	return false
}

func RenderAsJson(w http.ResponseWriter, r *http.Request, data ...interface{}) {
	// CORS headers are only emitted for allowlisted origins (echoed exactly);
	// same-origin requests do not need them.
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
