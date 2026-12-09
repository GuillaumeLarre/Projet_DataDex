package web

import (
	"Projet_DataDex/internal/api"
	"strconv"
)

// Valeurs par défaut quand le paramètre de l'URL est absent ou invalide //
const parPageParDefaut = 20
const numeroPageDefaut = 1

// Nombres d'exercices par page que l'utilisateur peut choisir //
var valeursAutoriseesParPage = []int{10, 20, 30, 50}

////////////////////////////////////////////////////
//////////////////// FONCTIONS /////////////////////
////////////////////////////////////////////////////

// calculerNombrePages renvoie le nombre de pages nécessaires //
func calculerNombrePages(nbTotalExo, nbExoParPage int) int {
	reste := nbTotalExo % nbExoParPage
	nombrePages := nbTotalExo / nbExoParPage
	if reste != 0 {
		nombrePages++
	}
	return nombrePages
}

// validerParPage renvoie le nombre par page demandé s'il est autorisé, sinon 20 //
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

// validerPage renvoie le numéro de page demandé s'il existe, sinon 1 //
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

// decouperPage renvoie les exercices de la page demandée //
func decouperPage(listeExercice []api.Exercise, numeroPage, nbParPage int) []api.Exercise {
	debut := (numeroPage - 1) * nbParPage
	fin := debut + nbParPage
	return listeExercice[debut:min(len(listeExercice), fin)]
}
