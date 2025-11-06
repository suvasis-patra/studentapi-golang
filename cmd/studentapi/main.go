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