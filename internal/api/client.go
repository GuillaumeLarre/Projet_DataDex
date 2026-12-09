package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"time"
)

// Variable permettant de donner une limite au temps de réponse de l'API (3s) //
var client = &http.Client{
	Timeout: 3 * time.Second,
}

// Erreurs utilisées pour reconnaître une ressource introuvable ou un accès refusé //
var (
	ErrNotFound     = errors.New("Cette ressource est introuvable")
	ErrUnauthorized = errors.New("L'API nous refuse l'accès")
)

// Adresses des endpoints de l'API //
const UrlExercices = "https://wger.de/api/v2/exerciseinfo/?limit=100"
const UrlMuscle = "https://wger.de/api/v2/muscle/"
const UrlEquipment = "https://wger.de/api/v2/equipment/"
const UrlExerciseCategory = "https://wger.de/api/v2/exercisecategory/"

// Nombre d'essais et délai en cas d'échec d'une requête //
const nombreEssais = 3
const delaisEntreEssais = 1 * time.Second

////////////////////////////////////////////////////
//////////////////// FONCTIONS /////////////////////
////////////////////////////////////////////////////

// IsTimeout indique si l'erreur est un dépassement de délai //
func IsTimeout(err error) bool {
	var netErr net.Error
	if errors.As(err, &netErr) {
		return netErr.Timeout()
	}
	return false
}

// getJson envoie une requête GET à l'API et décode la réponse JSON //
func getJson(chemin string, variable any) error {
	req, err := http.NewRequest(http.MethodGet, chemin, nil)
	if err != nil {
		return fmt.Errorf("Problème lors de la préparation de la requête avec le chemin %s : %w", chemin, err)
	}
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("Problème lors de la requête avec le chemin %s : %w", chemin, err)
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusNotFound:
		return fmt.Errorf("Problème lors de la requête avec le chemin %s : %w", chemin, ErrNotFound)
	case resp.StatusCode == http.StatusUnauthorized, resp.StatusCode == http.StatusForbidden:
		return fmt.Errorf("Problème lors de la requête avec le chemin %s : %w", chemin, ErrUnauthorized)
	case resp.StatusCode != http.StatusOK:
		return fmt.Errorf("Un problème est survenu avec l'API sur le chemin %s : %d", chemin, resp.StatusCode)
	}
	err = json.NewDecoder(resp.Body).Decode(variable)
	if err != nil {
		return fmt.Errorf("Problème lors du décodage Json avec le chemin %s : %w", chemin, err)
	}
	return nil
}

// recupererDonnees récupère une page de données de l'API //
func recupererDonnees[T any](chemin string) (ApiData[T], error) {
	var donneesApi ApiData[T]
	err := getJson(chemin, &donneesApi)
	return donneesApi, err
}

// recupererDonneesAvecEssais réessaie la requête en cas d'échec //
func recupererDonneesAvecEssais[T any](chemin string) (ApiData[T], error) {
	essais := 1
	var err error
	var data ApiData[T]
	for essais <= nombreEssais {
		data, err = recupererDonnees[T](chemin)
		if err == nil {
			return data, err
		}
		if errors.Is(err, ErrNotFound) || errors.Is(err, ErrUnauthorized) {
			return data, err
		}
		log.Printf("Tentative n° %d échouée : %v", essais, err)
		if essais < nombreEssais {
			time.Sleep(delaisEntreEssais)
		}
		essais += 1
	}
	return data, err
}

// ChargerToutesLesDonnees récupère toutes les pages en suivant le champ next (s'arrête quand next = "") //
func ChargerToutesLesDonnees[T any](urlInitiale string) ([]T, error) {
	var donnees []T
	url := urlInitiale
	for url != "" {
		donneesApi, err := recupererDonneesAvecEssais[T](url)
		if err != nil {
			return nil, err
		}
		donnees = append(donnees, donneesApi.Results...)
		url = donneesApi.Next
	}
	return donnees, nil
}
