package api

import (
	"html"
	"strings"
)

var listeBaliseDeCoupure = []string{"</p>", "</li>", "<br>", "<br/>", "<br />"}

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

func remplacerBaliseDeCoupure(texteBrut string) string {
	resultat := texteBrut
	for i := 0; i < len(listeBaliseDeCoupure); i++ {
		resultat = strings.ReplaceAll(resultat, listeBaliseDeCoupure[i], "\n")
	}
	return resultat
}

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

func normaliserContenuDescription(texteBrut string) []string {
	texteRetourLigne := remplacerBaliseDeCoupure(texteBrut)
	sansHtml := enleverBalisesHtml(texteRetourLigne)
	return decoupeEtNettoyageFinal(sansHtml)
}
