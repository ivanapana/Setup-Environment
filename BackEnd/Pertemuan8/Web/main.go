package main

import (
	"fmt"
	"net/http"
)

func main (){
	http.HandleFunc("/halo", Handlercoba)
	http.ListenAndServe(":9000", nil)
}

func Handlercoba (w http.ResponseWriter, r *http.Request){
	fmt.Fprintf (w, "Hellow World!")
}