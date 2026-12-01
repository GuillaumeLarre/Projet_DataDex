package web

import (
	"Projet_DataDex/internal/api"
	"strconv"
)

const parPageParDefaut = 20
const numeroPageDefaut = 1

var valeursAutoriseesParPage = []int{10, 20, 30, 50}

func calculerNombrePages(nbTotalExo, nbExoParPage int) int {
	reste := nbTotalExo % nbExoParPage
	nombrePages := nbTotalExo / nbExoParPage
	if reste != 0 {
		nombrePages++
	}
	return nombrePages
}

func validerParPage(valeur string) int {
	entier, err := strconv.Atoi(valeur)
	if err != nil {
		return parPageParDefaut
	}
	for _, v := range valeursAutoriseesParPage {
		if v == entier {
			return entier
		}
	}
	return parPageParDefaut
}

func validerPage(valeur string, nbTotalPages int) int {
	entier, err := strconv.Atoi(valeur)
	if err != nil {
		return numeroPageDefaut
	}
	if entier >= 1 && entier <= nbTotalPages {
		return entier
	}
	return numeroPageDefaut
}

func decouperPage(listeExercice []api.Exercise, numeroPage, nbParPage int) []api.Exercise {
	debut := (numeroPage - 1) * nbParPage
	fin := debut + nbParPage
	return listeExercice[debut:min(len(listeExercice), fin)]
}
