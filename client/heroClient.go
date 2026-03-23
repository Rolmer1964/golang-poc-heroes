package heroClient

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"pocheroes/model"
)

type SuperheroClientContract interface {
	GetPowerStats(token, heroId string) (*model.HeroPowerstats, error)
	GetBiography(token, heroId string) (*model.HeroBiography, error)
}

type SuperheroClient struct {
	HTTPClient *http.Client
}

func NewSuperheroClient() *SuperheroClient {
	return &SuperheroClient{
		HTTPClient: http.DefaultClient,
	}
}

func (c *SuperheroClient) GetPowerStats(token, heroId string) (*model.HeroPowerstats, error) {

	if err := validateToken(token); err != nil {
		return nil, err
	}

	url := composeUrl(token, heroId, "powerstats")

	resp, err := doQuery(c.HTTPClient, url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	result, err := unmarshalBody[model.HeroPowerstats](body)
	if err != nil {
		return nil, err
	}
	return result, nil

}

func (c *SuperheroClient) GetBiography(token, heroId string) (*model.HeroBiography, error) {

	if err := validateToken(token); err != nil {
		return nil, err
	}

	url := composeUrl(token, heroId, "biography")

	resp, err := doQuery(c.HTTPClient, url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	result, err := unmarshalBody[model.HeroBiography](body)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// Um método genérico para validar o token. Se a validação mudar, o futuro, a gente muda só aqui
func validateToken(token string) error {
	if token == "" {
		return fmt.Errorf("token de autenticação não informado")
	}
	return nil
}

func doQuery(httpClient *http.Client, url string) (*http.Response, error) {
	resp, err := httpClient.Get(url)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// Exceto por pequenos trechos de código, a url é muito similar
func composeUrl(token, heroId, resourceType string) (url string) {
	return fmt.Sprintf("https://superheroapi.com/api/%s/%s/%s", token, heroId, resourceType)
}

func unmarshalBody[T any](body []byte) (*T, error) {
	var result T
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
