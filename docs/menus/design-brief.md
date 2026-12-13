# Brief design — Menus

À coller dans Claude Design (résultat : `menus-design/`). Ce brief est autonome : il ne suppose aucune connaissance de la
spec complète (`docs/specs/menus.md`).

---

## Le produit

**Menus** est une web app personnelle (un seul utilisateur, privée) pour :

1. ranger ses recettes (photo, ingrédients avec quantités, épices, étapes, macros) ;
2. les parcourir et les modifier ;
3. choisir quelques recettes avec un nombre de portions pour chacune, obtenir **une liste
   de courses additionnée**, puis l'envoyer dans l'app **Rappels** de l'iPhone.

Elle s'utilise **surtout sur iPhone** : installée sur l'écran d'accueil, ouverte en plein
écran, souvent d'une main, en cuisine ou au supermarché. Elle doit aussi rester
confortable sur un ordinateur. L'interface est **en français**.

## Direction visuelle

Elle est libre. Propose **2 ou 3 directions** contrastées avant de détailler les écrans,
par exemple :
- chaleureuse et gourmande, avec des tons crème et terracotta ;
- épurée façon carnet de cuisine ;
- vive et graphique.

Les photos de plats doivent rester les vedettes, et l'interface les met en valeur sans les
concurrencer.

Contraintes :
- **thème clair et thème sombre**, qui suivent le réglage du système ;
- ressenti d'**app native iOS** : barre d'onglets en bas, grandes zones tactiles (44 px au
  minimum), feuilles qui montent du bas plutôt que des fenêtres modales centrées ;
- **contraste AA** au minimum, et des libellés lisibles par un lecteur d'écran sur les
  boutons d'icône (−, +, ↑, ↓, ×) ;
- polices système ou une seule police web, pas plus ;
- animations sobres : transitions courtes, pas d'effet décoratif.

## Formats à produire

- Chaque écran en **390 × 844** (iPhone), en clair et en sombre.
- Les écrans **Recettes** et **Fiche recette** en **1280 px de large** aussi (grille
  élargie, fiche sur deux colonnes).
- Vérifier que tout tient en **360 px** de large.
- Une **icône d'app** (écran d'accueil iOS, 180 × 180 px), en accord avec la direction
  choisie.
- Les **tokens** (couleurs clair et sombre, typographie, espacements, rayons, ombres) sous
  forme de variables CSS, et un **inventaire des composants** réutilisés.

## Navigation

Une barre d'onglets en bas de l'écran, avec trois onglets :
- **Recettes** ;
- **Courses**, avec une pastille indiquant le nombre de recettes sélectionnées ;
- **Ingrédients**.

La connexion est un écran à part.

## Écrans

### 1. Connexion
- Un seul champ mot de passe et un bouton « Se connecter ».
- États : erreur « Mot de passe incorrect », et trop de tentatives (« Réessaie dans
  quelques minutes »).

### 2. Recettes (accueil)
- Une **grille de cartes** : 2 colonnes sur iPhone, davantage sur ordinateur.
- Chaque carte montre la photo **en carré** (le centre de la photo 4:3), ou à défaut un aplat de couleur tiré du titre avec
  l'initiale du titre, puis le titre en dessous.
- Sur chaque carte, un bouton **« + »** ajoute la recette à la liste de courses. Une fois
  ajoutée, il devient **« ✓ »**, et toucher de nouveau la retire.
- En haut de l'écran :
  - un **champ de recherche** (par titre) ;
  - une **rangée de puces d'étiquettes** qui défile horizontalement. On peut en sélectionner
    plusieurs, et seules restent les recettes qui les ont toutes.
- Un bouton **« Nouvelle recette »**.
- Dès qu'au moins une recette est sélectionnée, une **barre fixe** au-dessus des onglets
  affiche « 3 recettes · Liste de courses → ».
- États à dessiner :
  - liste vide (première utilisation), avec un appel à créer sa première recette ;
  - recherche sans résultat ;
  - une liste d'une douzaine de recettes, avec et sans photo.

