package main

import (
	"crud_app/database"
	"crud_app/models"
	"fmt"
	"log"
)

func main() {
	database.ConnectDB()
    
    err := database.DB.AutoMigrate(&models.User{})
    
    if err != nil{
        log.Fatal("Migration Failed")
    }
    log.Println("Migration completed successfully")
    
    //CRETE user
    user := models.User{
        Name: "Shinas",
        Email: "shinas@gmail.com",
    }
    
    resultCreate := database.DB.FirstOrCreate(&user)
    
    if resultCreate.Error != nil{
        log.Fatal("Create Failed")
    }
    fmt.Println("User created",user.Name)
    
    //READ users
    var users []models.User
    
    resultRead := database.DB.Find(&users)
    if resultRead.Error != nil{
        log.Fatal("Read Failed")
    }
    fmt.Println("All users",users)
    
    
    //UPDATE users
    var userUpdate models.User
    database.DB.Where("email=?", "shinas@gmail.com").First(&userUpdate)
    database.DB.Model(&userUpdate).Update("email","shinask@gmail.com")
    fmt.Println("User updated successfully")
    
    
    //DELETE user
    resultDelete := database.DB.Delete(&models.User{},1)
    if resultDelete.RowsAffected == 0{
        fmt.Println("No user found with this specific user id")
    }else{
        fmt.Println("User deleted")
    }
}