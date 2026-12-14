# Spec — Menus (`menus.zazi.cool`)

| Champ          | Valeur |
|----------------|--------|
| Statut         | **Validée le 2026-12-13** |
| Suivi          | Sans Multica : design dans Claude Design, puis découpage en tâches par un agent (§13) |
| Application    | `apps/menus/` |
| Design         | `docs/menus/menus-design/DESIGN.md` (référence visuelle ; brief : `docs/menus/design-brief.md`) |
| Auteur, valideur | Claude / Noah |

## 1. Contexte

Noah n'a aujourd'hui aucun endroit où ranger ses recettes, et il prépare sa liste de courses
à la main, recette par recette. Il veut une app personnelle pour :

1. conserver ses recettes (photo, ingrédients avec quantités, épices, étapes, macros) ;
2. les parcourir et les modifier ;
3. choisir quelques recettes et un nombre de portions pour chacune, puis obtenir **une liste
   de courses additionnée** et l'envoyer dans la liste « Courses » de l'app **Rappels** de
   l'iPhone.

Rien n'existe dans le dépôt pour les recettes ni pour l'intégration avec Rappels. L'app
reprend l'ossature de `habits` : authentification, sessions, CSRF, CSP, limitation du débit,
SPA React installable. Elle reprend aussi le traitement des images de `home`.

Comme les autres apps, elle a **un seul utilisateur**, est privée et pensée **d'abord pour le
téléphone**.

## 2. Objectifs

- **O1** — Saisir une recette complète depuis le téléphone, photo prise à l'appareil photo
  comprise, en moins de 5 minutes.
- **O2** — Retrouver une recette en quelques secondes, par son titre ou ses étiquettes.
- **O3** — Passer de « je choisis 3 recettes pour la semaine » à « les articles sont dans
  Rappels » en moins d'une minute, sans recopier ni additionner quoi que ce soit.
- **O4** — Les quantités de la liste de courses sont justes : additions entre recettes et
  recalcul selon le nombre de portions, arrondis lisibles.

## 3. Périmètre

### Inclus
- Recettes : titre, une photo facultative, nombre de portions de base, ingrédients
  structurés, étapes numérotées, étiquettes libres, macronutriments facultatifs par portion.
- Création, modification et suppression (définitive, après confirmation) d'une recette.
- Catalogue d'ingrédients partagé entre les recettes, avec le marqueur « placard » (épices,
  sel, huile…).
- Liste des recettes en grille, avec recherche par titre et filtre par étiquettes.
- Fiche recette avec un sélecteur de portions qui recalcule les quantités affichées.
- Liste de courses : sélection de recettes et de portions, additions, articles libres,
  articles cochés ou décochés, envoi vers Rappels par un Raccourci Apple, copie dans le
  presse-papiers.
- App installable sur l'écran d'accueil (manifeste et icônes, comme `habits`).

### Hors périmètre
- **Planning de repas** (calendrier semaine). La sélection de recettes en tient lieu en v1.
- **Calcul automatique des macros** à partir d'une base nutritionnelle (Ciqual…) : il
  faudrait convertir chaque unité en grammes.
- **Import d'une recette depuis une URL.**
- **Fusion d'ingrédients en double** (« Tomate » / « Tomates »).
- **Rayons** dans l'app. Les listes Rappels de type « Courses » classent déjà les articles
  par rayon (iOS 17 et plus).
- Temps de préparation et de cuisson.
- Partage, plusieurs utilisateurs, accès public.
- Mode hors ligne (pas de service worker).
- Écriture directe dans Rappels : CalDAV iCloud est peu fiable pour Rappels depuis iOS 13,
  et le web n'y a pas accès.

## 4. Modèle

### Recette
- `title` : 1 à 120 caractères, unique sans tenir compte de la casse ni des accents.
- `servings` : nombre de portions de base, entier de 1 à 50, **obligatoire**. C'est la
  référence pour tout recalcul.
