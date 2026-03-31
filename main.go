package main

import (
	"context"
	"log"
	"net"
	"os"
	"os/signal"
)

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("gRPC server on %s", lis.Addr())

	go func() {
		// srv.Serve(lis)
		_ = lis
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit
	log.Println("shutting down")
	_ = context.Background()
}
