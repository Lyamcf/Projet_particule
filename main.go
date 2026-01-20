package main

import (
	"image/color"
	"log"

	"project-particles/assets"
	"project-particles/button"
	"project-particles/config"
	"project-particles/particles"

	"github.com/hajimehoshi/ebiten/v2"
)

// main est la fonction principale du projet. Elle commence par lire le fichier
// de configuration, puis elle charge en mémoire l'image d'une particule. Elle
// initialise ensuite la fenêtre d'affichage, puis elle crée un système de
// particules encapsulé dans un "game" et appelle la fonction RunGame qui se
// charge de faire les mise-à-jour (Update) et affichages (Draw) de manière
// régulière.

func main() {

	config.Get("config.json")
	assets.Get()

	ebiten.SetWindowTitle(config.General.WindowTitle)
	ebiten.SetWindowSize(config.General.WindowSizeX, config.General.WindowSizeY)

	// Initialisation des boutons du menu avec leurs positions, tailles et couleurs on les met au millieu de l'ecran
	btnPlay := button.Button{
		X: config.General.WindowSizeX/2 - 50, Y: 100, W: 100, H: 50,
		Label: "PLAY",
		Color: color.RGBA{255, 153, 0, 255},
	}

	colDebug := color.RGBA{255, 0, 0, 255} // Rouge (False)
	if config.General.Debug {
		colDebug = color.RGBA{0, 255, 0, 255} // Vert (True)
	}

	btnDebug := button.Button{
		X: config.General.WindowSizeX/2 - 50, Y: 200, W: 100, H: 50,
		Label: "DEBUG",
		Color: colDebug,
	}

	colRebondMur := color.RGBA{255, 0, 0, 255} // Rouge (False)
	if config.General.RebondMur {
		colRebondMur = color.RGBA{0, 255, 0, 255} // Vert (True)
	}

	btnRebondMur := button.Button{
		X: config.General.WindowSizeX/2 - 50, Y: 300, W: 100, H: 50,
		Label: "REBOND",
		Color: colRebondMur,
	}

	colRandomSpawn := color.RGBA{255, 0, 0, 255} // Rouge (False)
	if config.General.RandomSpawn {
		colRandomSpawn = color.RGBA{0, 255, 0, 255} // Vert (True)
	}

	btnRandomSpawn := button.Button{
		X: config.General.WindowSizeX/2 - 50, Y: 400, W: 100, H: 50,
		Label: "RANDOM",
		Color: colRandomSpawn,
	}

	colCouleur := color.RGBA{255, 0, 0, 255} // Rouge (False)
	if config.General.Couleur {
		colCouleur = color.RGBA{0, 255, 0, 255} // Vert (True)
	}

	btnCouleur := button.Button{
		X: config.General.WindowSizeX/2 - 50, Y: 500, W: 100, H: 50,
		Label: "COULEUR",
		Color: colCouleur,
	}

	colCouleurGLob := color.RGBA{255, 0, 0, 255} // Rouge (False)
	if config.General.GlobalCouleur {
		colCouleurGLob = color.RGBA{0, 255, 0, 255} // Vert (True)
	}
	if !config.General.Couleur {
		colCouleurGLob = color.RGBA{163, 163, 163, 255} // gris (inactif)
	}

	btnCouleurGlob := button.Button{
		X: config.General.WindowSizeX/2 + 150, Y: 500, W: 100, H: 50,
		Label: "COULEUR",
		Color: colCouleurGLob,
	}

	colForm := color.RGBA{255, 0, 0, 255} // Rouge (Pas de forme)
	if config.General.GeneratorType == "rectangle" {
		colForm = color.RGBA{67, 246, 247, 255} // Bleu (rectangle)
	}
	if config.General.GeneratorType == "circle" {
		colForm = color.RGBA{247, 67, 226, 255} // mauve (cercle)
	}
	if config.General.RandomSpawn {
		colForm = color.RGBA{163, 163, 163, 255} // gris (inactif)
	}

	btnForm := button.Button{
		X: config.General.WindowSizeX/2 + 150, Y: 400, W: 100, H: 50,
		Label: "FORM",
		Color: colForm,
	}
	colSuivi := color.RGBA{255, 0, 0, 255}
	if config.General.FollowMouse {
		colSuivi = color.RGBA{0, 255, 0, 255}
	}
	if config.General.RandomSpawn {
		colSuivi = color.RGBA{163, 163, 163, 255} // gris (inactif)
	}

	btnSuivi := button.Button{
		X: config.General.WindowSizeX/2 - 250, Y: 400, W: 100, H: 50,
		Label: "SUIVI",
		Color: colSuivi,
	}

	g := game{
		system:            particles.NewSystem(),
		playButton:        btnPlay,
		debugButton:       btnDebug,
		couleurButton:     btnCouleur,
		couleurGlobButton: btnCouleurGlob,
		RebondMurButton:   btnRebondMur,
		RandomSpawnButton: btnRandomSpawn,
		FormButton:        btnForm,
		SuiviButton:       btnSuivi,
	}

	err := ebiten.RunGame(&g)
	if err != nil {
		log.Print(err)
	}
}
