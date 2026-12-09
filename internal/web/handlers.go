package web

import (
	"Projet_DataDex/internal/api"
	"errors"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// Messages d'erreur communs à plusieurs handlers //
const erreurIdentifiant = "L'identifiant de l'exercice doit être un nombre entier"
const erreurExercice = "Cet exercice n'existe pas"

// Nombre d'exercices similaires affichés sur la page détail //
const nombreExercicesSimilaires = 3

// PageExercices contient les données envoyées au template de la liste des exercices //
type PageExercices struct {
	ListeExercice            []api.Exercise
	ListeMateriel            []api.Equipment
	ListeMuscle              []api.Muscle
	ListeCategorie           []api.Category
	Recherche                string
	ValeurCategorie          int
	ValeurMuscle             int
	ValeurMateriel           int
	ValeurParPage            int
	ValeurNumPage            int
	ValeurNbTotalPages       int
	ValeursAutoriseesParPage []int
	NumeroPagePrecedente     int
	NumeroPageSuivante       int
	ListeFavoris             map[int]bool
	UrlActuelle              string
	NombreResultats          int
}

// PageDetail contient les données envoyées au template de la page détail //
type PageDetail struct {
	Exercice            api.Exercise
	UrlActuelle         string
	ListeFavoris        map[int]bool
	ExercicesSimilaires []api.Exercise
}

// PageFavoris contient les données envoyées au template de la page favoris //
type PageFavoris struct {
	ListeExercice []api.Exercise
}

// PageAccueil contient les données envoyées au template de la page d'accueil //
type PageAccueil struct {
	NombreExercices  int
	NombreCategories int
	NombreMuscles    int
	NombreMateriel   int
}

////////////////////////////////////////////////////
//////////////////// FONCTIONS /////////////////////
////////////////////////////////////////////////////

// verifierRedirectionValable accepte seulement les adresses internes au site //
func verifierRedirectionValable(chemin string) bool {
	_, err := url.Parse(chemin)
	if err != nil {
		return false
	}
	if !strings.HasPrefix(chemin, "/") || strings.HasPrefix(chemin, "//") || strings.HasPrefix(chemin, `/\`) {
		return false
	}
	return true
}

///////////////////////////////////////////////////
//////////////////// HANDLERS /////////////////////
///////////////////////////////////////////////////

// AfficherListeExercices applique les filtres, la recherche et la pagination, puis affiche la liste //
func AfficherListeExercices(w http.ResponseWriter, r *http.Request) {
	if ErreurChargementExercice != nil {
		renderAPIError(w, ErreurChargementExercice)
		return
	}
	var listeExercice = EnsembleExercices
	valeurCategorie := r.URL.Query().Get("categorie")
	valeurMateriel := r.URL.Query().Get("materiel")
	valeurMuscle := r.URL.Query().Get("muscle")
	valeurRecherche := r.URL.Query().Get("q")
	valeurPage := r.URL.Query().Get("page")
	valeurParPage := r.URL.Query().Get("parPage")
	var idCategorie int
	if valeurCategorie != "" {
		var err error
		idCategorie, err = strconv.Atoi(valeurCategorie)
		if err != nil {
			afficherErreur(w, "Le filtre catégorie doit être un identifiant numérique", http.StatusBadRequest)
			return
		}
		listeExercice = filtrerCategorieExercices(listeExercice, idCategorie)
	}
	var idMateriel int
	if valeurMateriel != "" {
		var err error
		idMateriel, err = strconv.Atoi(valeurMateriel)
		if err != nil {
			afficherErreur(w, "Le filtre matériel doit être un identifiant numérique", http.StatusBadRequest)
			return
		}
		listeExercice = filtrerMaterielExercices(listeExercice, idMateriel)
	}
	var idMuscle int
	if valeurMuscle != "" {
		var err error
		idMuscle, err = strconv.Atoi(valeurMuscle)
		if err != nil {
			afficherErreur(w, "Le filtre muscle doit être un identifiant numérique", http.StatusBadRequest)
			return
		}
		listeExercice = filtrerMuscleExercices(listeExercice, idMuscle)
	}
	listeExercice = rechercheExercice(listeExercice, valeurRecherche)
	parPage := validerParPage(valeurParPage)
	nombreResultats := len(listeExercice)
	nbTotalPages := calculerNombrePages(nombreResultats, parPage)
	numPage := validerPage(valeurPage, nbTotalPages)
	listeExercice = decouperPage(listeExercice, numPage, parPage)
	listeFavoris := construireCopieListeFavoris()
	urlActuelle := r.URL.RequestURI()
	donnees := PageExercices{
		ListeExercice:            listeExercice,
		ListeMateriel:            EnsembleEquipements,
		ListeMuscle:              EnsembleMuscles,
		ListeCategorie:           EnsembleCategories,
		Recherche:                valeurRecherche,
		ValeurCategorie:          idCategorie,
		ValeurMuscle:             idMuscle,
		ValeurMateriel:           idMateriel,
		ValeurParPage:            parPage,
		ValeurNumPage:            numPage,
		ValeurNbTotalPages:       nbTotalPages,
		ValeursAutoriseesParPage: valeursAutoriseesParPage,
		NumeroPagePrecedente:     numPage - 1,
		NumeroPageSuivante:       numPage + 1,
		ListeFavoris:             listeFavoris,
		UrlActuelle:              urlActuelle,
		NombreResultats:          nombreResultats,
	}
	afficherPage(w, "exercices.html", donnees)
}

// AjouterFavoris ajoute un exercice aux favoris, puis renvoie vers la page d'origine //
func AjouterFavoris(w http.ResponseWriter, r *http.Request) {
	idTexte := r.FormValue("id")
	redirection := r.FormValue("retour")
	id, err := strconv.Atoi(idTexte)
	if err != nil {
		afficherErreur(w, erreurIdentifiant, http.StatusBadRequest)
		return
	}
	_, existe := EnsembleIdExercice[id]
	if !existe {
		afficherErreur(w, erreurExercice, http.StatusNotFound)
		return
	}
	err = ajoutEtEnregistrementFavoris(id)
	if err != nil {
		log.Println("Problème d'enregistrement du favori :", err)
		afficherErreur(w, "Un problème avec notre serveur est survenu", http.StatusInternalServerError)
		return
	}
	if verifierRedirectionValable(redirection) {
		http.Redirect(w, r, redirection, http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/favoris", http.StatusSeeOther)
}

// SupprimerFavoris retire un exercice des favoris, puis renvoie vers la page d'origine //
func SupprimerFavoris(w http.ResponseWriter, r *http.Request) {
	idTexte := r.PathValue("id")
	id, err := strconv.Atoi(idTexte)
	if err != nil {
		afficherErreur(w, erreurIdentifiant, http.StatusBadRequest)
		return
	}
	redirection := r.FormValue("retour")
	err = supprimerEnregistrementFavoris(id)
	if err != nil {
		if errors.Is(err, errFavoriInexistant) {
			afficherErreur(w, "Cet exercice n'est pas dans les favoris", http.StatusNotFound)
			return
		}
		log.Println("Problème de suppression du favori :", err)
		afficherErreur(w, "Un problème avec notre serveur est survenu", http.StatusInternalServerError)
		return
	}
	if verifierRedirectionValable(redirection) {
		http.Redirect(w, r, redirection, http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/favoris", http.StatusSeeOther)
}

// AfficherFavoris affiche la liste des exercices favoris //
func AfficherFavoris(w http.ResponseWriter, r *http.Request) {
	if ErreurChargementExercice != nil {
		renderAPIError(w, ErreurChargementExercice)
		return
	}
	listeExercices := construireListeFavoris()
	donnees := PageFavoris{
		ListeExercice: listeExercices,
	}
	afficherPage(w, "favoris.html", donnees)
}

// AfficherPageDetail affiche un exercice et ses exercices similaires //
func AfficherPageDetail(w http.ResponseWriter, r *http.Request) {
	if ErreurChargementExercice != nil {
		renderAPIError(w, ErreurChargementExercice)
		return
	}
	idTexte := r.PathValue("id")
	url := r.URL.RequestURI()
	id, err := strconv.Atoi(idTexte)
	if err != nil {
		afficherErreur(w, erreurIdentifiant, http.StatusBadRequest)
		return
	}
	exercice, existe := EnsembleIdExercice[id]
	if !existe {
		afficherErreur(w, erreurExercice, http.StatusNotFound)
		return
	}
	listeExercicesSimilaires := trouverExercicesSimilaires(exercice, EnsembleExercices, nombreExercicesSimilaires)
	listeFavoris := construireCopieListeFavoris()
	donnees := PageDetail{
		Exercice:            exercice,
		UrlActuelle:         url,
		ListeFavoris:        listeFavoris,
		ExercicesSimilaires: listeExercicesSimilaires,
	}
	afficherPage(w, "detail.html", donnees)
}

// AfficherPageAccueil affiche la page d'accueil avec le nombre de données chargées //
func AfficherPageAccueil(w http.ResponseWriter, r *http.Request) {
	if ErreurChargementExercice != nil {
		renderAPIError(w, ErreurChargementExercice)
		return
	}
	donnees := PageAccueil{
		NombreExercices:  len(EnsembleExercices),
		NombreCategories: len(EnsembleCategories),
		NombreMuscles:    len(EnsembleMuscles),
		NombreMateriel:   len(EnsembleEquipements),
	}
	afficherPage(w, "accueil.html", donnees)
}

// AfficherPageApropos affiche la page à propos //
func AfficherPageApropos(w http.ResponseWriter, r *http.Request) {
	afficherPage(w, "apropos.html", nil)
}

// AfficherPageIntrouvable affiche l'erreur 404 pour toute adresse sans route //
func AfficherPageIntrouvable(w http.ResponseWriter, r *http.Request) {
	afficherErreur(w, "Page introuvable", http.StatusNotFound)
}
