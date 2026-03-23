package heroHandler

import (
	"encoding/json"
	"net/http"
	"pocheroes/heroClient"
)

type HeroHandler struct {
	Client *heroClient.SuperheroClient
}

func NewHeroHandler(client *heroClient.SuperheroClient) *HeroHandler {
	return &HeroHandler{Client: client}
}

func (h *HeroHandler) GetHeroPowerstats(w http.ResponseWriter, r *http.Request) {
	token := r.Header.Get("Authorization")
	heroId := r.URL.Query().Get("hero_id")
	if heroId == "" {
		http.Error(w, "Parâmetro 'id do herói' é obrigatório", http.StatusBadRequest)
		return
	}

	result, err := h.Client.GetPowerStats(token, heroId)
	if err != nil {
		http.Error(w, "Erro ao buscar dados do herói", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func (h *HeroHandler) GetHeroesBiography(w http.ResponseWriter, r *http.Request) {
	token := r.Header.Get("Authorization")
	heroId := r.URL.Query().Get("hero_id")
	if heroId == "" {
		http.Error(w, "Parâmetro 'id do herói' é obrigatório", http.StatusBadRequest)
		return
	}

	result, err := h.Client.GetBiography(token, heroId)
	if err != nil {
		http.Error(w, "Erro ao buscar dados do herói", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}
