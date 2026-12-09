package web

import (
	"testing"
)

// TestVerifierRedirectionValable vérifie verifierRedirectionValable //
func TestVerifierRedirectionValable(t *testing.T) {
	cas := []struct {
		nomCas  string
		chemin  string
		attendu bool
	}{
		{"page interne", "/favoris", true},
		{"page avec paramètres", "/exercices?q=curl&page=2", true},
		{"adresse vide", "", false},
		{"sans barre au début", "favoris", false},
		{"autre site, double barre", "//google.com", false},
		{"autre site, barre inversée", `/\google.com`, false},
		{"autre site, adresse complète", "https://google.com", false},
		{"tabulation cachée", "/\t/google.com", false},
	}
	for _, c := range cas {
		resultat := verifierRedirectionValable(c.chemin)
		if resultat != c.attendu {
			t.Errorf("%s Adresse testée : %q, Résultat : %t, Attendu : %t", c.nomCas, c.chemin, resultat, c.attendu)
		}
	}
}
