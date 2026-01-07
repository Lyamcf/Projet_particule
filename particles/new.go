package particles

import (
	"container/list"
	
	"project-particles/config"
	"project-particles/particle"
)

func NewSystem() System {
	// Création d'un nouveuax systeme en prenant en compte les differentte valeur de Config
	//2 manière d'apparition soit aléatoirement soit au centre en fontaine.

	l := list.New()
	for i := 0; i < config.General.InitNumParticles; i++ {
		// VX et VY correspond a la vitesse de la particule a la création
		// Permet d'avoir une vitesse positif ou négatifs a l'initialisation
		l.PushFront(particle.AddSysteme())

		}
	
	return System{Content: l}
}
