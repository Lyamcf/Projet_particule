package particles
import ("project-particles/particle"
	"math/rand"
	"project-particles/config"
	
	)	

	// Ajoute une particule au système de particules
	// Si des particules recyclables sont disponibles, réutilise l'une d'entre elles
	// Sinon creer une nouvelle particule
	// Permet d'optimiser la gestion de la mémoire 

func Ajsysteme(s *System)  {
	p,vide :=    s.RecycledParticles.enlever() 
	if  vide {
		s.Content.PushBack(particle.AddSysteme())
	}
	// VX et VY correspond a la vitesse de la particule a la création
	// Permet d'avoir une vitesse positif ou négatifs a l'initialisation
	if config.General.RandomSpawn {
		VX := 0.0
		VY := 1 * config.General.Gravité
		if config.General.RebondMur {
			// Initialisation d'une Vitesse  random >3
			VY = float64(rand.Intn(11)) + 3
			VX = float64(rand.Intn(11)) + 3
			if rand.Intn(2) == 1 {
				VX = -VX
			}
			if rand.Intn(2) == 1 {
				VX = -VX
			}

		
		
			//réafectation de la particule de la particule
			p.PositionX= float64(rand.Intn(config.General.WindowSizeX-1)) + rand.Float64()
			p.PositionY= float64(rand.Intn(config.General.WindowSizeY-2)) + rand.Float64()

			p.VitesseX=         VX 
			p.VitesseInitialeX= VX 
			p.VitesseY=         VY 
			p.VitesseInitialeY= VY 
			p.ScaleX=           1.05 
			 p.ScaleY= 1.05 
			p.ColorRed= 1 
			 p.ColorGreen= 1 
			 p.ColorBlue= 1 
			p.Opacity=         1 
			p.VitesseRotation= 0.05 
			p.Lifetime=        0 
			p.Active=         true 
		}
	} else {
		VX := float64(rand.Intn(5-(-15)+1)-15) + rand.Float64() + 3
		VY := -float64(rand.Intn(10)) + 3
		
			p.PositionX=        float64(config.General.WindowSizeX) / 2 
			p.PositionY=        float64(config.General.WindowSizeY) / 2 
			p.VitesseX=         VX 
			p.VitesseInitialeX= VX 
			p.VitesseY=         VY 
			p.VitesseInitialeY= VY 
			p.ScaleX=           1.05  
			p.ScaleY= 1.05 
			p.ColorRed= 1 
			 p.ColorGreen= 1  
			 p.ColorBlue= 1 
			p.Opacity=         1 
			p.VitesseRotation= 0.05 
			p.Lifetime=        0 
			p.Active=         true 
		}
	}
