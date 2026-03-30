package handlers

import (
	"encoding/json"
	"net/http"
	"todo-api-golang/models"
)

var Todos []models.Todo
var CurretID int = 1

func GetTodos(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(Todos)
}

func CreateTodo(w http.ResponseWriter, r *http.Request) {
	var newTodo models.Todo
	json.NewDecoder(r.Body).Decode(&newTodo)

	newTodo.ID = CurretID
	CurretID++

	Todos = append(Todos, newTodo)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(newTodo)
}
