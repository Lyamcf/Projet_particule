package config

// Config définit les champs qu'on peut trouver dans un fichier de config.
// Dans le fichier les champs doivent porter le même nom que dans le type si
// dessous, y compris les majuscules. Tous les champs doivent obligatoirement
// commencer par des majuscules, sinon il ne sera pas possible de récupérer
// leurs valeurs depuis le fichier de config.
// Vous pouvez ajouter des champs et ils seront automatiquement lus dans le
// fichier de config. Vous devrez le faire plusieurs fois durant le projet.
type Config struct {
	WindowTitle              string
	WindowSizeX, WindowSizeY int
	ParticleImage            string
	Debug                    bool
	InitNumParticles         int
	RandomSpawn              bool
	SpawnX, SpawnY           int
	SpawnRate                float64
	SpawnNumber              float64
	Gravité                  float64
	Largeur                  int
	RebondMur                bool    //Permet de savoir si les particule vont rebondire sur les mur
	MaxLifetime              int     // temps de vie d'une particule
	Dx                       float64 //JFB largeur du sprite
	Dy                       float64 //JFB hauteur du sprite
	Menu                     bool    //Permet de savoir si on est dans le menu ou pas
	Couleur                  bool    //active la couleur des particules
	GeneratorType            string
<<<<<<< HEAD
	RectWidth                int
	RectHeight               int
	CircleRadius             int
	FollowMouse              bool
	MouseX                   float64
	MouseY                   float64
=======
	RectX                    int
	RectY                    int
	RectWidth                int
	RectHeight               int
	CircleCenterX            int
	CircleCenterY            int
	CircleRadius             int
	Red                      float64
	Blue                     float64
	Green                    float64
	SigneR                   bool
	SigneB                   bool
	SigneG                   bool
>>>>>>> refs/remotes/origin/main
}

var General Config
