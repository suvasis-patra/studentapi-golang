package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/suvasis-patra/studentapi/internal/config"
)

func main() {
	fmt.Println("Hello world")
	// load configurations
	cfg:=config.LoadConfig()

	// create routes
	router:=http.NewServeMux()
	router.HandleFunc("GET /",func(w http.ResponseWriter, r *http.Request){
		w.Write([]byte("Hello there"))
	})

	// start server
	server:=http.Server{Addr: cfg.HTTPServer.Addr,Handler: router}

	err:=server.ListenAndServe()
	if err!=nil{
		log.Fatal("failed to start the server")
	}
}