### 3. Fiche recette
- Grande photo en haut **au format 4:3** (ou l'aplat de couleur), titre, étiquettes.
- Un **sélecteur de portions** − 4 + recalcule les quantités affichées, sans modifier la
  recette enregistrée.
- **Ingrédients** :
  - chaque ligne montre la quantité, puis le nom, puis la note en plus discret (« 1 pièce
    oignon, émincé ») ;
  - les ingrédients « placard » (épices, sel, huile) sont regroupés sous un sous-titre
    **« Épices et placard »**.
- **Étapes** numérotées.
- **Macros par portion**, facultatives (kcal, protéines, glucides, lipides), dans un bloc
  compact. Masqué si rien n'est renseigné.
- Actions :
  - « Ajouter à la liste de courses » (avec les portions affichées) ;
  - « Modifier » ;
  - « Supprimer », qui demande confirmation dans une feuille : « Supprimer « Curry de
    lentilles » ? Cette action est définitive. ».

### 4. Formulaire recette (création et modification)
Un formulaire long, à rendre agréable sur téléphone.
- **Photo** : une zone « Prendre ou choisir une photo » (qui ouvre l'appareil photo sur
  iPhone), puis un aperçu avec « Remplacer » et « Retirer ». Un état d'envoi en cours est
  nécessaire.
- **Recadrage**, un écran plein écran qui s'ouvre juste après le choix de la photo :
  - un **cadre fixe au format 4:3**, et l'image qu'on déplace au doigt dessous ;
  - le zoom se fait au pincement ou avec un curseur ;
  - deux boutons, « Annuler » et « Valider » ;
  - l'extérieur du cadre est assombri ;
  - à dessiner sur fond sombre dans les deux thèmes, comme l'éditeur de Photos d'iOS.
- **Titre**, puis **portions** (−/+, de 1 à 50).
- **Étiquettes** :
  - un champ avec des puces ;
  - l'autocomplétion propose les étiquettes existantes ;
  - Entrée crée une nouvelle étiquette.
- **Ingrédients**, une liste de lignes. Chaque ligne a quatre champs :
  - **quantité** (facultative ; accepte `1/2`, `1,5`) ;
  - **unité**, dans une liste fermée : g, kg, ml, cl, l, pièce, c. à soupe, c. à café,
    pincée ;
  - **ingrédient**, avec autocomplétion. Si l'ingrédient n'existe pas, une option
    « Créer « … » » apparaît ;
  - **note** (facultative, ex. « émincés »).

  On peut ajouter, supprimer et réordonner les lignes (↑ / ↓, sans glisser-déposer).
  **C'est le point le plus délicat** : quatre champs par ligne sur 390 px. Montre ta
  solution, par exemple une ligne compacte qui s'ouvre en édition, ou une feuille
  d'édition par ligne.
- **Étapes** : une liste de zones de texte numérotées, avec ajout, suppression et
  réordonnancement.
- **Macros** : une section repliée par défaut (kcal, protéines, glucides, lipides, par
  portion).
- Un bouton **« Enregistrer »** toujours accessible.
- États à dessiner :
  - erreurs de validation (titre manquant, titre déjà pris) ;
  - confirmation avant de quitter avec des modifications non enregistrées.

### 5. Courses
- **Recettes choisies** : une ligne par recette, avec le titre, un sélecteur de portions −/+
  et un bouton pour retirer la recette.
- **À acheter** : les articles additionnés, chacun avec une case cochée par défaut
  (ex. « Riz — 300 g », « Oignon — 3 pièces », « Oignon — 100 g + 2 pièces »).
- **À vérifier dans le placard** : les épices et ingrédients du placard, **décochés par
  défaut**. On coche ce qu'il faut racheter.
- **Articles libres** : un champ « Ajouter un article » (ex. « Papier toilette »), et chaque
  article a un bouton de suppression.
- Actions :
  - **« Envoyer vers Rappels »**, l'action principale ;
  - **« Copier la liste »**, l'action secondaire ;
  - **« Nouvelle liste »**, une action discrète qui demande confirmation ;
  - un petit lien d'aide « Configurer le Raccourci ».
- États à dessiner :
  - sélection vide, qui invite à choisir des recettes depuis l'onglet Recettes ;
  - rien de coché (boutons d'envoi désactivés) ;
  - confirmation « Liste copiée ».

### 6. Ingrédients
- Liste alphabétique. Chaque ligne montre le nom, « utilisé dans 3 recettes » et un
  interrupteur **« Placard »**.
- Toucher le nom permet de le renommer.
- « Supprimer » n'apparaît que pour les ingrédients utilisés dans aucune recette.
- Un champ de recherche en haut.

## Données d'exemple

Utilise ces exemples réalistes plutôt que du texte de remplissage :
- **Curry de lentilles corail** : 4 portions, étiquettes végé et rapide.
  - Ingrédients : 200 g lentilles corail, 1 pièce oignon (émincé), 2 pièces gousses d'ail,
    40 cl lait de coco, 400 g tomates concassées, 1 c. à soupe curry (placard),
    1 c. à café cumin (placard), sel (placard, sans quantité).
  - 5 étapes.
  - Macros : 420 kcal, 18 g de protéines, 52 g de glucides, 15 g de lipides.
- **Riz cantonais** : 2 portions, étiquette rapide.
- **Gratin dauphinois** : 6 portions, étiquette four. Pas de photo.
- **Poulet rôti au citron** : 4 portions, étiquettes four et dimanche.
- **Crème brûlée** : 6 portions, étiquette dessert.
- **Salade de pois chiches** : 2 portions, étiquettes végé et été.

## Hors champ

Ne dessine pas :
- de planning de repas ;
- de temps de préparation ou de cuisson ;
- de notes ou d'avis ;
- de partage ni de compte multi-utilisateur ;
- d'import depuis une URL ;
- de rayons de supermarché (Rappels s'en charge).
