package particles

import (
	"container/list"
	
	"project-particles/config"
	"project-particles/particle"
)

func NewSystem() System {
	// Crée un nouveau système de particules initialisé avec le nombre de particules défini dans la configuration

	l := list.New()
	for i := 0; i < config.General.InitNumParticles; i++ {
		r:= init_re()
		l.PushFront(particle.AddSysteme())

		}
	
	return System{Content: l}
}
