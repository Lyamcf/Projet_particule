package particle

import (
	"project-particles/config"
	"testing"
)

// Test du cas :
// - Spawn aléatoire activé
// - Rebond sur les murs désactivé
// Objectif : vérifier que la particule est créée correctement
// avec une vitesse verticale égale à la gravité et sans vitesse horizontale.
func TestAddSysteme_RandomSpawn_NoRebond(t *testing.T) {

	// Configuration globale du moteur de particules
	config.General.RandomSpawn = true
	config.General.RebondMur = false
	config.General.Gravité = 1.5
	config.General.WindowSizeX = 800
	config.General.WindowSizeY = 600

	// Création d'une nouvelle particule
	p := AddSysteme()

	// La fonction ne doit jamais retourner nil
	if p == nil {
		t.Fatal("La particule retournée est nil, ce qui ne devrait jamais arriver.")
	}

	// Sans rebond, la vitesse horizontale doit être nulle
	if p.VitesseX != 0 {
		t.Errorf("VitesseX devrait être égale à 0 lorsque RebondMur = false, obtenu : %f", p.VitesseX)
	}

	// La vitesse verticale doit correspondre à la gravité
	if p.VitesseY != config.General.Gravité {
		t.Errorf("VitesseY devrait être égale à la gravité (%f), obtenu : %f",
			config.General.Gravité, p.VitesseY)
	}

	// Vérification que la position X est dans les limites de la fenêtre
	if p.PositionX < 0 || p.PositionX >= float64(config.General.WindowSizeX) {
		t.Errorf("PositionX hors limites de la fenêtre : %f", p.PositionX)
	}

	// Vérification que la position Y est dans les limites de la fenêtre
	if p.PositionY < 0 || p.PositionY >= float64(config.General.WindowSizeY) {
		t.Errorf("PositionY hors limites de la fenêtre: %f", p.PositionY)
	}
}

// Test du cas :
// - Spawn aléatoire activé
// - Rebond sur les murs activé
// Objectif : vérifier que les vitesses sont suffisamment élevées
// et que les vitesses initiales sont bien sauvegardées.
func TestAddSysteme_RandomSpawn_Rebond(t *testing.T) {

	config.General.RandomSpawn = true
	config.General.RebondMur = true
	config.General.Gravité = 1.5
	config.General.WindowSizeX = 800
	config.General.WindowSizeY = 600

	p := AddSysteme()

	if p == nil {
		t.Fatal("La particule retournée est nil, ce qui ne devrait jamais arriver.")
	}

	// Les positions doivent toujours être dans la fenêtre
	if p.PositionX < 0 || p.PositionX >= float64(config.General.WindowSizeX) {
		t.Errorf("PositionX hors limites de la fenêtre : %f", p.PositionX)
	}
	if p.PositionY < 0 || p.PositionY >= float64(config.General.WindowSizeY) {
		t.Errorf("PositionY hors limites de la fenêtre : %f", p.PositionY)
	}

	// Avec rebond, la vitesse verticale doit être significative
	if p.VitesseY < 3 {
		t.Errorf("VitesseY devrait être >= 3 lorsque RebondMur = true, obtenu : %f", p.VitesseY)
	}

	// La vitesse horizontale doit être suffisamment grande dans un sens ou l’autre
	if !(p.VitesseX >= 3 || p.VitesseX <= -3) {
		t.Errorf("VitesseX devrait être >= 3 ou <= -3 lorsque RebondMur = true, obtenu : %f", p.VitesseX)
	}

	// Les vitesses initiales doivent correspondre aux vitesses de départ
	if p.VitesseInitialeX != p.VitesseX {
		t.Errorf("VitesseInitialeX devrait être égale à VitesseX (%f), obtenu : %f",
			p.VitesseX, p.VitesseInitialeX)
	}
	if p.VitesseInitialeY != p.VitesseY {
		t.Errorf("VitesseInitialeY devrait être égale à VitesseY (%f), obtenu : %f",
			p.VitesseY, p.VitesseInitialeY)
	}
}

// Test du cas :
// - Spawn non aléatoire
// Objectif : vérifier que la particule est créée au centre de la fenêtre
// avec des valeurs par défaut cohérentes.
func TestAddSysteme_notRandom(t *testing.T) {

	config.General.RandomSpawn = false // Mode déterministe
	config.General.RebondMur = false   // Ignoré dans cette branche
	config.General.WindowSizeX = 800
	config.General.WindowSizeY = 600

	p := AddSysteme()

	if p == nil {
		t.Fatal("La particule retournée est nil, ce qui ne devrait jamais arriver.")
	}

	// Position attendue : centre de la fenêtre
	expectedX := float64(config.General.WindowSizeX) / 2
	expectedY := float64(config.General.WindowSizeY) / 2

	if p.PositionX != expectedX {
		t.Errorf("PositionX incorrecte : attendu %f, obtenu %f", expectedX, p.PositionX)
	}

	if p.PositionY != expectedY {
		t.Errorf("PositionY incorrecte : attendu %f, obtenu %f", expectedY, p.PositionY)
	}

	// VX = randInt(-15..5) + randFloat() + 3  → intervalle attendu [-12 .. 9]
	if p.VitesseX < -12 || p.VitesseX > 9 {
		t.Errorf("VitesseX hors intervalle : obtenu %f (attendu entre -12 et 9)", p.VitesseX)
	}

	// VY = -randInt(0..9) + 3 → intervalle attendu [-7 .. 3]
	if p.VitesseY < -7 || p.VitesseY > 3 {
		t.Errorf("VitesseY hors intervalle : obtenu %f (attendu entre -7 et 3)", p.VitesseY)
	}

	// Vérification de la sauvegarde des vitesses initiales
	if p.VitesseInitialeX != p.VitesseX {
		t.Errorf("VitesseInitialeX incorrecte : attendu %f, obtenu %f",
			p.VitesseX, p.VitesseInitialeX)
	}

	if p.VitesseInitialeY != p.VitesseY {
		t.Errorf("VitesseInitialeY incorrecte : attendu %f, obtenu %f",
			p.VitesseY, p.VitesseInitialeY)
	}

	// Valeurs graphiques par défaut
	if p.ScaleX != 1.05 || p.ScaleY != 1.05 {
		t.Error("ScaleX ou ScaleY incorrect (devrait être 1.05)")
	}

	if p.Opacity != 1 {
		t.Error("Opacity incorrecte (devrait être 1)")
	}

	// Une particule nouvellement créée doit avoir un lifetime nul
	if p.Lifetime != 0 {
		t.Error("Lifetime incorrect (devrait être 0 à la création)")
	}
}
