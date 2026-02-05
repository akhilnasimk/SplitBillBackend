package main

import (
	"github.com/akhilnasimk/Billsplitter/config/DB"
	routes "github.com/akhilnasimk/Billsplitter/internal/Routes"
	"github.com/gin-gonic/gin"
)

func main() {
	//db connection and migration running
	DB.Connect()
	DB.RunMigrations(DB.Db)

	//server 
	server := gin.Default()
	routes.RegisterRoutesrg(server)
	server.Run()
}
