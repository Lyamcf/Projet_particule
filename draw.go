package main

import (
	"fmt"
	"project-particles/assets"
	"project-particles/config"
	"project-particles/particle"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

// Draw se charge d'afficher à l'écran l'état actuel du système de particules
// g.system. Elle est appelée automatiquement environ 60 fois par seconde par
// la bibliothèque Ebiten. Cette fonction pourra être légèrement modifiée quand
// c'est précisé dans le sujet.

func (g *game) Draw(screen *ebiten.Image) {
	if config.General.Menu {
		// Affiche le fond du menu
		//screen.DrawImage(assets.FondImage, nil)

		// Dessiner les boutons
		g.playButton.Draw(screen)
		g.debugButton.Draw(screen)
		g.couleurButton.Draw(screen)
		g.RebondMurButton.Draw(screen)
		g.RandomSpawnButton.Draw(screen)
		g.FormButton.Draw(screen)
		g.SuiviButton.Draw(screen)
		g.couleurGlobButton.Draw(screen)

		// Ajouter des labels aux boutons pour indiquer leur fonction
		ebitenutil.DebugPrintAt(screen, "Lancer le jeu", g.playButton.X, g.playButton.Y-20)
		ebitenutil.DebugPrintAt(screen, "Mode Debug ", g.debugButton.X, g.debugButton.Y-20)
		ebitenutil.DebugPrintAt(screen, "Couleur ", g.couleurButton.X, g.couleurButton.Y-20)
		ebitenutil.DebugPrintAt(screen, "Rebond Mur ", g.RebondMurButton.X, g.RebondMurButton.Y-20)
		ebitenutil.DebugPrintAt(screen, "Random Spawn ", g.RandomSpawnButton.X, g.RandomSpawnButton.Y-20)
		ebitenutil.DebugPrintAt(screen, "Pas de forme (rouge/gris) Rectangle", g.FormButton.X-50, g.FormButton.Y-40)
		ebitenutil.DebugPrintAt(screen, "(cyan), cercle (magenta)", g.FormButton.X-25, g.FormButton.Y-20)
		ebitenutil.DebugPrintAt(screen, "Suivi de la souris", g.SuiviButton.X, g.SuiviButton.Y-20)
		ebitenutil.DebugPrintAt(screen, "Couleur pour tous", g.couleurGlobButton.X, g.couleurGlobButton.Y-20)
	} else {
		for e := g.system.Content.Front(); e != nil; e = e.Next() {

			p, ok := e.Value.(*particle.Particle)
			if ok {
				options := ebiten.DrawImageOptions{}
				options.GeoM.Rotate(p.Rotation)
				options.GeoM.Scale(p.ScaleX, p.ScaleY)
				options.GeoM.Translate(p.PositionX, p.PositionY)
				options.ColorM.Scale(p.ColorRed, p.ColorGreen, p.ColorBlue, p.Opacity)
				screen.DrawImage(assets.ParticleImage, &options)

			}
		}
	}

	if config.General.Debug {
		ebitenutil.DebugPrint(screen, fmt.Sprint(ebiten.CurrentTPS()))
	}

}
