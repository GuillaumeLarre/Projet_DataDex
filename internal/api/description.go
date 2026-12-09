package api

import (
	"html"
	"strings"
)

// Balises HTML qui marquent la fin d'un paragraphe ou d'une ligne //
var listeBaliseDeCoupure = []string{"</p>", "</li>", "<br>", "<br/>", "<br />"}

////////////////////////////////////////////////////
//////////////////// FONCTIONS /////////////////////
////////////////////////////////////////////////////

// enleverBalisesHtml retire toutes les balises et décode les caractères spéciaux (&amp;, &nbsp; ...)
func enleverBalisesHtml(texteBrut string) string {
	var resultat string
	estBalise := false
	for _, c := range texteBrut {
		if c == '<' {
			estBalise = true
		} else if c == '>' {
			estBalise = false
			continue
		}
		if !estBalise {
			resultat += string(c)
		}
	}
	return html.UnescapeString(resultat)
}

// remplacerBaliseDeCoupure remplace les balises de fin de paragraphe par des retours à la ligne //
func remplacerBaliseDeCoupure(texteBrut string) string {
	resultat := texteBrut
	for i := 0; i < len(listeBaliseDeCoupure); i++ {
		resultat = strings.ReplaceAll(resultat, listeBaliseDeCoupure[i], "\n")
	}
	return resultat
}

// decoupeEtNettoyageFinal découpe le texte en lignes et supprime les lignes vides //
func decoupeEtNettoyageFinal(texteBrut string) []string {
	var resultat []string
	lignes := strings.Split(texteBrut, "\n")
	for i := 0; i < len(lignes); i++ {
		nouvelleLigne := strings.TrimSpace(lignes[i])
		if nouvelleLigne != "" {
			resultat = append(resultat, nouvelleLigne)
		}
	}
	return resultat
}

// normaliserContenuDescription transforme la description HTML reçue de l'API en liste de texte utilisable //
func normaliserContenuDescription(texteBrut string) []string {
	texteRetourLigne := remplacerBaliseDeCoupure(texteBrut)
	sansHtml := enleverBalisesHtml(texteRetourLigne)
	return decoupeEtNettoyageFinal(sansHtml)
}
