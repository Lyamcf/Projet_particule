package particle

import (
	"math"
	"math/rand"
	"project-particles/config"
	"testing"
)

// TestUpdateCouleur_Bornes vérifie que les composantes
// de couleur restent toujours dans l'intervalle [0,1].
func TestUpdateCouleur_Bornes(t *testing.T) {

	rand.Seed(1)

	config.General.Red = 0.5
	config.General.Green = 0.5
	config.General.Blue = 0.5

	config.General.SigneR = true
	config.General.SigneG = true
	config.General.SigneB = true

	for i := 0; i < 1000; i++ {
		Update_couleur()

		if config.General.Red < 0 || config.General.Red > 1 ||
			config.General.Green < 0 || config.General.Green > 1 ||
			config.General.Blue < 0 || config.General.Blue > 1 {
			t.Fatal("une composante de couleur sort des bornes [0,1]")
		}
	}
}

// TestUpdateCouleur_AbsenceNaN vérifie que la fonction
// ne génère jamais de valeurs NaN ou infinies.
func TestUpdateCouleur_AbsenceNaN(t *testing.T) {

	rand.Seed(42)

	config.General.Red = 0.5
	config.General.Green = 0.5
	config.General.Blue = 0.5

	for i := 0; i < 1000; i++ {
		Update_couleur()

		if math.IsNaN(config.General.Red) || math.IsInf(config.General.Red, 0) ||
			math.IsNaN(config.General.Green) || math.IsInf(config.General.Green, 0) ||
			math.IsNaN(config.General.Blue) || math.IsInf(config.General.Blue, 0) {
			t.Fatal("valeur NaN ou Inf détectée dans les couleurs")
		}
	}
}

// TestUpdateCouleur_InversionSigne vérifie que le signe
// s'inverse correctement lorsque la couleur dépasse une borne.
func TestUpdateCouleur_InversionSigne(t *testing.T) {

	rand.Seed(0)

	config.General.Red = 0.99
	config.General.SigneR = true

	// On force plusieurs appels pour être sûr
	for i := 0; i < 10; i++ {
		Update_couleur()
	}

	if config.General.SigneR {
		t.Fatal("le signe rouge aurait dû s'inverser après dépassement de la borne")
	}
}

// TestUpdateCouleur_SommeFaible vérifie que lorsque la somme
// des composantes est trop faible, tous les signes sont remis à true.
func TestUpdateCouleur_SommeFaible(t *testing.T) {

	config.General.Red = 0.1
	config.General.Green = 0.1
	config.General.Blue = 0.1

	config.General.SigneR = false
	config.General.SigneG = false
	config.General.SigneB = false

	Update_couleur()

	if !config.General.SigneR || !config.General.SigneG || !config.General.SigneB {
		t.Fatal("les signes auraient dû être réinitialisés à true")
	}
}
