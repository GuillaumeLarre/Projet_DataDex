package web

import (
	"Projet_DataDex/internal/api"
	"testing"
)

func creerExercices(nombre int) []api.Exercise {
	var liste []api.Exercise
	for i := 1; i <= nombre; i++ {
		liste = append(liste, api.Exercise{Id: i})
	}
	return liste
}

func TestCalculerNombrePages(t *testing.T) {
	cas := []struct {
		nomCas      string
		nbExercices int
		parPage     int
		nombrePages int
	}{
		{"collection complète", 982, 20, 50},
		{"division exacte", 40, 20, 2},
		{"un exercice de trop", 21, 20, 2},
		{"moins d'une page", 5, 20, 1},
		{"aucun résultat", 0, 20, 0},
	}
	for _, c := range cas {
		resultat := calculerNombrePages(c.nbExercices, c.parPage)
		if resultat != c.nombrePages {
			t.Errorf("%s Résultat : %d, Attendu : %d", c.nomCas, resultat, c.nombrePages)
		}
	}
}

func TestDecouperPage(t *testing.T) {
	cas := []struct {
		nomCas           string
		nombreExercices  int
		numeroPage       int
		nbParPage        int
		nbAttendu        int
		premierIdAttendu int
	}{
		{"première page", 45, 1, 20, 20, 1},
		{"dernière page incomplète", 45, 3, 20, 5, 41},
		{"liste vide", 0, 1, 20, 0, 0},
	}
	for _, c := range cas {
		liste := creerExercices(c.nombreExercices)
		resultat := decouperPage(liste, c.numeroPage, c.nbParPage)
		if len(resultat) != c.nbAttendu {
			t.Errorf("%s Résultat : %d, Attendu : %d", c.nomCas, len(resultat), c.nbAttendu)
		}
		if c.nbAttendu > 0 && resultat[0].Id != c.premierIdAttendu {
			t.Errorf("%s Premier Id : %d, Attendu : %d", c.nomCas, resultat[0].Id, c.premierIdAttendu)
		}
	}
}
