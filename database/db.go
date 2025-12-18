package database

import (
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB


func ConnectDB(){
    dsn := "host=localhost port=5432 dbname=myapp password=Shinas sslmode=disable user=postgres TimeZone=Asia/Kolkata"
    
    db,err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
    
    if err != nil{
        log.Fatal("Connection Failed")
    }
    DB = db
    log.Println("Database connection successfull")
}