# Menus — passation design (direction C « Graphique »)

Ce dossier est la référence visuelle de l'app **Menus** : une web app React personnelle, en français, pensée d'abord pour l'iPhone (ajoutée à l'écran d'accueil, ouverte en plein écran, souvent d'une main) et qui reste confortable sur ordinateur.

À lire dans cet ordre :
1. ce fichier ;
2. `tokens.css`, la seule source des couleurs, de la typo, des espacements et des durées ;
3. l'écran de `screens/` qui correspond à ce que tu implémentes.

Les fichiers HTML de `screens/` sont des **maquettes statiques**, avec des styles en ligne et des valeurs en dur. Ne les copie pas tels quels : reconstruis-les avec les composants ci-dessous et les variables de `tokens.css`. Ils font foi pour la mise en page, les tailles, les textes et les états.

---

## 1. Principes visuels

- **Angles droits partout** (`--radius: 0`), bordures pleines de 2 px (`--border-width`), 3 px au focus et en erreur.
- **Une seule police web** : Bricolage Grotesque, graisses 500, 700 et 800, avec `system-ui` en repli. Les maquettes la chargent depuis Google Fonts, mais l'app l'**héberge elle-même** : des fichiers `woff2` (licence OFL) embarqués dans le binaire, déclarés par `@font-face` dans `global.css`, avec `font-display: swap`. Aucune requête vers Google, et la CSP reste en `font-src 'self'`.
- **Couleurs à rôle unique** :
  - rouge tomate `--color-accent` : l'action principale de l'écran (une seule), les quantités d'ingrédients, le ✓ d'une recette choisie, la pastille de l'onglet Courses ;
  - jaune `--color-highlight` : les étiquettes de filtre actives, la barre « 3 recettes · Liste de courses → », les bandeaux d'erreur, l'option surlignée d'une autocomplétion ;
  - rouge pâle (`#FBD9D1` en clair, `#4A1E16` en sombre) : uniquement le carré derrière l'icône de l'onglet actif (`--color-tab-active`).
- **Ombres** : uniquement l'ombre décalée pleine `--shadow-hard` (4 px 4 px 0), sur les éléments flottants principaux (barre de sélection, bouton principal isolé). Jamais d'ombre floue.
- **Photos** en vedette, recadrées en `object-fit: cover`. Sans photo, la carte affiche un **aplat de couleur tiré du titre** avec l'initiale en blanc (voir `aplatColor` plus bas).
- **Thème clair et thème sombre** suivent le système (`prefers-color-scheme`), déjà géré dans `tokens.css`. Pas de bascule manuelle.
- **Mouvement sobre** : transitions de 120 à 200 ms, la feuille monte du bas, rien de décoratif. `prefers-reduced-motion` coupe les durées.

## 2. Structure React proposée

