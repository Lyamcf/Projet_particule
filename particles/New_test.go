package particles

import (
	"project-particles/config"
	"project-particles/particle"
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
func TestNbParticule_beaucoup(t *testing.T) {
	config.General.InitNumParticles = 100000
	expect := config.General.InitNumParticles
	result := NewSystem().Content.Len()

	if !reflect.DeepEqual(result, expect) {

		t.Fatal("Attendu :", expect, " fourni :", result)
	}
}
func TestIn(t *testing.T) {
	sys := NewSystem()
	for e := sys.Content.Front(); e != nil; e = e.Next() {
		p := e.Value.(*particle.Particle)
		if p.PositionY <= float64(config.General.WindowSizeY) == false || p.PositionX <= float64(config.General.WindowSizeX) == false || p.PositionY >= 0 == false || p.PositionX >= 0 == false {
			t.Fatal("pas dans le cadre")

		}
	}
}
