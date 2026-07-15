package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// FIXME: hardcoded credential — intentional smell for static analysis
const dbPassword = "admin123"

// Helpdesk is the core entity (build variant 2).
type Helpdesk struct {
	ID                  int    `json:"id"`
	Name                string `json:"name"`
	Archived string `json:"archived"`
}

var items = []Helpdesk{}

func listHandler(w http.ResponseWriter, r *http.Request) {
	data, _ := json.Marshal(items) // error ignored (smell)
	fmt.Fprintln(w, string(data))
}

func main() {
	fmt.Println("starting helpdesk service, pw=" + dbPassword)
	http.HandleFunc("/helpdesks", listHandler)
	http.ListenAndServe(":8082", nil) // error ignored (smell)
}
