# Système de Particules en Go

Ce projet implémente un **système de particules** en Go en utilisant la bibliothèque [Ebiten](https://github.com/hajimehoshi/ebiten). L’objectif est de créer et gérer un ensemble de particules à l’écran avec des caractéristiques visuelles et physiques, et de permettre diverses extensions pour obtenir des effets visuels intéressants.  

---

## Table des matières

1. [Description générale](#description-générale)  
2. [Installation et exécution](#installation-et-exécution)  
3. [Organisation du projet](#organisation-du-projet)  
4. [Fonctionnement du système de particules](#fonctionnement-du-système-de-particules)  
5. [Extensions disponibles](#extensions-disponibles)  
6. [Configuration](#configuration)  
7. [Ebiten](#ebiten)  

---

## Description générale

Un **système de particules** permet de gérer un ensemble d’objets animés à l’écran, appelés particules. Chaque particule possède :  

- Des caractéristiques visuelles : position, rotation, taille, couleur, transparence.  
- Des caractéristiques dynamiques : vitesse, accélération, durée de vie, interactions.  

Le système gère :  

- La génération initiale et continue des particules.  
- La mise à jour régulière de leurs positions et propriétés.  
- Le recyclage des particules mortes.  

---

## Installation et exécution

1. Cloner le projet :  
```bash
git clone https://gitlab.univ-nantes.fr/pub/but/but1/r1.01/sae/tp1-1/eq_1-1_01_berhamel-lea_chatelet-fromont-lyam.git
cd eq_1-1_01_berhamel-lea_chatelet-fromont-lyam
```
2. Lancer le programme :
```bash
go run .
```

3. Configurer le projet via config.json pour ajuster :

- Taille et titre de la fenêtre
- Image des particules
- Mode debug
- Paramètres du système de particules (nombre de particules, vitesse, gravité, durée de vie, etc...)

---

## Organisation du projet

### Fichiers principaux à la racine

- `main.go`                : Point d'entrée du programme  
- `draw.go`                : Dessin des éléments à l'écran  
- `game.go`                : Gestion de l'état global du jeu/système  
- `layout.go`              : Gestion de la disposition à l'écran  
- `update.go`              : Mise à jour générale du jeu  
- `go.mod / go.sum`        : Modules Go  
- `config.json`            : Fichier de configuration principal  

### Dossiers

#### assets/
Contient les images et ressources utilisées par le projet  

#### config/
Gestion de la configuration  
- `getconfig.go`           : Lecture des paramètres depuis `config.json`  
- `type.go`                : Types liés à la configuration  

#### particles/
Code principal du système de particules  
- `type.go`                : Définition des types `System` et `Particle`  
- `new.go`                 : Initialisation du système (`NewSystem`)  
- `inserer.go`             : Gestion de l’insertion des particules  
- `Recyclage_particule.go` : Réutilisation des particules mortes  
- `retirer.go`             : Suppression des particules mortes  
- `update.go`              : Mise à jour des particules (`Update`)  

#### particule/
Fonctions spécifiques aux particules  
- `ajouter.go`             : Création et ajout de nouvelles particules  
- `couleur.go`             : Gestion et modification des couleurs  
- `EstparticuleDanscadre.go`: Vérification si une particule est dans le cadre  
- `form_generator.go`      : Gestion des formes de génération  
- `generator_mobile.go`    : Gestion du générateur mobile qui suit la souris grâce à Ebiten
- `type.go`                : Définition des types spécifiques aux particules  

#### button/
Gestion des boutons et interface  
- `Draw.go`                : Dessin des boutons  
- `Type.go`                : Définition des types de boutons  
- `Update.go`              : Mise à jour des boutons  

---

## Fonctionnement du système de particules

### Initialisation
- `NewSystem()` crée un ensemble de particules selon `InitNumParticles` et leur position initiale (aléatoire ou fixe).  
- Chaque particule a une taille, couleur et transparence définies par défaut, ainsi qu’une vitesse initiale aléatoire.  

### Mise à jour
- `Update()` est appelée 60 fois par seconde.  
- Elle déplace chaque particule selon sa vitesse.  
- Elle peut générer de nouvelles particules selon `SpawnRate`.  

### Gestion de la visibilité et durée de vie
- Les particules mortes (hors écran ou ayant dépassé leur durée de vie) sont retirées ou réutilisées pour optimiser la mémoire.  

---

## Extensions disponibles

Le projet permet d’ajouter et activer des extensions via `config.json` :  

- **Gravité** : ajout d’une accélération verticale sur chaque particule.  
- **Sortie de l’écran** : suppression ou arrêt de mise à jour des particules hors de l’écran.  
- **Durée de vie** : disparition progressive ou instantanée des particules après un certain temps.  
- **Variation visuelle** : modification dynamique de la couleur, taille, rotation ou transparence.  
- **Forme du générateur** : possibilité d’engendrer des particules sur des formes (point, cercle, etc.).  
- **Générateur mobile** : déplacement du générateur pour suivre un objet ou la souris.  
- **Modification dynamique** : ajustement des paramètres à l’exécution via une interface.  
- **Optimisation mémoire** : suppression ou réutilisation des particules mortes pour éviter la surconsommation mémoire.  
- **Collisions** : détection et réaction aux collisions entre particules.  

---

## Configuration

Le fichier `config.json` permet de paramétrer différents aspects du projet, notamment la fenêtre, les particules et les extensions activables :  

- `WindowWidth`, `WindowHeight`, `WindowTitle` : dimensions et titre de la fenêtre  
- `ParticleImage` : image utilisée pour les particules  
- `Debug` : affichage des FPS  
- `InitNumParticles`, `RandomSpawn`, `SpawnX`, `SpawnY` : gestion de la position et du nombre initial de particules  
- `SpawnRate`, `SpawnNumber` : taux et nombre de particules générées par mise à jour  
- `Gravité` : accélération verticale appliquée aux particules  
- `Largeur`, `RectWidth`, `RectHeight`, `CircleRadius` : paramètres pour formes du générateur  
- `RebondMur` : gestion des collisions avec les bords de la fenêtre  
- `VitesseRotation` : rotation des particules  
- `MaxLifetime` : durée de vie maximale des particules  
- `Menu` : activation de l’interface/menu  
- `Couleur`, `Red`, `Green`, `Blue`, `SigneR`, `SigneG`, `SigneB`, `GlobalCouleur` : gestion des couleurs des particules  
- `GeneratorType` : type de générateur (`point`, `circle`, etc.)  
- `FollowMouse`, `MouseX`, `MouseY` : gestion du générateur mobile  
- `Suivi` : activation du suivi des particules ou du générateur  

### Exemple de `config.json` :

```json
{
	"WindowTitle": "Project particles",
	"WindowSizeX": 800,
    "WindowSizeY": 600,
	"ParticleImage": "assets/particleinit.png",
	"Debug": true,
	"InitNumParticles": 20,
	"RandomSpawn": true,
	"SpawnX": 300,
	"SpawnY": 400,
	"SpawnRate": 1,
	"SpawnNumber" : 0,
	"Gravité" : 9.89,
	"Largeur" : 10,
	"RebondMur" : true,
	"VitesseRotation" : 0,
	"MaxLifetime" : 480,
	"Menu": true,
	"Couleur": false,
	"GeneratorType": "circle",
	"RectWidth": 300,
	"RectHeight": 150,
	"CircleRadius": 100,
	"FollowMouse": true,
	"MouseX": 1,
	"MouseY": 1,
	"Red": 1,                     
	"Blue":  1,                   
	"Green":1,
	"SigneR":false,
	"SigneB":false,
	"SigneG":false,
	"Suivi":true,
	"GlobalCouleur": false
}
```

## Ebiten

Le projet utilise la bibliothèque [Ebiten](https://github.com/hajimehoshi/ebiten) pour l'affichage et la gestion des entrées.  

Ebiten fonctionne selon un **cycle de jeu** :

1. `Update()` : appelée exactement 60 fois par seconde.  
   - Gère la mise à jour des particules via `g.system.Update()`.  
   - Permet également de gérer le menu et les interactions avec les boutons.
2. `Draw()` : dessine les particules et l'interface à l'écran.  
3. `Layout()` : définit la taille de la fenêtre.

### Gestion des boutons et du menu

Lorsque le menu est actif (`config.General.Menu = true`) :  
- Les boutons sont mis à jour (`Update()`), et leur état change en fonction de la souris.  
- On peut activer/désactiver des options du jeu, comme :
  - Mode debug (`Debug`)  
  - Couleur globale ou locale des particules (`Couleur`, `GlobalCouleur`)  
  - Suivi du générateur par la souris (`FollowMouse`)  
  - Rebond des particules sur les murs (`RebondMur`)  
  - Génération aléatoire ou fixe (`RandomSpawn`)  
  - Forme du générateur (`GeneratorType`)  

### Lancement et interaction

- Quand le menu est désactivé, le système de particules est mis à jour automatiquement.  
- Un clic gauche sur la fenêtre relance le menu et réinitialise le système de particules.  

### Fonction Update() du jeu

- Vérifie l’état du menu et met à jour les boutons en conséquence.  
- Met à jour le système de particules uniquement si le menu est fermé.  
- Chaque bouton change de couleur pour refléter son état actif ou inactif :
  - Vert : activé  
  - Rouge : désactivé  
  - Gris : inactif selon certaines conditions  

Ainsi, Ebiten permet de gérer facilement :
- Le rendu des particules
- Les interactions avec la souris et le clavier
- La cadence régulière de mise à jour (60 FPS)
