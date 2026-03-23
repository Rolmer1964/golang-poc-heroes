package routes

import (
	"net/http"
	"pocheroes/heroClient"
	"pocheroes/heroHandler"
)

func NewRouter() *http.ServeMux {
	client := heroClient.NewSuperheroClient()
	handler := heroHandler.NewHeroHandler(client)

	mux := http.NewServeMux()
	mux.HandleFunc("/powerStats", handler.GetHeroPowerstats)
	mux.HandleFunc("/biography", handler.GetHeroesBiography)
	return mux
}
