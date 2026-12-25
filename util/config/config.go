package config

import (
	"fmt"
	"io/ioutil"
	"os"
	"encoding/json"
)

type Config struct{
	User string
	Password string
	Dbname string
	Sqlhost string
	Sqlport string
	Webserver string
	Webport string
	Sessionkey string

	// Runtime-only secrets, loaded from the environment (never from config.json).
	AdminPassword string `json:"-"`
	User1Password string `json:"-"`
	CsaOTP        string `json:"-"`
}

var Cfg *Config
var Fullurl string

func LoadConfig()*Config{
	raw, err := ioutil.ReadFile("config/config.json")
	if err != nil{
		fmt.Println(err.Error())
	}
	configuration := Config{}
	err = json.Unmarshal(raw, &configuration)
	// The database password is supplied at runtime, never stored in config.json.
	// The previously committed password remains in git history and must be rotated.
	if pass, ok := os.LookupEnv("GOVWA_DB_PASSWORD"); ok {
		configuration.Password = pass
	}
	// Seed-user passwords and the client-side-auth OTP are also supplied at runtime only.
	configuration.AdminPassword = os.Getenv("GOVWA_ADMIN_PASSWORD")
	configuration.User1Password = os.Getenv("GOVWA_USER1_PASSWORD")
	configuration.CsaOTP = os.Getenv("GOVWA_CSA_OTP")
	return &configuration
}

func init(){
	Cfg = LoadConfig()
	url := fmt.Sprintf("%s:%s/",Cfg.Webserver,Cfg.Webport)
	Fullurl = url
}