- `photo` : facultative, une seule, **au format 4:3** (recadrée à l'envoi). Pour la
  recadrer autrement, on la remplace : l'original n'est pas conservé.
- `ingredients` : liste ordonnée de lignes, de 0 à 60.
- `steps` : liste ordonnée d'étapes, de 0 à 40, chacune de 1 à 2 000 caractères, affichée
  numérotée.
- `tags` : étiquettes libres, de 0 à 10. Une étiquette fait 1 à 30 caractères et est
  créée à la volée. Une étiquette qui n'est plus utilisée par aucune recette est supprimée.
- Macros facultatives, **par portion** : `kcal`, `protein`, `carbs`, `fat` (en grammes
  pour les trois derniers), décimales positives ou nulles.

### Ligne d'ingrédient
- `ingredient` : référence vers le catalogue.
- `quantity` : **facultative**, décimale strictement positive. Le formulaire accepte la
  virgule, le point et les fractions simples (`1/2`, `1 1/2`). La conversion se fait côté
  front, et le serveur ne reçoit qu'un nombre.
- `unit` : liste fermée, « pièce » par défaut. Elle n'est enregistrée que s'il y a une
  quantité.

  | Code | Affichage | Famille | Facteur |
  |------|-----------|---------|---------|
  | `g` | g | masse | 1 |
  | `kg` | kg | masse | 1000 |
  | `ml` | ml | volume | 1 |
  | `cl` | cl | volume | 10 |
  | `l` | l | volume | 1000 |
  | `piece` | pièce(s) | pièce | — |
  | `tbsp` | c. à soupe | c. à soupe | — |
  | `tsp` | c. à café | c. à café | — |
  | `pinch` | pincée(s) | pincée | — |

- `note` : texte libre facultatif, au plus 80 caractères (« émincés », « bien mûres »).
  Affiché sur la fiche, **pas** dans la liste de courses.

### Ingrédient (catalogue)
- `name` : 1 à 60 caractères, unique sans tenir compte de la casse ni des accents. La clé
  de comparaison est calculée en Go : minuscules, accents français retirés avec une table
  de correspondance, espaces normalisés. Aucune dépendance ni extension PostgreSQL.
- `pantry` (« placard ») : booléen, faux par défaut. Il est porté par l'ingrédient et vaut
  pour toutes les recettes.

### Calcul des quantités (Go, `internal/recipe`, fonctions pures)

Ce calcul sert à la fois à la fiche recette (portions choisies) et à la liste de courses.

1. **Mise à l'échelle** : `quantité × portions choisies / portions de base`.
2. **Regroupement** par ingrédient, puis par famille d'unités. Les quantités d'une même
   famille sont additionnées dans l'unité de base (g, ml) ou dans leur propre unité
   (pièce, c. à soupe, c. à café, pincée).
3. **Arrondi**, appliqué après l'addition (masse et volume : sur la valeur en g ou en ml) :
   - pièce : à l'entier **supérieur** (1,5 oignon donne 2) ;
   - masse et volume : à 1 près **en dessous de 100** (12,5 g donne 13 g, 3 g reste 3 g),
     à 5 près à partir de 100 (237 g donne 235 g), jamais 0 pour une quantité non nulle ;
   - c. à soupe, c. à café, pincée : au demi supérieur ;
   - une valeur à mi-chemin s'arrondit au-dessus.
4. **Unité affichée** pour la masse et le volume :
   - à partir de 1 000 g ou ml : toujours en kg ou en l, à 0,1 près, sans décimale inutile
     (1 250 g donne « 1,3 kg », 1 000 g donne « 1 kg ») ;
   - sinon, l'unité commune si toutes les lignes additionnées de cette famille utilisent la
     même unité (40 cl + 40 cl donne « 80 cl »), et l'unité de base (g, ml) dans le cas
     contraire.
5. **Affichage** : virgule décimale, et familles différentes jointes par « + » dans un
   ordre fixe (masse, volume, pièce, c. à soupe, c. à café, pincée). « pièce » et « pincée »
   prennent un « s » à partir de 2. Exemples : `350 g`, `100 g + 2 pièces`.
6. Les lignes **sans quantité** n'ajoutent rien. Si **aucune** ligne de l'ingrédient n'a de
   quantité, l'article n'en affiche pas (« Sel »).

Sur la fiche recette, chaque ligne est traitée **seule**, sans regroupement, garde sa note
et **son unité saisie** (40 cl donne 60 cl pour 6 portions ; le passage en kg ou en l à
partir de 1 000 s'applique quand même). Aux portions de base, la quantité enregistrée est
affichée **sans arrondi** (12 g reste « 12 g », ½ oignon reste « 0,5 pièce ») : l'arrondi ne
s'applique qu'après un changement de portions. Le passage en kg ou en l à partir de 1 000
s'applique, lui, **toujours**, avec la valeur exacte (1 500 g donne « 1,5 kg », 1 250 g
donne « 1,25 kg »).

### Sélection (liste de courses)
Une seule sélection, enregistrée côté serveur, pour la commencer sur un appareil et
l'envoyer depuis un autre. Elle contient :
- les **recettes choisies**, chacune avec un nombre de portions de 1 à 50 (par défaut, ses
  portions de base) ;
- des **articles libres** (1 à 80 caractères, 50 au maximum) ;
- les **choix de l'utilisateur** sur les articles calculés. Par défaut, un ingrédient
  normal est coché et un ingrédient « placard » est décoché. Seuls les choix qui diffèrent
  du défaut sont enregistrés.

Supprimer une recette la retire de la sélection. La sélection reste intacte après un envoi
vers Rappels. Seul le bouton « Nouvelle liste » la vide.

### Texte exporté
- Une ligne par article **coché**.
- Ingrédients triés par ordre alphabétique (sans tenir compte des accents), puis articles
  libres dans leur ordre de saisie.
- Format : `Riz — 350 g`, `Oignon — 100 g + 2 pièces`, `Sel`.
- Les articles libres sont repris tels quels.

## 5. Interface

Mobile d'abord, utilisable sur ordinateur. Thème clair et sombre selon le système. Style
propre à l'app (aucun style partagé avec `habits`).

La **référence visuelle** est `docs/menus/menus-design/DESIGN.md` : tokens, composants,
maquettes de chaque écran et de chaque état. Cette section décrit le comportement. En cas
d'écart sur la mise en page ou les textes, le design fait foi. Sur le comportement, c'est la
spec.

### Navigation
Trois onglets : **Recettes**, **Courses** (avec une pastille du nombre de recettes
sélectionnées) et **Ingrédients**. Sur téléphone, ils sont dans une barre en bas de l'écran.
Sur ordinateur, ils passent dans une barre en haut (conteneur de 1 240 px au maximum).

### Recettes (`/`)
- Une grille de cartes : photo, ou à défaut une couleur dérivée du titre et son initiale,
  puis le titre. Triée par ordre alphabétique.
- Un champ de recherche filtre par titre, sans tenir compte de la casse ni des accents.
- Des puces d'étiquettes servent de filtre : plusieurs puces sélectionnées ne gardent que
  les recettes qui les ont **toutes**.
- Chaque carte a un bouton « + » qui l'ajoute à la sélection, ou « ✓ » si elle y est déjà
  (un nouveau toucher la retire).
- Une barre fixe « N recettes → Liste de courses » apparaît dès que la sélection n'est pas
  vide.
- Un bouton « Nouvelle recette ».
- Le filtrage est fait côté front, sur la liste complète. Quelques centaines de recettes
  au plus sont attendues.

### Fiche recette (`/recipes/{id}`)
- Photo, titre, étiquettes, puis le sélecteur −/+ de portions, initialisé sur les portions
  de base.
- Ingrédients avec leurs quantités recalculées par le serveur et leur note. Les
  ingrédients « placard » sont regroupés sous « Épices et placard ».
- Étapes numérotées, puis les macros par portion si elles sont renseignées.
- Actions : « Modifier », « Supprimer » (avec confirmation), et un bouton de sélection
  fixe en bas, à trois états :
  - « Ajouter à la liste · N portions » si la recette n'est pas dans la sélection ;
  - « Dans la liste · N portions ✓ » si elle y est avec les portions affichées. Un toucher
    la retire de la sélection ;
  - « Mettre à jour · N portions » si elle y est avec un autre nombre de portions. Un
    toucher enregistre les portions affichées.
- Sur ordinateur, la fiche passe sur deux colonnes (photo et actions à gauche, contenu à
  droite) au-delà d'environ 1 000 px.

### Formulaire recette (`/recipes/new`, `/recipes/{id}/edit`)
- Photo :
  - « Prendre ou choisir une photo » (`<input type="file" accept="image/*">` : sur iPhone,
    ce champ propose déjà l'appareil photo) ;
  - après le choix du fichier, un **écran de recadrage** : cadre fixe 4:3, déplacement au
    doigt, zoom au pincement ou avec un curseur, puis « Valider » ou « Annuler » ;
  - « Remplacer la photo » (relance le choix et le recadrage) et « Retirer la photo ».
- Titre, portions, étiquettes (autocomplétion parmi celles qui existent, création en tapant
  Entrée).
- Lignes d'ingrédients :
  - champs quantité, unité, ingrédient et note ;
  - l'ingrédient s'autocomplète sans tenir compte de la casse ni des accents, et
    « Créer "…" » apparaît s'il est absent ;
  - boutons pour ajouter, supprimer et réordonner les lignes (↑ / ↓).
- Étapes : ajouter, supprimer, réordonner (↑ / ↓).
- Macros (repliées par défaut).
- « Enregistrer » envoie toute la recette. Quitter avec des modifications non enregistrées
  demande confirmation.

### Courses (`/shopping`)
- **Recettes choisies** : titre, sélecteur −/+ de portions, bouton de retrait.
- **À acheter** : articles calculés (ingrédients normaux), chacun avec une case cochée par
  défaut.
- **À vérifier dans le placard** : ingrédients « placard », décochés par défaut.
- **Articles libres** : un champ d'ajout, chaque article avec un bouton de suppression.
- Actions :
  - **« Envoyer vers Rappels »** ouvre
    `ShoppingList.shortcutUrl`, construite par Go :
    `shortcuts://run-shortcut?name=<SHORTCUT_NAME>&input=text&text=<texte exporté encodé>` ;
  - **« Copier »** copie le texte exporté. Coller un texte de plusieurs lignes dans Rappels
    crée un rappel par ligne ;
  - **« Nouvelle liste »** vide la sélection, après confirmation.
- Si rien n'est coché, les deux boutons d'envoi sont désactivés.

### Ingrédients (`/ingredients`)
- Liste alphabétique avec, pour chaque ingrédient, le nombre de recettes qui l'utilisent.
  Un champ de recherche est en haut.
- Un ingrédient utilisé a une bascule « placard ». Un ingrédient utilisé par aucune recette
  a seulement « Supprimer » à la place.
- Toucher le nom permet de le renommer.
- Les noms sont affichés partout tels qu'ils sont enregistrés, sans changer la casse.
- Les lettres de section suivent la clé de tri sans accents : « Échalote » est sous « E »,
  « Œufs » sous « O ».

### Connexion (`/login`)
Un champ mot de passe, comme `habits`.

### Raccourci Apple
Le Raccourci « Courses zazi » reçoit du texte en entrée, le découpe en lignes et ajoute
chaque ligne à la liste « Courses » de Rappels. Les étapes pour le créer sont dans le
`README.md` de l'app **et** dans l'app elle-même : le lien « Configurer le Raccourci » de la
page Courses ouvre une `Sheet` qui les reprend (le dépôt est privé, un lien vers GitHub ne
s'ouvrirait pas sur l'iPhone).

## 6. Exigences

### Fonctionnelles
- **F1** — Créer, modifier et supprimer une recette selon le modèle du §4.
- **F2** — Ajouter, remplacer et retirer la photo d'une recette.
- **F3** — Gérer le catalogue d'ingrédients : création à la volée, renommage, marqueur
  « placard », suppression si l'ingrédient n'est pas utilisé.
- **F4** — Lister les recettes, les chercher par titre et les filtrer par étiquettes.
- **F5** — Afficher une recette pour un nombre de portions choisi (calcul du §4).
- **F6** — Gérer la sélection : recettes et portions, articles libres, choix sur les
  articles calculés, remise à zéro.
- **F7** — Calculer la liste de courses de la sélection (additions, arrondis, sections
  « À acheter » et « À vérifier dans le placard »).
- **F8** — Exporter la liste par le Raccourci et par copie, au format du §4.
- **F9** — Rendre l'app installable sur l'écran d'accueil (icônes 180, 192 et 512 fournies
  par le design, sans icône « maskable » : l'app vise l'iPhone).

### Non fonctionnelles
- **NF1** — Sécurité reprise de `habits` : mot de passe unique en bcrypt, sessions de
  30 jours en base, vérification `Origin` des requêtes qui modifient des données, CSP sans
  style ni script en ligne, limitation du débit en mémoire (connexion et écritures). La
  police (Bricolage Grotesque, `woff2`, licence OFL) est hébergée par l'app et embarquée
  dans le binaire : `font-src 'self'`, aucune requête vers un service tiers. Le code
  copié porte l'en-tête qui rappelle de reporter les correctifs de sécurité dans les autres
  copies.
- **NF2** — Toute règle métier (validation, calcul des quantités, texte exporté) est en Go.
  Le front affiche ce que renvoie l'API et ne refait aucun calcul.
- **NF3** — Photos :
  - **recadrées en 4:3 dans le navigateur** avec `react-easy-crop`, puis réduites à
    1 600 × 1 200 px au maximum et envoyées en JPEG ;
  - l'orientation EXIF est appliquée par le navigateur avant le recadrage, pour qu'une photo
    prise en portrait sur iPhone ne soit pas tournée ;
  - côté serveur, JPEG ou PNG acceptés, 10 Mo et **4 000 px** de côté au maximum en entrée (comme `home`). Une image
    qui n'est pas en 4:3 (tolérance de 1 %) est **recadrée au centre** en 4:3 par sécurité ;
  - ré-encodées en JPEG qualité 85, ce qui retire les données EXIF dont la position GPS,
    en **deux tailles** : 1 600 × 1 200 px au maximum (fiche, 4:3) et 480 × 480 px (cartes,
    carré recadré au centre de l'image 4:3) ;
  - stockées en `bytea` (code repris de `apps/home/internal/images`) ;
  - servies avec `Cache-Control: private, max-age=31536000, immutable` (l'identifiant change
    à chaque nouvelle photo).
- **NF4** — Corps JSON limité à 64 Ko, sauf `POST` et `PUT /api/recipes` : 256 Ko (une
  recette de 40 étapes de 2 000 caractères dépasse 64 Ko).
- **NF7** — Dépendance front ajoutée : **`react-easy-crop`** (environ 10 Ko, sans dépendance),
  validée le 2026-12-13. Elle gère le déplacement et le pincement tactiles, qui seraient
  longs et délicats à écrire à la main.
- **NF8** — Police : dépendance npm **`@fontsource/bricolage-grotesque`** (licence OFL),
  validée le 2026-12-13. Seules les graisses 500, 700 et 800 sont importées, en `woff2`
  sous-ensemble latin, intégrées au build par Vite.
- **NF9** — Mémoire du pod : 192 Mi au maximum, comme `home` (une photo de 4 000 × 4 000
  décodée occupe environ 64 Mo).
- **NF5** — Ajouter une recette à la sélection ou changer ses portions renvoie la liste
  recalculée en moins de 200 ms côté serveur, pour 10 recettes sélectionnées.
- **NF6** — Utilisable sur un écran de 360 px de large, au clavier, avec des libellés
  accessibles sur les boutons d'icône (−, +, ↑, ↓, ×).

## 7. API

JSON, sous `/api/`, session obligatoire (sinon `401 {"error":"unauthorized"}`). Les erreurs
suivent le format de `habits` : `{"error": "<code>", "message": "<texte FR>"}`, avec les
codes `400`, `403` (Origin), `404`, `409` (nom pris, ingrédient utilisé), `413`, `415`,
`422` (validation) et `429`. Pour les photos : format non accepté (GIF, WebP…) → `415` ;
fichier illisible ou côté de plus de 4 000 px → `422` ; `size` inconnu → `422`.

| Méthode et chemin | Corps → réponse |
|-------------------|-----------------|
| `POST /api/login` | `{password}` → `204` + cookie ; `401` ; `429` |
| `POST /api/logout` | → `204` |
| `GET /api/session` | → `200 {authenticated: true}` |
| `GET /api/recipes` | → `RecipeSummary[]` |
| `GET /api/recipes/{id}?servings=N` | → `Recipe` (quantités mises à l'échelle si `servings` est fourni) |
| `POST /api/recipes` | `RecipeInput` → `201 Recipe` ; `409` titre pris |
| `PUT /api/recipes/{id}` | `RecipeInput` → `Recipe` (remplacement complet) |
| `DELETE /api/recipes/{id}` | → `204` |
| `POST /api/photos` | `multipart/form-data` (`file`) → `201 {id}` ; `413`, `415`, `422` |
| `GET /api/photos/{id}?size=card\|full` | → `image/jpeg` |
| `GET /api/ingredients` | → `Ingredient[]` |
| `POST /api/ingredients` | `{name, pantry?}` → `201 Ingredient` ; `409 {ingredient}` si le nom existe déjà |
| `PATCH /api/ingredients/{id}` | `{name?, pantry?}` → `Ingredient` ; `409` |
| `DELETE /api/ingredients/{id}` | → `204` ; `409` s'il est utilisé |
| `GET /api/shopping` | → `ShoppingList` |
| `PUT /api/shopping/recipes/{recipeId}` | `{servings}` → `ShoppingList` (ajoute ou met à jour) |
| `DELETE /api/shopping/recipes/{recipeId}` | → `ShoppingList` |
| `PUT /api/shopping/items/{ingredientId}` | `{checked}` → `ShoppingList` |
| `POST /api/shopping/extras` | `{label}` → `ShoppingList` |
| `DELETE /api/shopping/extras/{id}` | → `ShoppingList` |
| `DELETE /api/shopping` | → `ShoppingList` (vide) |

Une photo envoyée n'est rattachée à rien tant qu'une recette ne la référence pas
(`photoId`). Les photos qui ne sont référencées par aucune recette depuis plus de 24 h sont
supprimées par une purge lancée au démarrage puis toutes les heures. Remplacer ou retirer
la photo d'une recette, ou supprimer la recette, supprime l'ancienne photo dans la même
transaction.

```ts
type Unit = "g" | "kg" | "ml" | "cl" | "l" | "piece" | "tbsp" | "tsp" | "pinch";

interface Ingredient { id: number; name: string; pantry: boolean; usedBy: number }

interface Macros { kcal: number | null; protein: number | null; carbs: number | null; fat: number | null }

interface RecipeSummary {
  id: number; title: string; servings: number; tags: string[];
  photoId: number | null;
}

interface RecipeLine {
  ingredientId: number; name: string; pantry: boolean;
  quantity: number | null; unit: Unit | null; note: string;
  display: string;           // quantité arrondie et formatée par Go ("150 g", "" si aucune)
}

interface Recipe extends RecipeSummary {
  shownServings: number;     // = servings sauf si ?servings=N
  ingredients: RecipeLine[];
  steps: string[];
  macros: Macros;            // par portion
}

interface RecipeInput {
  title: string; servings: number; tags: string[]; photoId: number | null;
  ingredients: { ingredientId: number; quantity: number | null; unit: Unit | null; note: string }[];
  steps: string[];
  macros: Macros;
}

interface ShoppingItem {
  ingredientId: number; name: string; pantry: boolean;
  display: string;           // "100 g + 2 pièces", "" si aucune quantité
  checked: boolean;
}

interface ShoppingList {
  recipes: { recipeId: number; title: string; servings: number }[];
  toBuy: ShoppingItem[];     // pantry = false, ordre alphabétique
  pantry: ShoppingItem[];    // pantry = true, ordre alphabétique
  extras: { id: number; label: string }[];
  exportText: string;        // texte exporté du §4, construit par Go
  shortcutUrl: string;       // URL shortcuts:// avec exportText, construite par Go
}
```

## 8. Données

Base **`menus`** dédiée dans le PostgreSQL partagé.

| Table | Colonnes principales | Note |
|-------|----------------------|------|
| `sessions` | comme `habits` | |
| `photos` | `id` bigserial pk, `full` bytea, `card` bytea, `created_at` | |
| `ingredients` | `id` bigserial pk, `name`, `name_key` unique, `pantry` bool | |
| `tags` | `id` bigserial pk, `name`, `name_key` unique | |
| `recipes` | `id` bigserial pk, `title`, `title_key` unique, `servings` int, `steps` text[], `photo_id` fk null, `kcal`, `protein`, `carbs`, `fat` numeric null, `created_at`, `updated_at` | `check` sur `servings` entre 1 et 50 |
| `recipe_ingredients` | `recipe_id` fk cascade, `position` int, `ingredient_id` fk **restrict**, `quantity` numeric null, `unit` text null, `note` | pk (`recipe_id`, `position`) ; `check` : `unit` dans la liste et non nul si et seulement si `quantity` est non nul |
| `recipe_tags` | `recipe_id` fk cascade, `tag_id` fk cascade | pk des deux |
| `selection_recipes` | `recipe_id` pk fk cascade, `servings` int, `added_at` | |
| `selection_choices` | `ingredient_id` pk fk cascade, `checked` bool | uniquement les choix qui diffèrent du défaut |
| `selection_extras` | `id` bigserial pk, `label`, `created_at` | |

Aucune purge automatique, sauf pour les photos orphelines (§7) et les sessions expirées
(comme `habits`).

## 9. Configuration

Mêmes variables que `habits`, sauf `TZ_NAME` et `EDIT_WINDOW_DAYS` qui ne servent pas ici :
`PORT`, `POSTGRES_PASSWORD`, `DB_PORT` (**5438**), `DATABASE_URL`, `ADMIN_PASSWORD_HASH`,
`BASE_URL`, `TRUST_PROXY`, `RATE_LIMIT_LOGIN`. S'y ajoutent :

| Variable | Rôle | Défaut |
|----------|------|--------|
| `RATE_LIMIT_WRITES` | Requêtes d'écriture autorisées par IP et par minute ; au-delà, `429` | `120` |
| `SHORTCUT_NAME` | Nom du Raccourci Apple appelé par « Envoyer vers Rappels » | `Courses zazi` |

## 10. Critères d'acceptation

- **CA1** (F1) — Créer « Curry de lentilles » (4 portions, 200 g de lentilles corail,
  1 oignon « émincé », 1 c. à soupe de curry placard), puis la rouvrir : tout est identique,
  note comprise. Créer une seconde recette « curry de LENTILLES » renvoie `409`.
- **CA2** (F1) — Modifier une recette (ajouter une ligne, réordonner deux étapes, retirer une
  étiquette) puis la rouvrir montre les changements. Une étiquette qui n'est plus utilisée
  disparaît des filtres.
- **CA3** (F1, F6) — Supprimer une recette qui est dans la sélection la retire de la liste
  de courses.
- **CA4** (F2, NF3) — Envoyer une photo JPEG de 4 000 px portant des données GPS EXIF :
  la photo servie fait 1 600 px, la carte 480 px, et aucune des deux ne contient de
  données EXIF. Un fichier de 11 Mo renvoie `413`, un GIF `415`.
- **CA4b** (F2, NF3) — Choisir une photo prise en portrait sur iPhone ouvre le recadrage
  dans le bon sens. Après validation, la fiche affiche exactement la zone cadrée en 4:3 et
  la carte son centre en carré. Envoyer directement à l'API une image de 1 000 × 1 000 px
  donne une photo de 1 000 × 750 px recadrée au centre.
- **CA5** (F2) — Remplacer la photo d'une recette supprime l'ancienne de `photos`. Une photo
  envoyée puis abandonnée (formulaire non enregistré) est supprimée par la purge au-delà
  de 24 h.
- **CA6** (F3) — Taper « oignon » dans une ligne propose « Oignon ». Créer « Oignon » alors
  qu'« oignon » existe renvoie `409` avec l'ingrédient existant, que le front sélectionne.
  Supprimer un ingrédient utilisé renvoie `409`.
- **CA7** (F4) — Avec trois recettes étiquetées « végé » dont une seule est aussi « rapide »,
  sélectionner les deux puces n'en montre qu'une. Chercher « creme » trouve « Crème brûlée ».
- **CA8** (F5) — Le curry de CA1 affiché pour 6 portions montre « 300 g » de lentilles,
  « 2 pièces » d'oignon (1,5 arrondi au supérieur) et « 1,5 c. à soupe » de curry. La
  recette enregistrée reste à 4 portions.
- **CA9** (F7) — Sélectionner le curry pour 4 portions et un riz cantonais (2 portions de
  base, 150 g de riz, 1 oignon, sel sans quantité) pour 4 portions donne, dans « À acheter »,
  `Lentilles corail — 200 g`, `Oignon — 3 pièces`, `Riz — 300 g`, et dans « À vérifier dans
  le placard » (décochés), `Curry — 1 c. à soupe` et `Sel`.
- **CA10** (F7) — Une recette avec 2 oignons et une autre avec 100 g d'oignon donnent
  `Oignon — 100 g + 2 pièces` (ordre fixe des familles). 600 g + 700 g de farine donnent
  `Farine — 1,3 kg`. 3 g de levure restent `3 g` ; 25 g de beurre pour 2 portions
  sélectionnées à 1 donnent `13 g` ; 40 cl de lait de coco à 1,5 fois donnent `60 cl` ;
  40 cl + 200 ml donnent `600 ml`.
- **CA11** (F6, F8) — Décocher « Riz », cocher « Sel », ajouter l'article libre
  « Papier toilette » : `exportText` contient, dans cet ordre, les ingrédients cochés en
  ordre alphabétique, puis `Papier toilette`, et ne contient pas `Riz`.
- **CA12** (F6) — Construire la sélection sur l'ordinateur, puis ouvrir Courses sur
  l'iPhone : on retrouve les mêmes recettes, portions, choix et articles libres. Elle est
  toujours là après un envoi vers Rappels, et vide après « Nouvelle liste ».
- **CA13** (F8) — Sur iPhone, avec le Raccourci installé selon le README, « Envoyer vers
  Rappels » ajoute un rappel par article coché dans la liste « Courses ». « Copier » puis
  coller dans Rappels donne le même résultat.
- **CA14** (NF1) — Sans session, toute route `/api/` sauf `login` et `session` renvoie
  `401`. Un `POST` avec un `Origin` étranger renvoie `403`. Onze tentatives de connexion
  en une heure renvoient `429`.
- **CA15** (NF2) — Les types Go et TS de l'API sont alignés et vérifiés par des tests
  (golden files, comme `habits`).
- **CA16** (F9, NF6) — L'app s'installe sur l'écran d'accueil de l'iPhone et s'ouvre en
  plein écran. Toutes les pages sont utilisables à 360 px, et la console ne montre aucune
  violation de CSP.

## 11. Risques

| Risque | Impact | Probabilité | Parade |
|--------|--------|-------------|--------|
| L'URL `shortcuts://` est trop longue pour une grosse liste | Envoi tronqué ou refusé | Faible (une liste de 40 articles fait environ 1,5 Ko) | Le bouton « Copier » reste disponible ; test avec 60 articles dans la recette |
| La liste « Courses » n'est pas de type « Courses » dans Rappels | Pas de classement par rayon | Moyenne | Le README le signale ; aucun impact sur l'app |
| Doublons d'ingrédients (« Tomate » / « Tomates ») | Articles non additionnés | Moyenne | Autocomplétion sans casse ni accents ; fusion prévue plus tard ; renommage manuel en attendant |
| Photos qui alourdissent la base et les sauvegardes | Sauvegardes plus longues | Faible (quelques centaines de recettes à environ 250 Ko pour les deux tailles) | Réduction et ré-encodage systématiques ; surveiller la taille de `pg_dump` |
| Trois copies de l'authentification à tenir à jour (`linktree`, `home`, `habits`) plus celle-ci | Correctif de sécurité oublié dans une copie | Moyenne | En-tête de rappel dans chaque copie ; mise en commun à envisager si une 5ᵉ app en a besoin |

## 12. Décisions

### Prises (2026-12-13, cadrage par questions)
- Un seul propriétaire ; nom `menus`, adresse `menus.zazi.cool`.
- v1 limitée aux recettes et à la liste de courses (pas de planning).
- Ingrédients structurés (quantité, unité de la liste fermée, ingrédient du catalogue,
  note) ; additions limitées aux unités compatibles.
- Épices et ingrédients du placard : marqueur `pantry` sur l'ingrédient, section
  « À vérifier dans le placard » décochée par défaut.
- Macros saisies à la main, par portion, facultatives.
- Recette : titre, portions de base, une photo facultative, étapes numérotées, étiquettes
  libres. Pas de temps de préparation ni de cuisson. Suppression définitive après
  confirmation.
- Liste de courses non stockée en tant que telle : seule la sélection est enregistrée,
  côté serveur, jusqu'à « Nouvelle liste ».
- Export par un Raccourci Apple qui reçoit le texte dans l'URL (sans API ni jeton), plus un
  bouton « Copier ».
- SPA React + Vite installable, sur le modèle de `habits`, mobile d'abord. Pas de rayons
  dans l'app. Authentification copiée de `habits`.
- Photos en `bytea` dans PostgreSQL, traitement repris de `home`.
- Arrondis : pièces à l'entier supérieur, masse et volume à 5 près, cuillères et pincées
  au demi.
- Limites : photo de 10 Mo, JSON de 64 Ko, limitation du débit en mémoire.
- Recadrage à l'envoi, au format unique 4:3, avec `react-easy-crop` ; carte en carré
  recadré au centre ; pas de conservation de l'original (recadrer = remplacer la photo).

### Prises au découpage en tâches (2026-12-13)
- Ordre fixe des familles confirmé (`100 g + 2 pièces`) ; exemples corrigés.
- Unité affichée : unité saisie sur la fiche ; unité commune ou unité de base dans Courses ;
  kg ou l à partir de 1 000.
- Aux portions de base, la fiche affiche les quantités enregistrées sans arrondi, mais
  toujours en kg ou en l à partir de 1 000 (valeur exacte : 1 250 g donne « 1,25 kg »).
- Masse et volume arrondis à 1 près sous 100, à 5 près au-delà ; mi-chemin au-dessus ;
  pluriel à partir de 2 ; pas de « ,0 ».
- JSON de 256 Ko pour les recettes, 64 Ko ailleurs.
- Photos de 4 000 px au maximum en entrée, pod à 192 Mi.
- `shortcutUrl` construite par Go dans `ShoppingList`.
- Instructions du Raccourci dans une `Sheet` de l'app, en plus du README.
- Police par `@fontsource/bricolage-grotesque`.
- Pas d'icône maskable.
- `apps/menus` ajouté aux en-têtes de rappel des copies d'authentification de `habits` et
  `home`.
- Codes d'erreur des photos précisés (§7).
- Noms d'ingrédients affichés tels qu'enregistrés ; lettres de section sans accents.
- Le service d'uptime reste à choisir : il ne bloque pas le déploiement.

### Prises à la relecture du design (2026-12-13)
- Le recadrage n'a pas de maquette. Il est décrit dans `DESIGN.md` (§ 5 bis) avec les
  tokens existants.
- Le champ photo n'a pas d'attribut `capture`, pour garder le choix entre l'appareil photo
  et la photothèque.
- La police Bricolage Grotesque est hébergée par l'app, et non chargée depuis Google Fonts.
- Un ingrédient utilisé par aucune recette n'a pas de bascule « placard », seulement
  « Supprimer ».
- Sur ordinateur, les onglets sont en haut et la fiche est sur deux colonnes.
- Le bouton de sélection de la fiche a trois états (ajouter, dans la liste, mettre à jour).

### Prises à la rédaction (validées le 2026-12-13)
- Deux tailles de photo stockées (1 600 px et 480 px) pour que la grille reste légère.
- ~~Masse et volume en dessous de 10 : arrondis à 1 près.~~ Remplacé au découpage :
  à 1 près en dessous de 100.
- La liste de courses n'affiche pas les notes des lignes d'ingrédients.
- Les quantités de la fiche recette sont calculées par le serveur
  (`GET /api/recipes/{id}?servings=N`) et non par le front (NF2).

### Ouvertes
Aucune.

- [x] **D1** (validée le 2026-12-13) — Pas d'unités supplémentaires (gousse, botte, tranche,
  boîte, sachet) en v1 : « pièce » et la note suffisent (Ail, 2 pièces, note « gousses »).
  À revoir après un mois d'usage.

## 13. Découpage en tickets

Cette app **ne passe pas par Multica**. Le parcours prévu est le suivant :

1. **Design** : fait le 2026-12-13 dans Claude Design, à partir de
   `docs/menus/design-brief.md`. Le résultat est dans `docs/menus/menus-design/`
   (`DESIGN.md` d'abord). Il a été confronté à la spec, et les écarts sont tranchés (§12).
2. **Découpage** : fait le 2026-12-13 par un agent à partir de cette spec et du design.
   Chaque tâche reste une branche et une PR (`feat/menus-<sujet>`).
3. Si le design remet en cause un point de la spec, la spec est mise à jour avant le
   découpage.

Le découpage final est dans **`docs/menus/taches.md`** (15 tâches, avec leur ordre et ce
qui peut tourner en parallèle). Il remplace le tableau T1–T10 proposé ici au départ, qui
reste visible dans l'historique git. L'app n'est déployée qu'une fois la v1 complète.

## 14. Recette après déploiement

- [ ] `curl -sI https://menus.zazi.cool/healthz` → `200` ; `/readyz` → `200` ;
      `curl -s https://menus.zazi.cool/version` → SHA déployé.
- [ ] `http://menus.zazi.cool` redirige vers HTTPS ; certificat valide.
- [ ] Depuis l'iPhone : installer l'app, se connecter, créer deux vraies recettes avec une
      photo prise à l'appareil photo.
- [ ] Sélectionner les deux recettes avec des portions différentes de leurs portions de
      base ; vérifier les additions et les arrondis.
- [ ] Installer le Raccourci selon le README ; « Envoyer vers Rappels » remplit la liste
      « Courses ».
- [ ] Reprendre la sélection depuis l'ordinateur.
- [ ] Console sans violation de CSP.
