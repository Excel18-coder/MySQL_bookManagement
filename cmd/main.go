package main

import (
	"log"
	"net/http"

	"github.com/Excel18-coder/MySQL_bookManagement.git/package/routes"
	"github.com/gorilla/mux"
	_ "gorm.io/driver/mysql"
)

func main(){
	r := mux.NewRouter()
	routes.RegisterBookStoreRoutes(r)
	http.Handle("/", r)
	log.Fatal(http.ListenAndServe(":8080",r))
}