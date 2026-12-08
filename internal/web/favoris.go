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

var errFavoriInexistant = errors.New("Favori inexistant")

type Favoris struct {
	Id     map[int]bool
	Verrou sync.Mutex
}

var ensembleFavoris = Favoris{
	Id: make(map[int]bool),
}

func ajouterFavorisStructure(id int) {
	ensembleFavoris.Id[id] = true
}

func supprimerFavorisStructure(id int) {
	delete(ensembleFavoris.Id, id)
}

func transformerMapEnSlice() []int {
	listeId := []int{}
	for id := range ensembleFavoris.Id {
		listeId = append(listeId, id)
	}
	slices.Sort(listeId)
	return listeId
}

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

func ajoutEtEnregistrementFavoris(id int) error {
	ensembleFavoris.Verrou.Lock()
	defer ensembleFavoris.Verrou.Unlock()
	ajouterFavorisStructure(id)
	listeId := transformerMapEnSlice()
	return enregistrementFavoris(listeId)
}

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

func construireCopieListeFavoris() map[int]bool {
	copieFavoris := make(map[int]bool)
	ensembleFavoris.Verrou.Lock()
	defer ensembleFavoris.Verrou.Unlock()
	for id, valeur := range ensembleFavoris.Id {
		copieFavoris[id] = valeur
	}
	return copieFavoris
}
