package config

import (
	"fmt"
	"io/ioutil"
	"encoding/json"
	"os"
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
	// The database password is never stored in config.json; supply it via the environment.
	if pw, ok := os.LookupEnv("GOVWA_DB_PASSWORD"); ok {
		configuration.Password = pw
	}
	return &configuration
}

// Seed credentials are never committed; they are supplied at runtime through the environment.
const (
	EnvAdminPassword = "GOVWA_ADMIN_PASSWORD"
	EnvUserPassword  = "GOVWA_USER1_PASSWORD"
	EnvCSAOTP        = "GOVWA_CSA_OTP"
)

// RequiredEnv returns the value of the named environment variable and
// fails closed (error) when it is unset or empty.
func RequiredEnv(name string) (string, error) {
	v := os.Getenv(name)
	if v == "" {
		return "", fmt.Errorf("environment variable %s must be set", name)
	}
	return v, nil
}

func init(){
	Cfg = LoadConfig()
	url := fmt.Sprintf("%s:%s/",Cfg.Webserver,Cfg.Webport)
	Fullurl = url
}
