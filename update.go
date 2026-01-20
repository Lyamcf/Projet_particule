package main

import (
	"image/color"
	"project-particles/config"

	"project-particles/particles"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// Update se charge d'appeler la fonction Update du système de particules
// g.system. Elle est appelée automatiquement exactement 60 fois par seconde par
// la bibliothèque Ebiten. Cette fonction ne devrait pas être modifiée sauf
// pour les deux dernières extensions.

func (g *game) Update() error {

	// regarde si on est dans le menu
	if config.General.Menu {

		g.playButton.Update()
		if g.playButton.IsHovered && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
			// si on clique sur le bouton play on lance le jeu
			config.General.Menu = false
		}

		// Mise à jour des autres boutons
		// Change leur état et couleur en fonction du clic
		// Permet de modifier les options du jeu dans config
		g.debugButton.Update()
		if g.debugButton.IsHovered && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {

			config.General.Debug = !config.General.Debug

			if config.General.Debug {
				g.debugButton.Color = color.RGBA{0, 255, 0, 255} // Vert
			} else {
				g.debugButton.Color = color.RGBA{255, 0, 0, 255} // Rouge
			}
		}

		g.couleurButton.Update()
		if g.couleurButton.IsHovered && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
			config.General.Couleur = !config.General.Couleur

			if config.General.Couleur {
				g.couleurButton.Color = color.RGBA{0, 255, 0, 255}     // Vert
				g.couleurGlobButton.Color = color.RGBA{255, 0, 0, 255} // Rouge (inactif)
				config.General.GlobalCouleur = false
			} else {
				g.couleurButton.Color = color.RGBA{255, 0, 0, 255}         // Rouge
				g.couleurGlobButton.Color = color.RGBA{163, 163, 163, 255} // gris (inactif)
				config.General.GlobalCouleur = false
			}
		}
		g.couleurGlobButton.Update()
		if g.couleurGlobButton.IsHovered && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
			config.General.GlobalCouleur = !config.General.GlobalCouleur
			if config.General.Couleur {
				if config.General.GlobalCouleur {
					g.couleurGlobButton.Color = color.RGBA{0, 255, 0, 255} // Vert
				} else {
					g.couleurGlobButton.Color = color.RGBA{255, 0, 0, 255} // Rouge
				}
			}
		}
		g.SuiviButton.Update()
		if g.SuiviButton.IsHovered && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
			config.General.FollowMouse = !config.General.FollowMouse
			if config.General.FollowMouse {
				g.SuiviButton.Color = color.RGBA{0, 255, 0, 255} // Vert*

			} else {
				g.SuiviButton.Color = color.RGBA{255, 0, 0, 255} // Rouge
			}
			if config.General.RandomSpawn {
				g.SuiviButton.Color = color.RGBA{163, 163, 163, 255} // gris (inactif)
			}
		}

		g.RebondMurButton.Update()
		if g.RebondMurButton.IsHovered && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
			config.General.RebondMur = !config.General.RebondMur

			if config.General.RebondMur {
				g.RebondMurButton.Color = color.RGBA{0, 255, 0, 255} // Vert
			} else {
				g.RebondMurButton.Color = color.RGBA{255, 0, 0, 255} // Rouge
			}
		}

		g.RandomSpawnButton.Update()
		if g.RandomSpawnButton.IsHovered && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
			config.General.RandomSpawn = !config.General.RandomSpawn

			if config.General.RandomSpawn {
				g.RandomSpawnButton.Color = color.RGBA{0, 255, 0, 255} // Vert*
				config.General.GeneratorType = ""
				g.FormButton.Color = color.RGBA{163, 163, 163, 255}  // gris (inactif)
				g.SuiviButton.Color = color.RGBA{163, 163, 163, 255} // gris (inactif)
			} else {
				g.RandomSpawnButton.Color = color.RGBA{255, 0, 0, 255} // Rouge
				config.General.GeneratorType = ""
				config.General.FollowMouse = false
				g.FormButton.Color = color.RGBA{255, 0, 0, 255}  // Rouge (Pas de forme)
				g.SuiviButton.Color = color.RGBA{255, 0, 0, 255} // Rouge (Pas de forme)
			}
		}
		g.FormButton.Update()
		if g.FormButton.IsHovered && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
			if config.General.RandomSpawn {
				config.General.GeneratorType = ""
				g.FormButton.Color = color.RGBA{163, 163, 163, 255} // gris (inactif)
			} else if config.General.GeneratorType == "" {
				config.General.GeneratorType = "rectangle"
				g.FormButton.Color = color.RGBA{67, 246, 247, 255} // Bleu (rectangle)
			} else if config.General.GeneratorType == "rectangle" {
				config.General.GeneratorType = "circle"
				g.FormButton.Color = color.RGBA{247, 67, 226, 255} // mauve (cercle)

			} else {
				config.General.GeneratorType = ""
				g.FormButton.Color = color.RGBA{255, 0, 0, 255} // Rouge (Pas de forme)
			}
		}
		g.SuiviButton.Update()
		if g.SuiviButton.IsHovered && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
			config.General.FollowMouse = !config.General.FollowMouse
			if config.General.FollowMouse {
				g.SuiviButton.Color = color.RGBA{0, 255, 0, 255} // Vert*

			} else {
				g.SuiviButton.Color = color.RGBA{255, 0, 0, 255} // Rouge
			}
			if config.General.RandomSpawn {
				g.SuiviButton.Color = color.RGBA{163, 163, 163, 255} // gris (inactif)
			}
		}

	} else {
		// Lance le systeme de particule
		g.system.Update()
		if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
			config.General.Menu = true
			g.system = particles.NewSystem()
		}
	}

	return nil
}
