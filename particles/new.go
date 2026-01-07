package particles

import (
	"container/list"
	
	"project-particles/config"
	"project-particles/particle"
)

func NewSystem() System {
	// Crée un nouveau système de particules initialisé avec le nombre de particules défini dans la configuration

	l := list.New()
	r:= init_re()
	for i := 0; i < config.General.InitNumParticles; i++ {
		l.PushFront(particle.AddSysteme())

		}
	
	return System{Content: l, 
        RecycledParticles: &r,}
}
