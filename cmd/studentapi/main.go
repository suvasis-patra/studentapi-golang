package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/suvasis-patra/studentapi/internal/config"
	"github.com/suvasis-patra/studentapi/internal/database/postgres"
	"github.com/suvasis-patra/studentapi/internal/http/handlers/student"
)

func main() {
	fmt.Println("Hello world")
	// load configurations
	cfg:=config.LoadConfig()

	// database connection
	db,dbErr:=postgres.New(cfg)
	if dbErr!=nil{
		log.Fatal(dbErr)
	}
	slog.Info("Database initialized")

	// create routes
	router:=http.NewServeMux()
	router.HandleFunc("POST /api/students",student.New(db))
	router.HandleFunc("GET /api/student/{id}",student.GetById(db))
	router.HandleFunc("GET /api/students",student.GetStudents(db))
	router.HandleFunc("PATCH /api/student/{id}",student.UpdateById(db))
	router.HandleFunc("DELETE /api/student/{id}",student.DeleteById(db))
	// start server

	server:=http.Server{Addr: cfg.HTTPServer.Addr,Handler: router}

	done:=make(chan os.Signal,1)
	signal.Notify(done,os.Interrupt,syscall.SIGINT,syscall.SIGTERM)
	go func (){
		err:=server.ListenAndServe()
	      if err!=nil{
		log.Fatal("failed to start the server")
	}
	}()
	<-done

	ctx,cancel:=context.WithTimeout(context.Background(),5*time.Second)
	defer cancel()
	if shutdownErr:=server.Shutdown(ctx); shutdownErr!=nil{
		slog.Error("failed to shutdown server",slog.String("error",shutdownErr.Error()))
	}
	slog.Info("server shutdown successfully")
}