package connection

import (
	"database/sql"
	"fmt"
	"log"

	"github.com/anurpriyanto/authentication-service/internal/config"
	_ "github.com/lib/pq"
)

func GetDatabase(configParam config.Database) *sql.DB {
	log.Printf("host=%s , userxx=%s password=%s dbname=%s port=%s", configParam.Host, configParam.Name, configParam.Pass, configParam.Name, configParam.Port)
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=%s",
		configParam.Host,
		configParam.User,
		configParam.Pass,
		configParam.Name,
		configParam.Port,
		configParam.Tz,
	)
	log.Println("dsn kuuuh:", dsn)
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal("Failed open connection to database and process migrate : ", err.Error())
	}

	return db
}
