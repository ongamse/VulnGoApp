package util

import (
	"log"
	"net/http"
	"os"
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

func RenderAsJson(w http.ResponseWriter, data ...interface{}) {
	// Cross-origin access is denied by default. A single explicit origin may be
	// enabled via GOVWA_CORS_ALLOWED_ORIGIN (e.g. https://app.example.com);
	// wildcard and "null" origins are never accepted.
	if origin := os.Getenv("GOVWA_CORS_ALLOWED_ORIGIN"); origin != "" && origin != "*" && origin != "null" {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Credentials", "true")
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET")
		w.Header().Add("Vary", "Origin")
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