```
src/
  styles/tokens.css          ← copie de ./tokens.css
  styles/global.css          ← reset, police, body, focus-visible
  components/
    Button.tsx               variant: "primary" | "secondary" | "highlight" | "danger"; icon?; disabled?; shadow?
    IconButton.tsx           icon, label (obligatoire → aria-label), variant: "outline" | "solid" | "onImage" | "plain"; size = 44
    Chip.tsx                 filtre (aria-pressed) ou supprimable (bouton × interne avec aria-label)
    Tag.tsx                  étiquette en lecture seule (fiche recette)
    Stepper.tsx              value, min, max, onChange, label (« Portions »), unitLabel (« portion »)
    TextField.tsx            label, error?, hint?, inputMode?; erreur = ErrorBanner sous le champ + aria-invalid + aria-describedby
    SearchField.tsx          avec bouton « Effacer la recherche » quand il y a du texte
    ErrorBanner.tsx          role="alert", fond jaune, icône ⚠ + texte
    RecipeCard.tsx           recipe, selected, onToggle → bouton + / ✓ (aria-pressed) en haut à droite
    RecipeImage.tsx          photo ou aplat + initiale (role="img" + aria-label « Titre, sans photo »)
    SelectionBar.tsx         « {n} recettes · Liste de courses → », fixée au-dessus de la TabBar
    TabBar.tsx               3 onglets, aria-current="page", carré rouge pâle derrière l'icône active, badge sur Courses
    TopBar.tsx               barre du formulaire : « Annuler » à gauche, titre au centre
    Sheet.tsx                feuille du bas : voile, poignée, role="dialog" aria-modal, focus piégé, Échap ferme
    Toast.tsx                role="status", disparaît après ~2,5 s (« Liste copiée »)
    CheckRow.tsx             toute la ligne cliquable (min 52 px), vraie <input type="checkbox"> masquée visuellement
    Switch.tsx               <input type="checkbox" role="switch">, l'état se lit à la position du carré
    IngredientList.tsx       lecture (fiche) : quantité rouge | nom, note en gris
    IngredientRowEditor.tsx  ligne compacte du formulaire + ↑ / ↓
    IngredientSheet.tsx      feuille d'édition d'une ligne (4 champs)
    StepEditor.tsx           zone de texte numérotée + ↑ / ↓ / ×
    MacrosBlock.tsx          4 cases (kcal, protéines, glucides, lipides), masqué si tout est vide
  screens/
    LoginScreen.tsx
    RecipesScreen.tsx
    RecipeScreen.tsx         (fiche)
    RecipeFormScreen.tsx     (création + modification)
    ShoppingScreen.tsx       (Courses)
    IngredientsScreen.tsx
  lib/aplatColor.ts
```

Choisis la technique de style déjà utilisée dans le projet (CSS Modules, vanilla-extract, Tailwind avec les tokens en thème…). Sans préférence : CSS Modules et variables CSS.

### aplatColor

Les maquettes utilisent une palette de 8 couleurs, choisies avec un hachage simple du titre :

```ts
const APLAT = ["#2F6FB0", "#C24A12", "#6B3FA0", "#1F7A5A", "#B0306A", "#3A4FA0", "#8A4B12", "#A0322A"];
export const aplatColor = (title: string) =>
  APLAT[[...title].reduce((s, ch) => s + ch.charCodeAt(0), 0) % APLAT.length];
```

Toutes ces couleurs ont un contraste suffisant avec une initiale blanche en grand.

## 3. Règles d'accessibilité et d'ergonomie (à respecter partout)

- Zones tactiles d'au moins **44 × 44 px**. Les lignes de liste font 52 à 60 px.
- Chaque bouton d'icône a un `aria-label` explicite et contextuel : « Retirer une portion », « Ajouter une portion », « Monter la ligne 2 », « Descendre la ligne 2 », « Supprimer l'étape 3 », « Ajouter « Riz cantonais » à la liste de courses », « Retirer « Riz cantonais » de la liste de courses ».
- Les boutons ↑ inutilisables (premier élément) et ↓ (dernier) sont `disabled`, pas masqués.
- Les états ne passent jamais par la seule couleur : ✓ et + pour la sélection, position du carré pour l'interrupteur, icône et texte pour les erreurs.
- Contraste AA vérifié pour toutes les paires de `tokens.css` (détail dans `reference/tokens.html`).
- `focus-visible` : contour de 3 px dans la couleur de texte, décalé de 2 px.
- **Pas de fenêtre modale centrée** : toutes les confirmations sont des `Sheet`.
- Zones sûres iOS : la TabBar fait 49 px plus `env(safe-area-inset-bottom)`. Les maquettes en 844 px de haut comptent 83 px au total. Ajoute `env(safe-area-inset-top)` en haut des écrans.
- Champs : `font-size` d'au moins 16 px, sinon iOS zoome au focus. Le champ quantité utilise `inputMode="decimal"` et accepte `1/2` et `1,5`.
- La photo de recette utilise `<input type="file" accept="image/*">`, **sans l'attribut `capture`**. Avec cet attribut, iOS ouvre directement l'appareil photo et interdit la photothèque. Sans lui, iOS propose « Photothèque », « Prendre une photo » et « Choisir un fichier ». L'aide sous la zone photo est donc « Appareil photo ou photothèque », et non « Ouvre l'appareil photo sur iPhone » comme dans les maquettes.

