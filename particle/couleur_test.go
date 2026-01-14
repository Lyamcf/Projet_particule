package particle

import (
	"project-particles/config"
	"testing"
)

func TestCouleur_change(t *testing.T) {
	// permet de tester la fonction Update couleur que la couleur aie bien changer
	config.General.Couleur = true
	config.General.SigneR = true
	config.General.SigneB = true
	config.General.SigneG = true
	config.General.Red = 0.99
	config.General.Blue = 0.99
	config.General.Green = 0.99
	Update_couleur()
	if config.General.SigneG && config.General.SigneR && config.General.SigneB {
		t.Fatal("change pas de signe")
	}
	if config.General.Red == 0.99 && config.General.Blue == 0.99 && config.General.Green == 0.99 {
		t.Fatal("change pas de valeur")
	}
}
