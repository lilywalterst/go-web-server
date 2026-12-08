package main
import (
    "encoding/json"
    "net/http"
)
type User struct {
    ID   int    `json:"id"`
    Name string `json:"name"`
}
func usersHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode([]User{{1, "Alice"}, {2, "Bob"}})
}
