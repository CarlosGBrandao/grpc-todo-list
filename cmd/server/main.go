package main

import (
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"


	"grpc-todo-list/internal/server"
	pb "grpc-todo-list/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection" 
)

func main() {
	port := "50051"
	log.Printf("Iniciando servidor gRPC na porta %s...", port)


	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatalf("Falha ao escutar: %v", err)
	}

	
	s := grpc.NewServer()

	
	todoService := server.NewTodoServer()

	
	pb.RegisterTodoServiceServer(s, todoService)

	
	reflection.Register(s)

	
	go func() {
		if err := s.Serve(lis); err != nil {
			log.Fatalf("Falha ao servir: %v", err)
		}
	}()

	log.Printf("Servidor gRPC rodando em [::]:%s", port)

	
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Desligando servidor gRPC...")
	s.GracefulStop() 
	log.Println("Servidor desligado.")
}