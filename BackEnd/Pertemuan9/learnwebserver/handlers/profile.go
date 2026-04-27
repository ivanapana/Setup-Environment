package handlers

import (
	"fmt"
	"net/http"
)

func Handlerprofile(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Profilku")
}
