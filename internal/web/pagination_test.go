package web

import (
	"Projet_DataDex/internal/api"
	"testing"
)

// creerExercices permet de fournir les données pour TestDecouperPage //
func creerExercices(nombre int) []api.Exercise {
	var liste []api.Exercise
	for i := 1; i <= nombre; i++ {
		liste = append(liste, api.Exercise{Id: i})
	}
	return liste
}

// TestCalculerNombrePages vérifie calculerNombrePages //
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

// TestDecouperPage vérifie decouperPage //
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
		{"page pleine au milieu", 45, 2, 20, 20, 21},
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

// TestValiderParPage vérifie validerParPage //
func TestValiderParPage(t *testing.T) {
	cas := []struct {
		nomCas  string
		entree  string
		attendu int
	}{
		{"valeur autorisée basse", "10", 10},
		{"valeur autorisée haute", "50", 50},
		{"nombre non autorisé", "7", 20},
		{"pas un nombre", "abc", 20},
		{"vide", "", 20},
		{"négatif", "-10", 20},
	}
	for _, c := range cas {
		resultat := validerParPage(c.entree)
		if resultat != c.attendu {
			t.Errorf("%s Entrée : %q, Résultat : %d, Attendu : %d", c.nomCas, c.entree, resultat, c.attendu)
		}
	}
}

// TestValiderPage vérifie validerPage //
func TestValiderPage(t *testing.T) {
	cas := []struct {
		nomCas       string
		entree       string
		pagesTotales int
		attendu      int
	}{
		{"page valide", "2", 5, 2},
		{"dernière page", "5", 5, 5},
		{"page zéro", "0", 5, 1},
		{"page négative", "-3", 5, 1},
		{"page trop grande", "9999", 5, 1},
		{"pas un nombre", "abc", 5, 1},
	}
	for _, c := range cas {
		resultat := validerPage(c.entree, c.pagesTotales)
		if resultat != c.attendu {
			t.Errorf("%s Entrée : %q, Résultat : %d, Attendu : %d", c.nomCas, c.entree, resultat, c.attendu)
		}
	}
}
