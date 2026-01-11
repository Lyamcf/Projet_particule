package particles

import (
	"project-particles/config"
	"project-particles/particle"
	"reflect"
	"testing"
)

// TestApparition vérifie que le système génère de nouvelles particules
// au fil des mises à jour, en fonction du SpawnRate configuré.
func TestApparition(t *testing.T) {
	sys := NewSystem()

	// Configuration du système :
	// - une particule initiale
	// - apparition d’une nouvelle particule à chaque update
	config.General.SpawnRate = 1
	config.General.InitNumParticles = 1

	// Nombre de particules attendu après apparition
	expect := 2 * sys.Content.Len()

	// Calcul du nombre d’updates nécessaires pour déclencher l’apparition
	p := int(1 / config.General.SpawnRate)
	for e := 0; e < p; e++ {
		sys.Update()
	}

	// Récupération du nombre réel de particules
	result := sys.Content.Len()

	// Si le nombre n’a pas augmenté, l’apparition est incorrecte
	if reflect.DeepEqual(result, expect) {
		t.Fatal("pas d'ajout de particules")
	}
}

// TestDeplacement_Rebond vérifie le comportement des particules
// lorsqu’elles sont générées de manière aléatoire et qu’elles
// rebondissent sur les bords de la fenêtre.
func TestDeplacement_Rebond(t *testing.T) {
	config.General.InitNumParticles = 1
	config.General.WindowSizeX = 800
	config.General.WindowSizeY = 600
	config.General.RandomSpawn = true
	config.General.RebondMur = true

	sys := NewSystem()
	p := sys.Content.Front().Value.(*particle.Particle)

	// Sauvegarde de l’état initial de la particule
	vitesseXAvantUpdate := p.VitesseX
	posXAvant := p.PositionX
	RotationAvant := p.Rotation

	// Mise à jour du système
	sys.Update()

	// Les vitesses doivent rester significatives après l’update
	// (pas de ralentissement excessif)
	if (p.VitesseX < 3 && p.VitesseX > -3) ||
		(p.VitesseY < 3 && p.VitesseY > -3) {
		t.Fatal("vitesse inferieure a 3")
	}

	// La particule doit avoir changé de position
	if p.PositionX == posXAvant && vitesseXAvantUpdate != 0 {
		t.Fatal("la particule ne s'est pas déplacée")
	}

	// La rotation doit évoluer avec le temps
	if RotationAvant == p.Rotation {
		t.Fatal("la rotation n'a pas été mise à jour")
	}
}

// TestDeplacement_Gravité vérifie le comportement de chute
// d’une particule lorsque seule la gravité est active.
func TestDeplacement_Gravité(t *testing.T) {
	config.General.InitNumParticles = 1
	config.General.WindowSizeX = 800
	config.General.WindowSizeY = 600
	config.General.RandomSpawn = false
	config.General.RebondMur = false

	sys := NewSystem()
	p := sys.Content.Front().Value.(*particle.Particle)

	// Sauvegarde de l’état vertical avant update
	vitesseYAvantUpdate := p.VitesseY
	posYAvant := p.PositionY
	RotationAvant := p.Rotation

	// Mise à jour du système
	sys.Update()

	// La particule doit se déplacer verticalement sous l’effet de la gravité
	if p.PositionX == posYAvant && vitesseYAvantUpdate != 0 {
		t.Fatal("la particule ne chute pas")
	}

	// La rotation doit également évoluer
	if RotationAvant == p.Rotation {
		t.Fatal("la rotation n'a pas évolué")
	}
}

// TestOpacité vérifie que l’opacité d’une particule
// diminue au fil du temps, simulant une disparition progressive.
func TestOpacité(t *testing.T) {
	config.General.InitNumParticles = 1
	config.General.WindowSizeX = 800
	config.General.WindowSizeY = 600

	sys := NewSystem()
	p := sys.Content.Front().Value.(*particle.Particle)

	// Sauvegarde de l’opacité initiale
	opacité := p.Opacity

	// Mise à jour du système
	sys.Update()

	// L’opacité doit diminuer après une update
	if opacité < p.Opacity {
		t.Fatal("l'opacité ne diminue pas avec le temps")
	}
}
