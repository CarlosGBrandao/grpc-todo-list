package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	pb "grpc-todo-list/proto" 

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)


const defaultTimeout = 5 * time.Second

func main() {
	addr := "localhost:50051"
	log.Printf("Conectando ao servidor em %s...", addr)

	conn, err := grpc.Dial(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Não foi possível conectar: %v", err)
	}
	defer conn.Close()

	
	client := pb.NewTodoServiceClient(conn)

	reader := bufio.NewReader(os.Stdin)

	
	for {
		printMenu()
		choiceStr := readLine(reader)
		choice, err := strconv.Atoi(choiceStr)
		if err != nil {
			log.Println("Opção inválida, por favor, digite um número.")
			continue
		}

		switch choice {
		case 1:
			handleCreateTodo(client, reader)
		case 2:
			handleListTodos(client, reader)
		case 3:
			handleUpdateTodo(client, reader)
		case 4:
			handleDeleteTodo(client, reader)
		case 5:
			log.Println("Desconectando...")
			return 
		default:
			log.Println("Opção inválida. Tente novamente.")
		}
		fmt.Println("---------------------------------")
	}
}


func printMenu() {
	fmt.Println("\n--- gRPC TODO List Cliente ---")
	fmt.Println("1. Criar Tarefa")
	fmt.Println("2. Listar Tarefas")
	fmt.Println("3. Atualizar Tarefa")
	fmt.Println("4. Deletar Tarefa")
	fmt.Println("5. Sair")
	fmt.Print("Escolha uma opção: ")
}


func readLine(reader *bufio.Reader) string {
	str, _ := reader.ReadString('\n')
	return strings.TrimSpace(str)
}

// --- CREATE ---
func handleCreateTodo(client pb.TodoServiceClient, reader *bufio.Reader) {
	fmt.Print("Digite a descrição da tarefa: ")
	description := readLine(reader)

	if description == "" {
		log.Println("Descrição não pode ser vazia.")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), defaultTimeout)
	defer cancel()

	req := &pb.CreateTodoRequest{Description: description}
	res, err := client.CreateTodo(ctx, req)
	if err != nil {
		log.Printf("Erro ao criar tarefa: %v", err)
		return
	}
	log.Printf(" Tarefa criada com sucesso:\n%v", res.GetTodo())
}

// --- LIST (READ) ---
func handleListTodos(client pb.TodoServiceClient, reader *bufio.Reader) {
	fmt.Print("Filtrar por status? (0=TODOS, 1=PENDENTE, 2=COMPLETO): ")
	filterStr := readLine(reader)
	filterNum, err := strconv.Atoi(filterStr)
	if err != nil || filterNum < 0 || filterNum > 2 {
		log.Println("Filtro inválido. Usando '0' (TODOS).")
		filterNum = 0
	}


	statusFilter := pb.TodoStatus(filterNum)

	ctx, cancel := context.WithTimeout(context.Background(), defaultTimeout)
	defer cancel()

	req := &pb.ListTodosRequest{StatusFilter: statusFilter}
	res, err := client.ListTodos(ctx, req)
	if err != nil {
		log.Printf("Erro ao listar tarefas: %v", err)
		return
	}

	if len(res.GetTodos()) == 0 {
		log.Println("Nenhuma tarefa encontrada.")
		return
	}

	log.Println(" Tarefas encontradas:")
	for _, todo := range res.GetTodos() {
		fmt.Printf(" - [%s] %s (%s)\n", todo.GetId(), todo.GetDescription(), todo.GetStatus())
	}
}

// --- UPDATE ---
func handleUpdateTodo(client pb.TodoServiceClient, reader *bufio.Reader) {
	fmt.Print("Digite o ID da tarefa a atualizar: ")
	id := readLine(reader)
	if id == "" {
		log.Println("ID não pode ser vazio.")
		return
	}

	fmt.Print("Digite a NOVA descrição: ")
	newDescription := readLine(reader)

	fmt.Print("Digite o NOVO status (1=PENDENTE, 2=COMPLETO): ")
	statusStr := readLine(reader)
	statusNum, err := strconv.Atoi(statusStr)
	if err != nil || (statusNum != 1 && statusNum != 2) {
		log.Println("Status inválido. Deve ser 1 ou 2.")
		return
	}
	newStatus := pb.TodoStatus(statusNum)

	ctx, cancel := context.WithTimeout(context.Background(), defaultTimeout)
	defer cancel()

	req := &pb.UpdateTodoRequest{
		Id:             id,
		NewDescription: newDescription,
		NewStatus:      newStatus,
	}
	res, err := client.UpdateTodo(ctx, req)
	if err != nil {
		
		if status.Code(err) == codes.NotFound {
			log.Printf("Erro: Tarefa com ID '%s' não encontrada.", id)
		} else {
			log.Printf("Erro ao atualizar tarefa: %v", err)
		}
		return
	}

	log.Printf("🔄 Tarefa atualizada com sucesso:\n%v", res.GetTodo())
}

// --- DELETE ---
func handleDeleteTodo(client pb.TodoServiceClient, reader *bufio.Reader) {
	fmt.Print("Digite o ID da tarefa a DELETAR: ")
	id := readLine(reader)
	if id == "" {
		log.Println("ID não pode ser vazio.")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), defaultTimeout)
	defer cancel()

	req := &pb.DeleteTodoRequest{Id: id}
	_, err := client.DeleteTodo(ctx, req)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			log.Printf("Erro: Tarefa com ID '%s' não encontrada.", id)
		} else {
			log.Printf("Erro ao deletar tarefa: %v", err)
		}
		return
	}

	log.Printf("Tarefa com ID '%s' deletada com sucesso.", id)
}