package endpoints

import (
	"github.com/go-kit/kit/endpoint"

	"crud_api/service"
	"crud_api/model"
)

type Endpoints struct {
	CreateTodo  endpoint.Endpoint
	UpdateTodo  endpoint.Endpoint
	DeleteTodo  endpoint.Endpoint
	ReadTodo    endpoint.Endpoint
	ReadAllTodo endpoint.Endpoint
}

func MakeServerEndpoints(s Service) Endpoints {
	return Endpoints{
		CreateTodo: CreateTodoEndpoints(s),
		UpdateTodo: UpdateTodoEndpoints(s),
		DeleteTodo: DeleteTodoEndpoints(s),
		ReadTodo:   ReadTodoEndpoints(s),
		ReadAllTodo: ReadAllTodoEndpoints(s),
	}

	func CreateTodoEndpoints(i string) (Endpoints, error){
		
	}

	func UpdateTodoEndpoints(i string) (Endpoints, error){

	}
	
	func DeleteTodoEndpoints(i string) (Endpoints, error){

	}
	
	func TodoEndpoints(i string) (Endpoints, error){

	}
}
