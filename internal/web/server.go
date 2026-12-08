package web

import (
	"Projet_DataDex/internal/api"
	"bytes"
	"errors"
	"html/template"
	"log"
	"net/http"
)

var EnsembleIdExercice map[int]api.Exercise
var EnsembleExercices []api.Exercise
var EnsembleMuscles []api.Muscle
var EnsembleCategories []api.Category
var EnsembleEquipements []api.Equipment
var ErreurChargementExercice error

type PageErreur struct {
	Code    int
	Message string
}

func renderAPIError(w http.ResponseWriter, err error) {
	log.Println("erreur API :", err)
	switch {
	case errors.Is(err, api.ErrNotFound):
		afficherErreur(w, "Cette ressource n'existe pas.", http.StatusNotFound)
	case errors.Is(err, api.ErrUnauthorized):
		afficherErreur(w, "L'API refuse notre accès.", http.StatusBadGateway)
	case api.IsTimeout(err):
		afficherErreur(w, "L'API met trop de temps.", http.StatusGatewayTimeout)
	default:
		afficherErreur(w, "L'API est indisponible.", http.StatusBadGateway)
	}
}

func afficherPage(w http.ResponseWriter, chemin string, donnees any) {
	t, err := template.ParseFiles("template/"+chemin, "layout/layout.html")
	if err != nil {
		log.Println("Problème avec Parsefiles :", err)
		afficherErreur(w, "Un problème est survenu avec notre serveur", http.StatusInternalServerError)
		return
	}
	var tampon bytes.Buffer
	err = t.Execute(&tampon, donnees)
	if err != nil {
		log.Println("Problème avec Execute :", err)
		afficherErreur(w, "Un problème est survenu avec notre serveur", http.StatusInternalServerError)
		return
	}
	_, err = tampon.WriteTo(w)
	if err != nil {
		log.Println("Problème lors de l'envoi de la page :", err)
	}
}

func afficherErreur(w http.ResponseWriter, message string, code int) {
	t, err := template.ParseFiles("template/erreur.html", "layout/layout.html")
	if err != nil {
		log.Println("Problème avec Parsefiles :", err)
		http.Error(w, "Un problème est survenu avec notre serveur", http.StatusInternalServerError)
		return
	}
	var tampon bytes.Buffer
	donnees := PageErreur{
		Code:    code,
		Message: message,
	}
	err = t.Execute(&tampon, donnees)
	if err != nil {
		log.Println("Problème avec Execute :", err)
		http.Error(w, "Un problème est survenu avec notre serveur", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(code)
	_, err = tampon.WriteTo(w)
	if err != nil {
		log.Println("Problème lors de l'envoi de la page :", err)
	}
}
