package routes

import (
	"net/http"
	"todo-api-golang/handlers"
)

func SetupRoutes() {
	http.HandleFunc("/todos", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			handlers.GetTodos(w, r)
		} else if r.Method == "POST" {
			handlers.CreateTodo(w, r)
		} else {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		}
	})
}
