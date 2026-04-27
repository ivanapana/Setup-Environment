package routes

import (
	"TugasMandiri/handlers"
	"fmt"
	"net/http"
)

func RegisterRoutes() {

	http.HandleFunc("/dosen", handlers.HandlerDosen)
	http.HandleFunc("/mahasiswa", handlers.HandlerMahasiswa)
	http.HandleFunc("/fakultas", handlers.HandlerFakultas)

	fmt.Println("Server berjalan di http://localhost:9000 ...")
	http.ListenAndServe(":9000", nil)
}