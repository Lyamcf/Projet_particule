package particle

import (
	"project-particles/config"
	"testing"
)

// TestUpdateMouseFollow_TableDriven vérifie que la fonction UpdateMouseFollow
// met correctement à jour la position d'une particule en fonction de la position
// actuelle de la souris stockée dans config.General.
//
// Le test est de type "table-driven" : plusieurs cas de test sont définis dans
// une table afin de vérifier le comportement de la fonction avec différentes
// valeurs (origine, valeurs positives, négatives et décimales).
func TestUpdateMouseFollow_TableDriven(t *testing.T) {
	config.General.FollowMouse = true
	tests := []struct {
		name   string
		mouseX float64
		mouseY float64
	}{
		{"origine", 0, 0},
		{"valeurs positives", 100, 200},
		{"valeurs négatives", -50, -75},
		{"valeurs décimales", 12.5, 42.75},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			p := &Particle{}
			config.General.MouseX = tt.mouseX
			config.General.MouseY = tt.mouseY

			UpdateMouseFollow(p)

			if p.PositionX != tt.mouseX {
				t.Errorf("PositionX incorrecte, attendu %v, obtenu %v", tt.mouseX, p.PositionX)
			}

			if p.PositionY != tt.mouseY {
				t.Errorf("PositionY incorrecte, attendu %v, obtenu %v", tt.mouseY, p.PositionY)
			}
		})
	}
}
