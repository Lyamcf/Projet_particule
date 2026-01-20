package particle

import (
	"math/rand"

	"project-particles/config"
)

func Update_couleur() {

	//Cette fonction Permet de mettre a jour les couleur quand l'option de couleur st activé

	// on modifie la valeur entre 0 et 1 en pensan à changer le signe vers lequel on ajout ou soustrait 0.01 pour pas depasser les veleur

	// Variable temporaire qui permet de choisir une des trois valeure de couleure à modifier

	temp := rand.Intn(3)

	if temp == 0 {

		if config.General.SigneR {

			config.General.Red += 0.01

		} else {

			config.General.Red -= 0.01

		}

		if config.General.Red > 0.99 || config.General.Red < 0.01 {

			config.General.SigneR = !config.General.SigneR

		}

	} else if temp == 1 {

		if config.General.SigneG {

			config.General.Green += 0.01

		} else {

			config.General.Green -= 0.01

		}

		if config.General.Green > 0.99 || config.General.Green < 0.01 {

			config.General.SigneG = !config.General.SigneG

		}

	} else if temp == 2 {

		if config.General.SigneB {

			config.General.Blue += 0.01

		} else {

			config.General.Blue -= 0.01

		}

		if config.General.Blue > 0.99 || config.General.Blue < 0.01 {

			config.General.SigneB = !config.General.SigneB

		}

	}

	if config.General.Red+config.General.Green+config.General.Blue < 0.8 {
		config.General.SigneB = true
		config.General.SigneG = true
		config.General.SigneR = true
	}

}
