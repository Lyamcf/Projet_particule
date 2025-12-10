package particles

import (
	"project-particles/config"
	"reflect"
	"testing"
)

func TestNbParticule(t *testing.T) {
	expect := config.General.InitNumParticles
	result := NewSystem().Content.Len()

	if !reflect.DeepEqual(result, expect) {

		t.Fatal("Attendu :", expect, " fourni :", result)
	}
}

func TestIn(t *testing.T) {
	sys := NewSystem()
	for e := sys.Content.Front(); e != nil; e = e.Next() {
		p := e.Value.(*Particle)
		if p.PositionY <= float64(config.General.WindowSizeY) == false || p.PositionX <= float64(config.General.WindowSizeX) == false || p.PositionY >= 0 == false || p.PositionX >= 0 == false {
			t.Fatal("pas dans le cadre")

		}
	}
}
func TestAdd(t *testing.T) {
	p := AddSysteme()

	if p == nil {
		t.Fatal("pas d'ajout")
	}
	if p.PositionY <= float64(config.General.WindowSizeY) == false || p.PositionX <= float64(config.General.WindowSizeX) == false || p.PositionY >= 0 == false || p.PositionX >= 0 == false {
		t.Fatal("pas dans le cadre")
	}
}

func TestApparition(t *testing.T) {
	sys := NewSystem()
	expect := 2 * sys.Content.Len()
	p := int(1 / config.General.SpawnRate)
	for e := 0; e < p; e++ {
		sys.Update()
	}
	result := sys.Content.Len()
	if !reflect.DeepEqual(result, expect) {
		t.Fatal("pas d'ajout")
	}
}

func TestDeplacement(t *testing.T) {
	config.General.InitNumParticles = 1
	config.General.WindowSizeX = 800
	config.General.WindowSizeY = 600

	sys := NewSystem()
	p := sys.Content.Front().Value.(*Particle)
	vitesseXAvantUpdate := p.VitesseX
	posXAvant := p.PositionX
	RotationAvant := p.Rotation
	sys.Update()
	if p.PositionX == posXAvant && vitesseXAvantUpdate != 0 {
		t.Fatal("pas de déplacement")
	}
	if RotationAvant == p.Rotation {
		t.Fatal("pas de rotation")
	}
}