## 4. Écrans et états

Les tailles sont en CSS px. Les écrans notés « page entière » montrent tout le défilement : en vrai, la TabBar et les barres d'action du bas restent fixées en bas de l'écran.

| Écran | Fichiers | Ce qu'il faut regarder |
|---|---|---|
| Connexion | `connexion-clair`, `-sombre`, `-erreur`, `-bloque` | Un seul champ mot de passe. Erreur « Mot de passe incorrect. » ; blocage « Trop de tentatives. Réessaie dans quelques minutes. » avec le bouton désactivé. Pas de TabBar. |
| Recettes | `recettes-clair`, `-sombre`, `-vide`, `-vide-sombre`, `-aucun` | Grille de 2 colonnes (`repeat(auto-fill, minmax(210px, 1fr))` sur ordinateur). Puces filtrantes à sélection multiple (combinaison en ET). SelectionBar dès qu'une recette est choisie. Le + rouge en haut à droite crée une recette. |
| Fiche recette | `fiche-clair` (page entière, sans photo, avec macros), `fiche-sombre` (photo), `fiche-supprimer`, `-sombre` | Le Stepper de portions **recalcule l'affichage sans modifier la recette enregistrée**. « Épices et placard » sous les ingrédients. Bouton fixe au-dessus de la TabBar, avec trois états (pas de maquette pour les deux derniers) : « Ajouter à la liste · N portions » (principal) si la recette n'est pas dans la liste ; « Dans la liste · N portions ✓ » (secondaire, `aria-pressed="true"`, un toucher la retire) si elle y est avec le même nombre de portions que celui affiché ; « Mettre à jour · N portions » (principal) si le nombre affiché diffère. Suppression : Sheet « Supprimer « … » ? Cette action est définitive. » |
| Recadrage | aucune maquette | Voir § 5 bis. |
| Formulaire | `form-clair` (page entière), `form-sombre`, `form-ligne`, `form-ligne-sombre`, `form-titre-manquant`, `form-titre-pris`, `form-quitter` | Voir § 5. « Enregistrer » est toujours visible dans la barre fixe du bas. Photo : zone vide → aperçu avec « Remplacer » et « Retirer », état d'envoi avec barre de progression. Les macros sont repliées par défaut (`aria-expanded`). |
| Courses | `courses-clair` (page entière), `-sombre`, `-rien`, `-copiee`, `-nouvelle`, `-vide`, `-vide-sombre` | « À acheter » coché par défaut ; « À vérifier dans le placard » décoché par défaut. Articles libres avec bouton ×. Barre d'action fixe : « Envoyer vers Rappels » (principal), « Copier la liste » (secondaire), lien « Configurer le Raccourci ». Rien de coché : les deux boutons sont désactivés et un message l'explique. « Nouvelle liste » (lien discret en haut) demande confirmation dans une Sheet. |
| Ingrédients | `ingredients-clair`, `-sombre`, `-renommer` | Liste alphabétique avec lettres de section. Toucher le nom passe la ligne en renommage (champ + ✓ + ×). L'interrupteur « Placard » est présent sauf pour les ingrédients jamais utilisés, qui affichent « Supprimer » à la place. |
| 360 px | `r360-*` | Contrôle que tout tient en 360 px de large. |
| Bureau | `screens/bureau/bureau-recettes`, `bureau-fiche` | Les onglets passent dans une barre en haut (onglet actif sur fond rouge pâle). Fiche sur deux colonnes : photo et actions à gauche, contenu à droite ; elle repasse sur une colonne en dessous d'environ 1000 px. Conteneur `max-width: 1240px`. |

## 5. Lignes d'ingrédients du formulaire (point délicat)

