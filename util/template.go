package util

import (
	"log"
	"net/http"
	"os"
	"strings"
	"encoding/json"
	"html/template"

	"github.com/govwa/user/session"
	"github.com/govwa/util/config"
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

// allowedOrigins returns the trusted CORS origins: the configured web origin
// plus any comma-separated origins in GOVWA_ALLOWED_ORIGINS.
func allowedOrigins() []string {
	var origins []string
	if config.Cfg != nil && config.Cfg.Webserver != "" {
		o := strings.TrimRight(config.Cfg.Webserver, "/")
		if config.Cfg.Webport != "" {
			o = o + ":" + config.Cfg.Webport
		}
		origins = append(origins, o)
	}
	for _, o := range strings.Split(os.Getenv("GOVWA_ALLOWED_ORIGINS"), ",") {
		o = strings.TrimRight(strings.TrimSpace(o), "/")
		if o != "" && o != "*" && o != "null" {
			origins = append(origins, o)
		}
	}
	return origins
}

func RenderAsJson(w http.ResponseWriter, r *http.Request, data ...interface{}) {
	w.Header().Add("Vary", "Origin")
	if origin := r.Header.Get("Origin"); origin != "" {
		for _, allowed := range allowedOrigins() {
			if origin == allowed {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Access-Control-Allow-Credentials", "true")
				w.Header().Set("Access-Control-Allow-Methods", "POST, GET")
				break
			}
		}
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
