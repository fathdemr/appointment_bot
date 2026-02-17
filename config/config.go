package config

import (
	"log"

	"github.com/spf13/viper"
)

var (
	Uyruk       string
	IdNumber    string
	PhoneNumber string
	FatherName  string
	BirthYear   string
	URL         string
	ChromePath  string
	Viper       = viper.New()
)

func InitConfig() {

	Viper.SetConfigFile(".env")
	err := Viper.ReadInConfig()
	if err != nil {
		log.Fatal(err)
	}

	Uyruk = Viper.GetString("UYRUK")
	IdNumber = Viper.GetString("ID_NUMBER")
	PhoneNumber = Viper.GetString("PHONE_NUMBER")
	FatherName = Viper.GetString("FATHER_NAME")
	BirthYear = Viper.GetString("BIRTH_YEAR")
	URL = Viper.GetString("URL")
	ChromePath = Viper.GetString("CHROME_PATH")
}
