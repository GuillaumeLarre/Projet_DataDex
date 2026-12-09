package web

import (
	"Projet_DataDex/internal/api"
	"encoding/json"
	"errors"
	"io"
	"os"
	"slices"
	"sync"
)

// Erreur renvoyée quand on retire un exercice qui n'est pas dans les favoris //
var errFavoriInexistant = errors.New("Favori inexistant")

// ensembleFavoris est la liste des favoris //
var ensembleFavoris = Favoris{
	Id: make(map[int]bool),
}

// Favoris contient les id des favoris, protégés par un verrou pour que deux requêtes ne les modifient pas en même temps //
type Favoris struct {
	Id     map[int]bool
	Verrou sync.Mutex
}

////////////////////////////////////////////////////
//////////////////// FONCTIONS /////////////////////
////////////////////////////////////////////////////

// ajouterFavorisStructure ajoute un id aux favoris //
func ajouterFavorisStructure(id int) {
	ensembleFavoris.Id[id] = true
}

// supprimerFavorisStructure retire un id des favoris //
func supprimerFavorisStructure(id int) {
	delete(ensembleFavoris.Id, id)
}

// transformerMapEnSlice renvoie les id des favoris dans une liste //
func transformerMapEnSlice() []int {
	listeId := []int{}
	for id := range ensembleFavoris.Id {
		listeId = append(listeId, id)
	}
	slices.Sort(listeId)
	return listeId
}

// enregistrementFavoris écrit la liste des id dans favoris.json //
func enregistrementFavoris(liste []int) error {
	fichier, err := os.Create("favoris.json")
	if err != nil {
		return err
	}
	defer fichier.Close()
	err = json.NewEncoder(fichier).Encode(liste)
	if err != nil {
		return err
	}
	return nil
}

// ajoutEtEnregistrementFavoris ajoute un favori et met à jour le fichier (avec verrou) //
func ajoutEtEnregistrementFavoris(id int) error {
	ensembleFavoris.Verrou.Lock()
	defer ensembleFavoris.Verrou.Unlock()
	ajouterFavorisStructure(id)
	listeId := transformerMapEnSlice()
	return enregistrementFavoris(listeId)
}

// supprimerEnregistrementFavoris retire un favori et met à jour le fichier (avec verrou) //
func supprimerEnregistrementFavoris(id int) error {
	ensembleFavoris.Verrou.Lock()
	defer ensembleFavoris.Verrou.Unlock()
	_, existe := ensembleFavoris.Id[id]
	if !existe {
		return errFavoriInexistant
	}
	supprimerFavorisStructure(id)
	listeId := transformerMapEnSlice()
	return enregistrementFavoris(listeId)
}

// ChargerFavoris lit favoris.json au démarrage du serveur. Un fichier absent ou vide donne une liste vide //
func ChargerFavoris() error {
	fichier, err := os.Open("favoris.json")
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	defer fichier.Close()
	var listeId []int
	err = json.NewDecoder(fichier).Decode(&listeId)
	if err != nil {
		if errors.Is(err, io.EOF) {
			return nil
		}
		return err
	}
	for i := 0; i < len(listeId); i++ {
		ensembleFavoris.Id[listeId[i]] = true
	}
	return nil
}

// construireListeFavoris renvoie les exercices favoris dans l'ordre des id //
func construireListeFavoris() []api.Exercise {
	ensembleFavoris.Verrou.Lock()
	defer ensembleFavoris.Verrou.Unlock()
	listeId := transformerMapEnSlice()
	listeExercicesFavoris := []api.Exercise{}
	for i := 0; i < len(listeId); i++ {
		exercice, trouve := EnsembleIdExercice[listeId[i]]
		if trouve {
			listeExercicesFavoris = append(listeExercicesFavoris, exercice)
		}
	}
	return listeExercicesFavoris
}

// construireCopieListeFavoris renvoie une copie des favoris pour que les templates ne lisent pas une liste partagée pendant que d'autres la modifient //
func construireCopieListeFavoris() map[int]bool {
	copieFavoris := make(map[int]bool)
	ensembleFavoris.Verrou.Lock()
	defer ensembleFavoris.Verrou.Unlock()
	for id, valeur := range ensembleFavoris.Id {
		copieFavoris[id] = valeur
	}
	return copieFavoris
}
