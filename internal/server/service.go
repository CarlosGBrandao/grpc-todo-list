package server

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"sync"

	// Importe os pacotes gerados
	pb "grpc-todo-list/proto"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

const jsonFile = "todos.json"


type TodoServer struct {

	pb.UnimplementedTodoServiceServer

	
	mu sync.RWMutex

	
	todos map[string]*pb.Todo
}


func NewTodoServer() *TodoServer {
	s := &TodoServer{
		todos: make(map[string]*pb.Todo),
	}

	s.loadFromFile()
	return s
}

// --- CREATE ---
func (s *TodoServer) CreateTodo(ctx context.Context, req *pb.CreateTodoRequest) (*pb.CreateTodoResponse, error) {
	log.Printf("Recebida requisição CreateTodo: %s", req.GetDescription())

	
	s.mu.Lock()
	defer s.mu.Unlock() 

	newTodo := &pb.Todo{
		Id:          uuid.NewString(),
		Description: req.GetDescription(),
		Status:      pb.TodoStatus_TODO_STATUS_PENDING,
	}

	s.todos[newTodo.Id] = newTodo
	s.saveToFile() 

	return &pb.CreateTodoResponse{Todo: newTodo}, nil
}


func (s *TodoServer) ListTodos(ctx context.Context, req *pb.ListTodosRequest) (*pb.ListTodosResponse, error) {
	filter := req.GetStatusFilter()
	log.Printf("Recebida requisição ListTodos com filtro: %s", filter)


	s.mu.RLock()
	defer s.mu.RUnlock()

	var filteredTodos []*pb.Todo
	for _, todo := range s.todos {
	
		if filter == pb.TodoStatus_TODO_STATUS_UNKNOWN || todo.Status == filter {
			filteredTodos = append(filteredTodos, todo)
		}
	}

	return &pb.ListTodosResponse{Todos: filteredTodos}, nil
}

// --- UPDATE ---
func (s *TodoServer) UpdateTodo(ctx context.Context, req *pb.UpdateTodoRequest) (*pb.UpdateTodoResponse, error) {
	id := req.GetId()
	log.Printf("Recebida requisição UpdateTodo para ID: %s", id)

	s.mu.Lock()
	defer s.mu.Unlock()

	_, ok := s.todos[id]
	if !ok {
		
		return nil, status.Errorf(codes.NotFound, "Tarefa nao encontrada com ID: %s", id)
	}


	updatedTodo := &pb.Todo{
		Id:          id,
		Description: req.GetNewDescription(),
		Status:      req.GetNewStatus(),
	}
	s.todos[id] = updatedTodo
	s.saveToFile() 

	return &pb.UpdateTodoResponse{Todo: updatedTodo}, nil
}

// --- DELETE ---
func (s *TodoServer) DeleteTodo(ctx context.Context, req *pb.DeleteTodoRequest) (*emptypb.Empty, error) {
	id := req.GetId()
	log.Printf("Recebida requisição DeleteTodo para ID: %s", id)

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.todos[id]; !ok {
		return nil, status.Errorf(codes.NotFound, "Tarefa não encontrada com ID: %s", id)
	}

	delete(s.todos, id)
	s.saveToFile() 

	
	return &emptypb.Empty{}, nil
}



func (s *TodoServer) saveToFile() {

	data, err := json.MarshalIndent(s.todos, "", "  ")
	if err != nil {
		log.Printf("Erro ao serializar todos para JSON: %v", err)
		return
	}

	if err := os.WriteFile(jsonFile, data, 0644); err != nil {
		log.Printf("Erro ao salvar todos no arquivo: %v", err)
	}
	log.Printf("Estado salvo em %s", jsonFile)
}

func (s *TodoServer) loadFromFile() {
	
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := os.ReadFile(jsonFile)
	if err != nil {
		if os.IsNotExist(err) {
			log.Printf("Arquivo %s não encontrado. Começando com estado vazio.", jsonFile)
			return
		}
		log.Printf("Erro ao ler arquivo %s: %v", jsonFile, err)
		return
	}

	if err := json.Unmarshal(data, &s.todos); err != nil {
		log.Printf("Erro ao deserializar JSON: %v", err)
	}
	log.Printf("Estado carregado de %s. Total de %d tarefas.", jsonFile, len(s.todos))
}