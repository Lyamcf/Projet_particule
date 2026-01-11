package particles

import (
	"project-particles/config"
	"project-particles/particle"
	"reflect"
	"testing"
)

// TestNbParticule vérifie que le système de particules
// initialise correctement le nombre de particules défini
// dans la configuration globale.
func TestNbParticule(t *testing.T) {

	// Nombre de particules attendu lors de l'initialisation
	expect := config.General.InitNumParticles

	// Création d'un nouveau système et récupération
	// du nombre réel de particules créées
	result := NewSystem().Content.Len()

	// Comparaison entre la valeur attendue et la valeur obtenue
	if !reflect.DeepEqual(result, expect) {
		t.Fatal("Attendu :", expect, " fourni :", result)
	}
}

// TestNbParticule_beaucoup vérifie que le système
// peut gérer un très grand nombre de particules
// sans erreur à l'initialisation.
func TestNbParticule_beaucoup(t *testing.T) {

	// Modification du nombre initial de particules
	config.General.InitNumParticles = 100000

	// Nombre attendu après initialisation
	expect := config.General.InitNumParticles

	// Création du système de particules
	result := NewSystem().Content.Len()

	// Vérification du nombre de particules créées
	if !reflect.DeepEqual(result, expect) {
		t.Fatal("Attendu :", expect, " fourni :", result)
	}
}

// TestIn vérifie que toutes les particules créées
// sont bien positionnées à l'intérieur des limites
// de la fenêtre au moment de l'initialisation.
func TestIn(t *testing.T) {

	// Création d'un nouveau système de particules
	sys := NewSystem()

	// Parcours de toutes les particules du système
	for e := sys.Content.Front(); e != nil; e = e.Next() {

		// Récupération de la particule depuis la liste
		p := e.Value.(*particle.Particle)

		// Vérification que la particule se trouve dans le cadre
		// de la fenêtre (coordonnées positives et inférieures aux dimensions)
		if p.PositionY <= float64(config.General.WindowSizeY) == false ||
			p.PositionX <= float64(config.General.WindowSizeX) == false ||
			p.PositionY >= 0 == false ||
			p.PositionX >= 0 == false {

			t.Fatal("pas dans le cadre")
		}
	}
}
