package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func Handlercoba(w http.ResponseWriter, r *http.Request) {
	res := Result{
		Status:  "Not Found",
		Code:    404,
		Message: "Page Not Found",
	}
	jsonData, err := json.Marshal(res)
	if err != nil {
		fmt.Println(err)
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(jsonData)
	// fmt.Fprintf(w, "Hello world")
}
