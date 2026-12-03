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

	// Runtime-only secrets, supplied through the environment; never read from config.json.
	AdminPassword string `json:"-"`
	User1Password string `json:"-"`
	OtpHash       string `json:"-"`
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
	// The database password is supplied at runtime, never committed to config.json.
	if pw, ok := os.LookupEnv("GOVWA_DB_PASSWORD"); ok {
		configuration.Password = pw
	}
	// Seed user passwords and the CSA lab OTP hash are supplied at runtime, never committed.
	if v, ok := os.LookupEnv("GOVWA_ADMIN_PASSWORD"); ok {
		configuration.AdminPassword = v
	}
	if v, ok := os.LookupEnv("GOVWA_USER1_PASSWORD"); ok {
		configuration.User1Password = v
	}
	if v, ok := os.LookupEnv("GOVWA_CSA_OTP_HASH"); ok {
		configuration.OtpHash = v
	}
	return &configuration
}

func init(){
	Cfg = LoadConfig()
	url := fmt.Sprintf("%s:%s/",Cfg.Webserver,Cfg.Webport)
	Fullurl = url
}
