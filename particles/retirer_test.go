
package particles

import (
	"project-particles/particle"
	"testing"
)

// TestDelsysteme vérifie le bon fonctionnement de la fonction Delsysteme.
//
// Le test s’assure que :
// - la particule est correctement désactivée,
// - ses champs sont réinitialisés,
// - elle est ajoutée à la structure de recyclage,
// - elle est placée en tête de pile (comportement LIFO, Last In, First Out).
func TestDelsysteme(t *testing.T) {

	// Initialisation du système de recyclage
	r := init_re()

	// Sauvegarde de la taille initiale du recycleur
	lenAvant := r.len

	// Création d'une particule active avec des valeurs non nulles
	// afin de vérifier leur réinitialisation après suppression
	p := particle.AddSysteme()
	p.Active = true
	p.PositionX = 10
	p.PositionY = 20
	p.VitesseX = 5
	p.VitesseY = -3

	// Suppression de la particule du système actif
	// et ajout au système de recyclage
	Delsysteme(p, &r)

	// Vérifie que la particule a bien été désactivée
	if p.Active != false {
		t.Fatalf("Active attendu = false, obtenu %v", p.Active)
	}

	// Vérifie que la position a été réinitialisée
	// à une valeur hors écran
	if p.PositionX != -1000 || p.PositionY != -1000 {
		t.Fatalf(
			"Position attendue = (-1000, -1000), obtenue (%v, %v)",
			p.PositionX,
			p.PositionY,
		)
	}

	// Vérifie que les vitesses ont été remises à zéro
	if p.VitesseX != 0 || p.VitesseY != 0 {
		t.Fatalf(
			"Vitesse attendue = (0, 0), obtenue (%v, %v)",
			p.VitesseX,
			p.VitesseY,
		)
	}

	// Vérifie que la particule a bien été ajoutée
	// dans la structure de recyclage
	if r.len != lenAvant+1 {
		t.Fatalf("len attendu = %d, obtenu %d", lenAvant+1, r.len)
	}

	// Vérifie que la particule recyclée est placée
	// en tête de pile (comportement LIFO, Last In, First Out)
	if r.tete.element != p {
		t.Fatalf("la particule recyclée doit être en tête de pile")
	}
}
