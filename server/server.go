package server

import (
	"log"
	"net/http"
	"pocheroes/routes"
)

func Start() {
	//Pega as rotas mapeadas para os métodos correspondentes
	mux := routes.NewRouter()

	//Como no bom e velho Spring - porta definida ma marra
	port := "8080"

	log.Printf("Servidor rodando em http://localhost:%s/personagens", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
