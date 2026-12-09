package web

import (
	"Projet_DataDex/internal/api"
	"bytes"
	"errors"
	"html/template"
	"log"
	"net/http"
)

// Données chargées depuis l'API au démarrage et communes à toutes les pages //
var EnsembleIdExercice map[int]api.Exercise
var EnsembleExercices []api.Exercise
var EnsembleMuscles []api.Muscle
var EnsembleCategories []api.Category
var EnsembleEquipements []api.Equipment

// ErreurChargementExercice garde l'erreur si les exercices n'ont pas pu être chargés //
var ErreurChargementExercice error

// PageErreur contient les données envoyées au template de la page d'erreur //
type PageErreur struct {
	Code    int
	Message string
}

////////////////////////////////////////////////////
//////////////////// FONCTIONS /////////////////////
////////////////////////////////////////////////////

// renderAPIError choisit le code et le message d'erreur selon le type d'erreur de l'API //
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

// afficherPage génère la page dans un tampon avant de l'envoyer. Si le template échoue, on peut envoyer une vraie page d'erreur 500 //
func afficherPage(w http.ResponseWriter, chemin string, donnees any) {
	t, err := template.ParseFiles("template/"+chemin, "layout/layout.html")
	if err != nil {
		log.Println("Problème avec ParseFiles :", err)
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

// afficherErreur affiche la page d'erreur avec son code HTTP //
func afficherErreur(w http.ResponseWriter, message string, code int) {
	t, err := template.ParseFiles("template/erreur.html", "layout/layout.html")
	if err != nil {
		log.Println("Problème avec ParseFiles :", err)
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
