package particles

import (
	"project-particles/config"
	"project-particles/particle"
	"reflect"
	"testing"
)

func TestApparition(t *testing.T) {
	sys := NewSystem()
	config.General.SpawnRate = 1
	config.General.InitNumParticles = 1
	expect := 2 * sys.Content.Len()
	p := int(1 / config.General.SpawnRate)
	for e := 0; e < p; e++ {
		sys.Update()
	}
	result := sys.Content.Len()
	if reflect.DeepEqual(result, expect) {
		t.Fatal("pas d'ajout")
	}
}

func TestDeplacement_Rebond(t *testing.T) {
	config.General.InitNumParticles = 1
	config.General.WindowSizeX = 800
	config.General.WindowSizeY = 600
	config.General.RandomSpawn = true
	config.General.RebondMur = true

	sys := NewSystem()
	p := sys.Content.Front().Value.(*particle.Particle)
	vitesseXAvantUpdate := p.VitesseX
	posXAvant := p.PositionX
	RotationAvant := p.Rotation
	sys.Update()
	if (p.VitesseX < 3 && p.VitesseX > -3) || (p.VitesseY < 3 && p.VitesseY > -3) {
		t.Fatal("vitesse inferieur a 3")
	}
	if p.PositionX == posXAvant && vitesseXAvantUpdate != 0 {
		t.Fatal("pas de déplacement")
	}
	if RotationAvant == p.Rotation {
		t.Fatal("pas de rotation")
	}
}
func TestDeplacement_Gravité(t *testing.T) {
	config.General.InitNumParticles = 1
	config.General.WindowSizeX = 800
	config.General.WindowSizeY = 600
	config.General.RandomSpawn = false
	config.General.RebondMur = false

	sys := NewSystem()
	p := sys.Content.Front().Value.(*particle.Particle)
	vitesseYAvantUpdate := p.VitesseY
	posYAvant := p.PositionY
	RotationAvant := p.Rotation
	sys.Update()
	if p.PositionX == posYAvant && vitesseYAvantUpdate != 0 {
		t.Fatal("pas de Chute")
	}
	if RotationAvant == p.Rotation {
		t.Fatal("pas de rotation")
	}
}

func TestOpacité(t *testing.T) {
	config.General.InitNumParticles = 1
	config.General.WindowSizeX = 800
	config.General.WindowSizeY = 600

	sys := NewSystem()
	p := sys.Content.Front().Value.(*particle.Particle)
	opacité := p.Opacity
	sys.Update()
	if opacité < p.Opacity {
		t.Fatal("pas de disparition dans le temps")
	}
}