- En liste, chaque ingrédient est **une ligne compacte** : un `<button>` qui occupe toute la largeur (quantité en rouge, nom, note en dessous en gris), suivi des boutons ↑ et ↓. Pas de glisser-déposer.
- Toucher la ligne ouvre **`IngredientSheet`** :
  - **Quantité** : facultative, `inputMode="decimal"`, accepte `1/2` et `1,5`, aide « ex. 1/2 ou 1,5 » ;
  - **Unité** : grille de 3 × 3 boutons radio (`role="radiogroup"`) : g, kg, ml, cl, l, pièce, c. à soupe, c. à café, pincée ;
  - **Ingrédient** : combobox avec autocomplétion sur les ingrédients existants ; la dernière option est « Créer « {saisie} » » quand rien ne correspond exactement ;
  - **Note** : facultative ;
  - boutons « Supprimer » (secondaire) et « Valider » (principal).
- « Ajouter un ingrédient » ajoute une ligne vide et ouvre directement la feuille.
- Étiquettes : champ avec puces supprimables. L'autocomplétion propose les étiquettes existantes, et Entrée crée une nouvelle étiquette.
- Validation du titre : « Donne un titre à la recette. » ou « Une recette porte déjà ce titre. Choisis-en un autre. »
- Quitter avec des modifications non enregistrées : Sheet « Quitter sans enregistrer ? Tes modifications seront perdues. » avec « Continuer à modifier » (principal) et « Quitter sans enregistrer ».

## 5 bis. Recadrage de la photo (sans maquette)

Cet écran s'ouvre juste après le choix d'une photo dans le formulaire. Il n'a pas de maquette : construis-le avec les tokens et les composants existants.

- **Plein écran**, sur fond `#000` dans les deux thèmes, comme l'éditeur de Photos d'iOS. Pas de TabBar.
- Au centre, un **cadre fixe au format 4:3**, aussi large que l'écran moins `--space-4` de chaque côté, avec une bordure blanche de `--border-width`. L'extérieur du cadre est assombri par `--color-scrim`.
- L'image se **déplace au doigt** sous le cadre et se **zoome au pincement**. Elle couvre toujours tout le cadre : on ne peut pas la dézoomer en dessous.
- Sous le cadre, un **curseur de zoom** (`<input type="range">`, libellé « Zoom ») pour le clavier et pour zoomer à une main.
- En bas, dans une barre fixe qui respecte `env(safe-area-inset-bottom)` : `Button` « Annuler » (secondary) à gauche et `Button` « Valider » (primary) à droite. Échap annule.
- « Valider » ferme l'écran et lance l'envoi : la zone photo du formulaire passe dans son état d'envoi avec la barre de progression.
- Le titre lu par le lecteur d'écran est « Recadrer la photo » (`role="dialog"`, `aria-modal`).

## 6. Contenus d'exemple

Les données des maquettes servent à l'illustration : ne les mets **pas** en dur et ne les utilise pas comme données initiales. Les étapes du curry, les ingrédients et étapes des tagliatelles et du riz cantonais, ainsi que les recettes Soupe de potiron, Quiche lorraine et Chili sin carne, ont été inventés pour remplir les écrans.

## 7. Hors champ (ne pas implémenter)

Planning de repas, temps de préparation ou de cuisson, notes ou avis, partage ou multi-utilisateur, import depuis une URL, rayons de supermarché.

## 8. Contenu du dossier

```
DESIGN.md                    ce fichier
tokens.css                   variables CSS clair + sombre
index.html                   sommaire cliquable de toutes les maquettes
screens/iphone/*.html        34 écrans iPhone (390 px de large, sauf r360-* en 360 px)
screens/bureau/*.html        Recettes et Fiche en 1280 px (mise en page fluide)
reference/tokens.html        nuancier, échelle typographique, contrastes
reference/composants.html    inventaire visuel des composants
reference/icone.html         icône d'app
assets/icon/                 menus-icon.svg, apple-touch-icon.png (180), icon-192.png, icon-512.png
assets/photos/               trois photos de plats utilisées dans les maquettes
```

Pour le manifeste PWA : `display: "standalone"`, `lang: "fr"`, `theme_color` `#FFFFFF` en clair et `#0E0E0E` en sombre (deux balises `<meta name="theme-color" media="(prefers-color-scheme: …)">`), et `apple-touch-icon.png` déclaré dans `<head>`.
