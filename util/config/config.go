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
	// The database password is supplied at runtime via the environment and
	// is never stored in config/config.json.
	if pw, ok := os.LookupEnv("GOVWA_DB_PASSWORD"); ok {
		configuration.Password = pw
	}
	return &configuration
}

// LookupSecret returns the value of a required secret supplied through the
// environment. It fails closed: an unset or empty variable is an error.
func LookupSecret(name string) (string, error) {
	v, ok := os.LookupEnv(name)
	if !ok || v == "" {
		return "", fmt.Errorf("environment variable %s must be set", name)
	}
	return v, nil
}

func init(){
	Cfg = LoadConfig()
	url := fmt.Sprintf("%s:%s/",Cfg.Webserver,Cfg.Webport)
	Fullurl = url
}
