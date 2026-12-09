package main
import (
    "net/http"
    "github.com/gorilla/mux"
)
func newRouter() *mux.Router {
    r := mux.NewRouter()
    r.HandleFunc("/health", healthHandler).Methods("GET")
    r.HandleFunc("/users", usersHandler).Methods("GET")
    return r
}
var _ = http.StatusOK
