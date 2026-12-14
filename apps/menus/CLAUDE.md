# Menus — `menus.zazi.cool`

> Les règles communes (conventions, Docker, Compose, déploiement, Git) sont dans le
> [`CLAUDE.md` racine](../../CLAUDE.md). Ce fichier ne décrit que ce qui est propre à l'app.

## Contexte

Recettes et liste de courses personnelles : ranger ses recettes (photo, ingrédients, étapes,
macros), en choisir quelques-unes avec un nombre de portions, obtenir une liste de courses
additionnée et l'envoyer dans la liste « Courses » de Rappels (iPhone) par un Raccourci Apple.
Privé (un seul utilisateur), mobile d'abord, utilisable sur ordinateur.

- **Spec** (fait foi pour le comportement) : [`docs/specs/menus.md`](../../docs/specs/menus.md).
- **Design** (fait foi pour la mise en page et les textes) :
  [`docs/menus/menus-design/DESIGN.md`](../../docs/menus/menus-design/DESIGN.md), `tokens.css`
  et les maquettes de `screens/`.
- **Tâches** : [`docs/menus/taches.md`](../../docs/menus/taches.md) (T1 à T15, une branche et une
  PR chacune). Chaque tâche ajoute ci-dessous une section courte.

**Statut : déploiement en cours** (T15 ; T1 à T14 faits). Reste à faire : ajouter
`https://menus.zazi.cool/healthz` au service d'uptime dès qu'il sera choisi (décision ouverte du
`CLAUDE.md` racine).

Ossature reprise de `habits` : Go est une API JSON sous `/api/` et sert aussi `GET /healthz`
(liveness, sans base), `GET /readyz` (base jointe) et `GET /version` (SHA git) ; le front
**React + TypeScript + Vite** de `web/` est embarqué dans le binaire.

## Configuration

Variables d'environnement (voir `.env.example`) : `DATABASE_URL` et `ADMIN_PASSWORD_HASH`
(obligatoires ; hash bcrypt produit par `make hash-password`), `PORT` (`8080`), `BASE_URL`
(`https://menus.zazi.cool` : contrôle d'`Origin`, cookie `Secure`/`__Host-` et HSTS si
`https://`), `TRUST_PROXY` (`false` ; `true` derrière Traefik pour lire l'IP dans
`X-Forwarded-For`), `RATE_LIMIT_LOGIN` (`10` par IP et par heure), `RATE_LIMIT_WRITES` (`120`
écritures par IP et par minute), `SHORTCUT_NAME` (`Courses zazi` : Raccourci appelé par
« Envoyer vers Rappels », non vide). Toutes sont lues et validées au démarrage
(`cmd/menus/main.go`) ; une valeur invalide arrête l'app.

## Commandes

Depuis `apps/menus/` (détails dans le `README.md`) : `make up` / `make down`, `make dev`
(Go sur la machine + Vite sur `:5173`), `make test` (Go avec intégration PostgreSQL + Vitest),
`make lint` (gofmt + `go vet` + `tsc` + Prettier), `make fmt`, `make web-build`,
`make build` (image taguée avec le SHA git), `make migrate`, `make hash-password`.
Mot de passe local : `menus-dev-password`.

## Conventions de l'app

- Paquets : `cmd/menus` (point d'entrée, configuration, arrêt propre), `cmd/hashpw`,
  `internal/server` (handlers HTTP et middlewares ; dépend des interfaces `Store` et
  `Authenticator`, pas des paquets concrets), `internal/auth` (bcrypt, sessions),
  `internal/ratelimit` (fenêtre glissante en mémoire), `internal/store` (accès PostgreSQL),
  `internal/dbtest` (base jetable pour les tests), `internal/migrate` (exécuteur de
  migrations), `migrations/` (SQL embarqué, appliqué au démarrage et par `menus migrate`).
  `internal/recipe` porte les règles métier (fonctions pures).
- Côté Go : bibliothèque standard, `pgx` et `golang.org/x/crypto`. Côté front : `react`,
  `react-dom`, `@fontsource/bricolage-grotesque` (NF8), `react-easy-crop` (NF7, T10 ; il
  tire `normalize-wheel`, sans autre dépendance) et l'outillage. Toute autre dépendance
  demande l'accord de Noah.
- **Copies de sécurité** (NF1) : `internal/auth`, `internal/ratelimit` et
  `internal/server/auth.go` sont copiés de `habits` (eux-mêmes issus de `home` et `linktree`).
  Leur en-tête le rappelle : un correctif de sécurité se reporte dans toutes les copies.
- Port local de la base Compose : **`5438`** (5433 à 5437 sont pris par les autres apps).
- Tests d'intégration : `TEST_DATABASE_URL` (posé par `make test`) ; `dbtest.New` donne un
  schéma jetable par test.

## Règles durables de la spec

À respecter dans toutes les tâches (détail dans la spec) :

- **NF2 — règles métier en Go uniquement** : validation, calcul des quantités, texte exporté.
  Le front affiche ce que renvoie l'API. Seules exceptions : la conversion de la saisie d'une
  quantité (`1/2`, `1 1/2`, `1,5`) en nombre et le filtrage de la grille des recettes.
- **Unicité sans casse ni accents** (titres de recette, ingrédients, étiquettes) : une clé de
  comparaison calculée en Go (minuscules, accents français retirés par table, espaces
  normalisés), stockée dans une colonne `*_key` unique. Ni dépendance ni extension PostgreSQL.
- **Arrondis** (§4) : pièce à l'entier supérieur ; masse et volume à 1 près sous 100, à 5 près
  au-delà, jamais 0 ; c. à soupe / café et pincée au demi supérieur ; à mi-chemin, au-dessus ;
  kg et l à partir de 1 000. Sur la fiche, aux portions de base, pas d'arrondi.
- **Photos au format 4:3**, recadrées dans le navigateur, ré-encodées en JPEG par Go (deux
  tailles), stockées en `bytea`. Le champ fichier n'a **pas** d'attribut `capture` (sinon iOS
  interdit la photothèque).
- **Police hébergée** : Bricolage Grotesque, graisses 500, 700 et 800 en `woff2` latin, servies
  par l'app (`font-src 'self'`), jamais depuis Google.

## Déploiement (T2)

- Manifests : `infra/apps/menus/` (`base/` + `overlays/prod/`), namespace **`menus`**, Ingress
  `menus.zazi.cool` (Middlewares `redirect-https` et `security-headers`), Service `menus` sur
  le port nommé `http` (8080). Sondes : `livenessProbe` sur `/healthz`, `readinessProbe` sur
  `/readyz`.
- **Une seule réplique** : les limitations de débit (connexion, écritures) sont en mémoire.
  Ressources (NF9) : `requests` `cpu: 10m`, `memory: 32Mi` ; `limits` `cpu: 200m`,
  `memory: 192Mi` (comme `home` : une photo de 4 000 × 4 000 décodée occupe environ 64 Mo).
  `readOnlyRootFilesystem: true` : l'envoi des photos doit rester lu en flux, sans fichier
  temporaire.
- Env en clair dans le Deployment : `BASE_URL=https://menus.zazi.cool`, `TRUST_PROXY=true`,
  `RATE_LIMIT_LOGIN=10`, `RATE_LIMIT_WRITES=120`, `SHORTCUT_NAME=Courses zazi`.
  `DATABASE_URL` et `ADMIN_PASSWORD_HASH` sont dans le Secret `menus-env`
  (`overlays/prod/secret.enc.yaml`, SOPS ; modèle : `secret.example.yaml`).
- **Flux actif depuis T15** : la Kustomization `menus` n'est plus suspendue ; `newTag` porte le
  SHA de l'image déployée, mis à jour par les PR `chore(infra): deploy menus <sha7>` du job
  `bump`, puis vérifié par `deploy-verify`. Premier déploiement : clé `menus` dans
  `app-db-passwords.enc.yaml`, vrai secret (`DATABASE_URL`, `ADMIN_PASSWORD_HASH`) et
  procédure de `infra/README.md`, « Première fois pour menus ». Un échec de `verify` au
  premier déploiement n'a pas de tag précédent : `git revert` de la PR (Flux revient à
  l'état sans app), constat, tâche `fix/menus-…`.
- **À surveiller** (spec §11) : la taille du `pg_dump` de `menus` une fois quelques photos
  enregistrées (photos en `bytea` dans la base).
- Base `menus` : créée par le Job `create-databases` et sauvegardée chaque jour
  (`infra/data`).

## Socle (T1)

- **API d'authentification** : `POST /api/login` (`{password}` → `204` + cookie ; `401`
  `bad_password` ; `429` `too_many_attempts`), `POST /api/logout` (`204`, ouvert sans session
  pour effacer un cookie périmé), `GET /api/session` (`{authenticated: true}`). Sans session,
  toute autre URL `/api/*`, connue ou non et quelle que soit la méthode, répond `401`
  `unauthorized` (CA14) ; avec session, une URL inconnue répond `404` JSON. Erreurs :
  `{"error": code, "message": texte FR}`.
- **Middlewares** (`internal/server/server.go`, dans l'ordre) : en-têtes de sécurité (CSP
  `pageCSP` de `habits`, plus `blob:` dans `img-src` depuis T10 ; `no-store`, HSTS si
  `https://`), contrôle `Sec-Fetch-Site` / `Origin` des requêtes non `GET` (`403`), **limitation des écritures** (`limitWrites` : toute
  requête `/api/` non `GET` sauf `login`, `RATE_LIMIT_WRITES` par IP et par minute, `429`
  `too_many_requests` ; les lectures ne comptent pas), corps JSON obligatoire (`415`).
- **Taille des corps (NF4)** : `decodeJSON(w, r, &v, limit)` ; `maxBody` = 64 Kio pour toutes
  les routes, au-delà `413` `too_large`. T5 passe une limite de 256 Kio pour `POST` et
  `PUT /api/recipes`.
- **SPA** : `web/embed.go` embarque `web/dist` ; `make` crée un `web/dist/.keep` pour que
  `go build` / `go vet` compilent avant le premier build du front. Toute URL hors `/api/`,
  `/healthz`, `/readyz`, `/version` et les fichiers du build sert `index.html` ; un fichier
  manquant sous `/assets/` donne `404`. Routes du front (`web/src/router.ts`, sans
  bibliothèque) : `/`, `/recipes/new`, `/recipes/{id}`, `/recipes/{id}/edit`, `/shopping`,
  `/ingredients`, `/login` ; `tabOf` donne l'onglet actif d'une route.
- **Golden files (CA15)** : `TestGoldenFiles` (`internal/server/golden_test.go`) écrit à chaque
  `go test` la réponse réelle des handlers dans `web/src/golden/*.json` (à committer) ;
  `web/src/golden.test.ts` les vérifie contre `web/src/types.ts` (`satisfies` + mêmes clés), et
  `npm test` lance `tsc --noEmit` avant Vitest. Golden en T1 : `session.json`. Chaque nouveau
  type de réponse ajoute son golden et sa vérification ; les types de `types.ts` reprennent mot
  pour mot ceux du §7.
- **Style** : CSS Modules (`*.module.css` à côté du composant) + variables de
  `web/src/styles/tokens.css` (copie exacte de celui du design ; le mettre à jour par copie).
  Aucune couleur en dur hors de ce fichier, sauf l'icône d'app (`src/assets/menus-icon.svg`).
  `styles/global.css` : `@font-face` des trois graisses (fichiers `woff2` du paquet
  `@fontsource`, résolus par Vite, licence OFL dans le paquet), reset, `:focus-visible`,
  classe `.visually-hidden`. `assetsInlineLimit: 0` : aucune URL `data:` de police. Aucune
  balise `<style>` ni attribut `style` dans `index.html` (CSP).
- **Composants créés** (`web/src/components/`) : `Button` (`primary`, `secondary`, `highlight`,
  `danger` ; `shadow`, `size`, `fullWidth`), `IconButton` (`label` obligatoire → `aria-label`),
  `TextField` (erreur = `ErrorBanner` sous le champ + `aria-invalid` + `aria-describedby`),
  `ErrorBanner` (`role="alert"`), `TabBar` (bas sur téléphone, 49 px +
  `env(safe-area-inset-bottom)` ; barre du haut à partir de 1 000 px, onglet actif sur
  `--color-tab-active`, `aria-current="page"` ; pastille de Courses en T12).
- **Coquille** (`web/src/App.tsx`) : vérifie la session au démarrage, sinon `LoginScreen`
  (pas de `TabBar`). Sur ordinateur, en-tête avec le logo et les onglets, conteneur
  `max-width: 1240px`. `PlaceholderScreen` tient la place des écrans à venir.
- **Connexion** (`screens/LoginScreen.tsx`, `lib/loginError.ts`) : `401` → « Mot de passe
  incorrect. » ; `429` → « Trop de tentatives. Réessaie dans quelques minutes. » et bouton
  désactivé jusqu'à la modification du mot de passe. Les textes du design priment sur ceux du
  serveur.
- **Déconnexion** : le design ne la place nulle part ; en attendant, un lien « Se
  déconnecter » en bas de l'onglet Ingrédients (à garder en T4).
- Manifeste et icônes depuis T14 (section « Finitions et app installable ») ; pas de
  service worker.

## Calcul des quantités (T3)

Paquet `internal/recipe` (fonctions pures, ni HTTP ni SQL) : `key.go`, `unit.go`,
`quantity.go`, tests en table (`CA8`, `CA9`, `CA10` nommés).

- **`Key(name)`** : clé de comparaison (colonnes `*_key`, tri alphabétique). `strings.ToLower`
  puis table de correspondance (à â ä ç é è ê ë î ï ô ö ù û ü ÿ, œ → oe, æ → ae) ; les autres
  lettres sont gardées (« piña ») ; `strings.Fields` normalise tous les espaces (tabulation,
  espace insécable compris). Le test `TestFoldGolden` écrit `web/src/golden/fold.json`
  (paires `{input, key}`, à committer) pour aligner la recherche du front (`fold`, T6).
- **`Unit`** : codes du §4 (`Gram`… `Pinch`), `Units()`, `Valid()`, `Family()`. Les
  constantes `Family` sont déclarées dans l'ordre d'affichage (masse, volume, pièce, c. à
  soupe, c. à café, pincée).
- **`Amount{Quantity, Unit, BaseServings, Servings}`** : une ligne d'une recette avec ses
  portions de base et les portions voulues. `Quantity` à 0 = ligne sans quantité. Une ligne
  sans quantité, d'unité inconnue ou à portions ≤ 0 n'ajoute rien (pas de panique : la
  validation est en T5).
- **`FormatLine(a)`** (fiche, T5) : aux portions de base, valeur enregistrée telle quelle
  dans l'unité saisie (`0,5 pièce`, `12,5 g`), en kg ou l exacts à partir de 1 000
  (`1,25 kg`) ; sinon même calcul que `Aggregate` sur la ligne seule (donc unité saisie).
- **`Aggregate(amounts)`** (Courses, T11) : toutes les lignes d'un ingrédient ; masse et
  volume additionnés en g ou ml, puis arrondis ; familles jointes par « + ».
- **Arrondis** : mise à l'échelle en flottants, puis entiers dès l'arrondi (g, ml, pièces,
  demis de cuillère) ; marge `1e-9` (`Floor(x + 0.5 + 1e-9)`, `Ceil(x - 1e-9)`). La valeur
  exacte aux portions de base passe par des millièmes entiers de l'unité.
- **Cas tranchés** :
  - la valeur arrondie en g ou ml est ré-exprimée **exactement** dans l'unité affichée :
    en cl au plus une décimale (495 ml → `49,5 cl`), en kg ou l sous 1 000 jusqu'à trois
    (0,125 kg × 2 → `0,25 kg`) ;
  - le passage en kg ou l se fait sur la valeur déjà arrondie à 5 près : 998 g → 1 000 →
    `1 kg` ; 1 049 g → 1 050 → `1,1 kg` (double arrondi assumé) ;
  - pluriel à partir de 2 : `1,5 pièce`, `1,5 pincée`, `2 pincées` ; « c. à soupe » et
    « c. à café » invariables ; jamais de `,0`.

## Catalogue d'ingrédients (T4)

- **Schéma** (`migrations/002_recipes.sql`) : `ingredients`, `tags`, `recipes` (sans
  `photo_id`, ajouté en T9), `recipe_ingredients` (pk `recipe_id, position` ; `ingredient_id`
  en `ON DELETE RESTRICT` ; `check` sur la liste des unités et « `unit` non nul si et
  seulement si `quantity` non nul ») et `recipe_tags` (cascade des deux côtés). Les colonnes
  `*_key` sont uniques et calculées en Go par `recipe.Key`. Index sur
  `recipe_ingredients (ingredient_id)` et `recipe_tags (tag_id)`.
- **Domaine** (`internal/recipe/ingredient.go`) : `Ingredient` (`UsedBy` = recettes
  distinctes), `IngredientPatch` (champs pointeurs : `nil` = inchangé), erreurs
  `ErrNotFound`, `ErrNameTaken`, `ErrInUse`, `ValidationError`. `IngredientName` normalise
  les espaces, garde la casse saisie et exige 1 à 60 caractères (points de code).
- **Store** (`internal/store/ingredients.go`) : `ListIngredients` trie par `name_key` et
  compte `usedBy` dans la même requête (sous-requête corrélée) ; `CreateIngredient` renvoie
  l'ingrédient existant avec `ErrNameTaken` sur l'erreur `23505` ; `UpdateIngredient` fait
  un seul `UPDATE … COALESCE` (renommer « oignon » en « Oignon » garde la même clé sur la
  même ligne, donc passe) ; `DeleteIngredient` supprime seulement si aucune ligne de recette
  ne l'utilise (`ErrInUse` sinon, la contrainte `RESTRICT` `23503` sert de filet).
- **API** (`internal/server/ingredients.go`) : `GET /api/ingredients` → `Ingredient[]`
  (jamais `null`) ; `POST` `{name, pantry?}` → `201` ou `409`
  `{"error":"ingredient_exists","message","ingredient"}` (CA6) ; `PATCH /{id}`
  `{name?, pantry?}` → `Ingredient`, `409 ingredient_exists` si la clé est à un autre ;
  `DELETE /{id}` → `204`, `409 ingredient_in_use` ; nom invalide → `422 invalid_ingredient` ;
  id non numérique ou inconnu → `404`. Goldens : `ingredient.json`, `ingredient-list.json`.
  Les tests serveur utilisent un faux catalogue en mémoire (`fakeIngredients`, intégré à
  `fakeStore`).
- **Front** : `lib/fold.ts` (clé du front, alignée sur `recipe.Key` : créée ici plutôt
  qu'en T6, qui la réutilise ; vérifiée contre `golden/fold.json` de T3) ;
  `lib/ingredients.ts` (`sections` : lettre = première lettre de la clé en majuscule, l'ordre
  reste celui du serveur ; `search` ; `usageLabel`). Composants `SearchField` (bouton
  « Effacer la recherche » qui rend le focus au champ) et `Switch` (`role="switch"`, case
  masquée, focus sur la piste ; passer un `aria-label` qui commence par le libellé visible
  quand il est ambigu : « Placard : Cumin »).
- **Écran** (`screens/IngredientsScreen.tsx`) : bascule et suppression envoient la requête
  puis affichent la réponse (pas d'optimisme) ; une erreur s'affiche en `ErrorBanner` en haut
  de la liste, et un `409` à la suppression recharge la liste. Renommage : une ligne à la
  fois, Entrée valide, Échap annule, nom identique = fermeture sans requête, erreur sous le
  champ ; après succès, la liste est rechargée (l'ordre peut changer) et le focus revient sur
  le nom. Suppression sans confirmation : l'ingrédient n'est utilisé nulle part et se recrée
  depuis le formulaire. Sur ordinateur, la liste est limitée à 720 px. Le lien « Se
  déconnecter » reste en bas de l'écran.

## Recettes (API, T5)

- **Domaine** (`internal/recipe/recipe.go`) : `Summary`, `Line`, `Recipe`, `Macros` (champs
  `*float64`, `nil` = non renseigné), `Input` / `LineInput` et `Input.Validate`, qui renvoie
  l'entrée à enregistrer : titre et étiquettes aux espaces normalisés, notes et étapes sans
  espaces autour, étiquettes dédoublonnées par clé (la première graphie gagne ; la limite de
  10 se compte après). Bornes du §4 en constantes (`MaxTitle`… `MaxMacro`) ; décimales
  vérifiées par `hasAtMostDecimals` (tolérance `1e-6`, 3 pour une quantité, 1 pour une
  macro). `photoId` < 1 → `422` ; son existence est vérifiée par le store (T9). Erreurs : `*ValidationError`,
  `ErrTitleTaken`, `ErrNotFound` (partagée avec les ingrédients).
- **Store** (`internal/store/recipes.go`) : `ListRecipes` en une requête (étiquettes par
  sous-requête `ARRAY(…)` triée par clé, `{}` si aucune) ; `GetRecipe` en deux (recette +
  étiquettes, puis lignes jointes aux ingrédients par `position`). `CreateRecipe`,
  `UpdateRecipe` et `DeleteRecipe` tiennent dans **une transaction** (`pgx.BeginFunc`) :
  `PUT` met à jour `recipes`, supprime puis réinsère lignes (`position` = index) et liens
  d'étiquettes, crée les étiquettes nouvelles par clé (`ON CONFLICT … DO UPDATE … RETURNING
  id` : la graphie existante est gardée), puis supprime les étiquettes orphelines ; la
  suppression d'une recette aussi. Un ingrédient inconnu (`23503`) devient une
  `ValidationError` (« Ligne N : cet ingrédient n'existe pas. »), un titre pris (`23505`)
  `ErrTitleTaken`. La création et la mise à jour relisent la recette dans la transaction.
- **API** (`internal/server/recipes.go`) : `GET /api/recipes` → `RecipeSummary[]` (jamais
  `null`, `tags` toujours un tableau) ; `GET /api/recipes/{id}?servings=N` → `Recipe`
  (`N` entier 1–50 sinon `422 invalid_servings` ; `shownServings` = N ou `servings` ;
  `quantity` reste la valeur enregistrée, `display` vient de `recipe.FormatLine`) ;
  `POST` → `201 Recipe`, `PUT /{id}` → `Recipe` (remplacement complet), `DELETE /{id}` →
  `204`. Erreurs : `422 invalid_recipe` (message de `Validate` affiché tel quel), `409
  title_taken` (« Une recette porte déjà ce titre. Choisis-en un autre. »), `404
  not_found`. Corps limité à **256 Kio** (`maxRecipeBody`) pour `POST` et `PUT`.
- **Tests** : validation en table (`internal/recipe/recipe_test.go`) ; store en intégration
  (titre pris sans casse ni accents, remplacement complet, étiquettes orphelines, rollback
  sur ingrédient inconnu) ; serveur : `CA1`, `CA2`, `CA8` et la suppression **contre le vrai
  store** (`dbHandler`, schéma jetable), validation, `404`, `401` et NF4 sur un faux
  (`fakeRecipes`, qui sert aussi aux goldens `recipe.json` et `recipe-list.json`).
- Types TS du §7 ajoutés à `web/src/types.ts` (`Unit`, `Macros`, `RecipeSummary`,
  `RecipeLine`, `Recipe`, `RecipeInput`).

## Écran Recettes (T6)

- **Écran** (`screens/RecipesScreen.tsx`) : charge `GET /api/recipes` (`listRecipes`) une fois,
  puis filtre côté front (exception NF2) ; l'ordre est celui du serveur (`title_key`). États :
  chargement (rien), erreur (`ErrorBanner` + « Réessayer »), première utilisation (liste
  vide : ni recherche ni puces, deux cartes en pointillés, « Créer ma première recette »),
  aucun résultat (texte de `noResultText`, « Tout effacer » vide recherche et puces puis rend
  le focus au titre). Un `role="status"` masqué annonce « N recettes sur M » quand un filtre
  agit. Le « + » (téléphone) et « Nouvelle recette » (ordinateur, à partir de 1 000 px)
  mènent à `/recipes/new`.
- **Filtrage** (`lib/filter.ts`) : `filterRecipes(list, query, tags)` garde les titres dont
  la clé `fold` contient celle de la recherche **et** qui ont toutes les étiquettes (ET,
  comparées par clé) ; `allTags` = union des étiquettes, une fois par clé, triée par clé ;
  `noResultText` construit les textes de l'état « aucun résultat » (« Aucune recette pour
  « … » », rappel des étiquettes ; sans recherche : « Aucune recette avec toutes ces
  étiquettes »). Les puces actives sont gardées dans l'ordre de la liste.
- **Composants** : `Chip` (filtre, `aria-pressed`, jaune si actif ; la variante supprimable
  viendra en T8), `RecipeImage` (aplat 4:3 + initiale, `role="img"` « {Titre}, sans photo » ;
  la photo depuis T10), `RecipeCard` (image + titre en lien vers `/recipes/{id}`, le lien
  couvre toute la carte par un `::after` ; le bouton +/✓ viendra en T12, au-dessus de ce
  lien). `followLink` (`router.ts`) gère le clic d'un lien interne
  (laisse au navigateur un clic avec modificateur).
- **Aplat** (`lib/aplatColor.ts`) : code de DESIGN §2 ; palette et blanc de l'initiale
  (`APLAT_TEXT`) ne vivent que là. La couleur passe par `style.setProperty("--aplat", …)`
  (CSSOM, permis par la CSP `style-src 'self'`), jamais par un attribut `style`.
  `initialOf` : premier caractère du titre en majuscule (« Œ » pour « œufs »).
- **Mise en page** : téléphone, 2 colonnes, puces sur une ligne qui défile (jusqu'aux bords) ;
  à partir de 1 000 px (même seuil que l'en-tête), titre, recherche et bouton sur une ligne,
  puces qui passent à la ligne, `repeat(auto-fill, minmax(210px, 1fr))`. Les cartes d'une
  rangée gardent la même hauteur.
- **Tests** : `CA7` (`lib/filter.test.ts`), `fold.test.ts` (toutes les paires de
  `fold.json`, depuis T4), `aplatColor.test.ts` (déterministe, dans la palette, couleurs des
  maquettes).

## Fiche recette (T7)

- **Écran** (`screens/RecipeScreen.tsx`, route `/recipes/{id}`, `key` = id dans `App.tsx`) :
  charge `GET /api/recipes/{id}` ; `404` → « Recette introuvable » et lien vers Recettes ;
  autre échec → `ErrorBanner`. Image (photo `full` ou aplat), titre, étiquettes (`TagList`),
  `Stepper` des portions (1–50), ingrédients, étapes numérotées (« Étape N : » masqué pour
  les lecteurs d'écran), « Macros par portion » si au moins une valeur, « Modifier »
  (`/recipes/{id}/edit`) et « Supprimer ». Sections sans contenu masquées.
- **Portions (NF2)** : chaque changement du `Stepper` appelle `getRecipe(id, N)` et affiche
  la réponse telle quelle (`display`) ; rien n'est recalculé côté front. Le `Stepper` suit
  les touchers tout de suite, les lignes suivent les réponses. **Dernière réponse
  gagnante** : `lib/latest.ts` (`latest()` → `start()` donne un ticket, `isLatest(ticket)`)
  ; une réponse plus ancienne arrivée après est ignorée. En cas d'échec de la dernière
  demande, le `Stepper` revient aux portions des lignes affichées et un `ErrorBanner`
  s'affiche. Recharger la fiche la remet aux portions de base.
- **Suppression** : `Sheet` « Supprimer « {titre} » ? » / « Cette action est définitive. »,
  boutons « Supprimer » (principal) et « Annuler » ; le focus va sur « Annuler »
  (`data-autofocus`) pour qu'Entrée ne supprime pas par erreur. Après `204`, retour à `/` ;
  un `404` (déjà supprimée) aussi.
- **Composants** : `Stepper` (`label`, `unitLabel` ; boutons `disabled` aux bornes,
  « Retirer une portion » / « Ajouter une portion », valeur en `aria-live` avec l'unité
  masquée), `Sheet` (`<dialog>` natif + `showModal()` piloté par `open` : focus piégé,
  Échap, focus rendu à l'ouvreur ; un clic sur le voile ferme ; `data-autofocus` ;
  montée de 200 ms coupée par `prefers-reduced-motion`), `Tag` / `TagList`,
  `IngredientList` (placard sous « Épices et placard », quantité en `--color-accent`,
  note en gris, colonne de quantité vide pour une ligne sans quantité),
  `MacrosBlock` (`lib/macros.ts` : `hasMacros`, `formatMacro` — virgule décimale, espace
  insécable avant « g », « — » pour une valeur absente).
- **Mise en page** : téléphone, image bord à bord avec retour, modifier et supprimer
  posés dessus, boutons « Modifier » / « Supprimer » en bas ; à partir de 1 000 px, grille à
  deux colonnes (image et actions à gauche, contenu à droite, lien « ← Recettes » au-dessus),
  `Stepper` dans un encadré `--color-surface-2`. Le bouton de sélection fixe (T12) ira dans
  cet encadré sur ordinateur et au-dessus de la `TabBar` sur téléphone.
- **Tests** : `lib/latest.test.ts` (dernière réponse gagnante), `lib/macros.test.ts`,
  `getRecipe` / `deleteRecipe` dans `api.test.ts`. Vérifié à la main : `CA8` (4 → 6 :
  « 300 g », « 2 pièces », « 1,5 c. à soupe » ; rechargement → 4), réponse lente ignorée,
  suppression, Échap, 360 / 390 / 1 280 px, clair et sombre, aucune violation CSP.

## Formulaire recette (T8)

- **Écran** (`screens/RecipeFormScreen.tsx`, routes `/recipes/new` et `/recipes/{id}/edit`,
  `key` dans `App.tsx`) : charge en parallèle `GET /api/ingredients`, `GET /api/recipes`
  (étiquettes connues, `allTags`) et, en modification, la recette (`404` → message et lien
  vers Recettes). `TopBar` (« Annuler », titre), `PhotoField` (T10), Titre,
  `Stepper` des portions, `TagField`, ingrédients (`IngredientRowEditor` + feuille), étapes
  (`StepEditor`), macros repliées (`aria-expanded` ; dépliées si la recette en a déjà),
  barre « Enregistrer » fixe avec la safe area. Sur téléphone, la `TabBar` est masquée dans
  le formulaire (sa place est prise par « Enregistrer ») ; à partir de 1 000 px, colonne
  centrée de 720 px. Après succès : `navigate('/recipes/{id}', {force, replace})`.
- **État** (`lib/recipeForm.ts`, pur) : `RecipeForm` (lignes et étapes avec une `key` stable
  pour React), `formFromRecipe`, `toInput` (→ `RecipeInput` dans l'ordre affiché ; lignes
  sans ingrédient ignorées, unité `null` sans quantité, étapes vides retirées, titre vide
  refusé localement, macro non numérique refusée), `isModified` (JSON sans les clés ; l'unité
  gardée sur une ligne sans quantité ne compte pas), `move`, `addTag` (espaces normalisés,
  doublon par `fold`, 10 au plus).
- **Erreurs** : `422 invalid_recipe` → le message de Go s'affiche sous la section concernée,
  trouvée par `fieldOf(message)` (motifs « Ligne N : », « étape », « étiquette », « titre »,
  « portions », « macros » ; sinon au-dessus d'« Enregistrer ») : l'API reste inchangée, et
  un nouveau message Go doit garder un de ces mots ou tombera en erreur générale. `409
  title_taken` → sous le titre, focus sur le champ. Réseau ou `5xx` → au-dessus
  d'« Enregistrer ».
- **Lignes d'ingrédients** : la ligne entière est un bouton qui ouvre `IngredientSheet` ; la
  quantité affichée est celle saisie (`quantityLabel`, sans arrondi ni passage en kg : on
  édite la valeur enregistrée). « Ajouter un ingrédient » ajoute une ligne vide et ouvre la
  feuille ; fermée sans ingrédient, la ligne disparaît. La feuille ne modifie le formulaire
  qu'à « Valider » ; focus initial sur Quantité.
- **Saisie de quantité** (`lib/quantity.ts`, exception NF2) : `parseQuantity` (`1,5`, `1.5`,
  `,5`, `1/2`, `1 1/2`, espaces ; vide → `null` ; `0` et négatif → « supérieure à 0 » ;
  `1/0`, texte, `1e3`, `½` → format). Bornes et décimales restent à Go. `units` : grille
  3 × 3 et libellés ; `quantityText` (virgule, 3 décimales au plus).
- **Ingrédient** : `Combobox` (ARIA 1.2, premier choix surligné) sur `suggest` (`fold`,
  8 propositions) ; « Créer « … » » seulement si aucun nom n'a la même clé (CA6). Créer
  appelle `createIngredient` (`pantry: false`), qui renvoie l'ingrédient existant sur `409
  ingredient_exists` ; un nom tapé en entier sans le choisir dans la liste est retrouvé par
  sa clé à « Valider ».
- **Étiquettes** (`TagField`) : puces « Retirer l'étiquette X », même `Combobox` sans
  surlignage automatique (Entrée crée le texte tapé ; ↓ puis Entrée choisit une proposition),
  champ désactivé à 10.
- **Quitter** : `setLeaveGuard` (`router.ts`) intercepte toute navigation de l'app
  (« Annuler », onglets, logo) tant que le formulaire est modifié et ouvre la `Sheet`
  « Quitter sans enregistrer ? » (« Continuer à modifier » a le focus) ; `navigate(to,
  {force: true})` passe outre. Rechargement et fermeture de l'onglet : `beforeunload`
  (texte du navigateur). **Le bouton retour du navigateur n'est pas intercepté** (impossible
  de façon fiable avec `popstate`) : les modifications sont alors perdues.
- **Composants** : `TopBar`, `Combobox`, `TagField`, `IngredientRowEditor`,
  `IngredientSheet`, `StepEditor` ; `Sheet` gagne `closeLabel` (bouton ×) et `dialogRef`,
  `Stepper` `groupLabel` et `labelClassName`, `TextField` `ref`. `ApiError` porte le corps
  de la réponse (`body`).
- **Tests** : `quantity.test.ts`, `suggest.test.ts` (dont `CA6`), `recipeForm.test.ts`,
  `createIngredient` / `updateRecipe` dans `api.test.ts`, garde de sortie dans
  `router.test.ts`. Vérifié à la main : `CA1` (titre, deux étiquettes, quatre lignes dont un
  ingrédient créé, deux étapes), `CA2` (étapes permutées, étiquette retirée, titre changé),
  `CA6` (« Oignon » propose « oignon », sans « Créer »), titre vide, titre pris, macro
  invalide, quantité `1/0`, feuille « Quitter », 360 / 390 / 1 280 px, clair et sombre,
  aucune violation CSP.

## Photos (API, T9)

- **Schéma** (`migrations/003_photos.sql`) : `photos` (`"full"` et `card` en `bytea`,
  `created_at`) et `recipes.photo_id` (fk nullable, **unique** : une photo appartient à une
  recette au plus). `full` est un mot réservé de PostgreSQL : toujours l'écrire `"full"`.
- **Traitement** (`internal/images`, fonctions pures, dérivé de `home`) : `DecodeConfig`
  avant le décodage ; JPEG ou PNG seulement (`ErrFormat` si un autre format d'image est
  reconnu par `http.DetectContentType`, `ErrUnreadable` pour tout le reste, JPEG cassé
  compris), côté > 4 000 px → `ErrTooLarge`. Recadrage au centre en 4:3 si le rapport
  s'écarte de plus de 1 % ; `full` ≤ 1 600 × 1 200, `card` = carré central de la photo 4:3
  (côté = hauteur) ≤ 480 × 480 ; jamais d'agrandissement. Toujours du JPEG qualité 85, la
  transparence aplatie sur du blanc ; le ré-encodage retire EXIF et GPS.
- **Réduction maison** (`internal/images/resize.go`), sans `golang.org/x/image` (prévu par
  la tâche, non ajouté) : ses filtres de qualité allouent un tampon de 32 octets par colonne
  de sortie et ligne source (environ 150 Mo pour 4 000 × 3 000), au-delà des 192 Mi du pod.
  Ici, moyenne par surface (filtre boîte) en lisant la source ligne par ligne via
  `image/draw` : pic mesuré d'environ 40 Mo pour un JPEG de 4 000 × 3 000 et 86 Mo pour un
  PNG de 4 000 × 4 000.
- **API** (`internal/server/photos.go`) : `POST /api/photos` (`multipart/form-data`, champ
  `file`, lu en flux par `MultipartReader`, jamais `ParseMultipartForm`) → `201 {id}` ;
  corps limité à 10 Mio + 64 Kio d'enveloppe, fichier lu à 10 Mio + 1 octet → `413
  too_large` ; autre format → `415 unsupported_format` ; illisible ou trop grand → `422
  invalid_photo` ; pas de champ `file` ou pas de multipart → `400`. `jsonOnly` (copie de
  `habits`) n'accepte `multipart/form-data` que pour cette route. **Une photo traitée à la
  fois** : sémaphore `photoSlot` (canal d'une place) ; un second envoi attend, ou abandonne
  si le client part. La limitation des écritures compte les envois.
  `GET /api/photos/{id}?size=card|full` → `image/jpeg`, `Cache-Control: private,
  max-age=31536000, immutable` ; `size` absent ou inconnu → `422 invalid_size` ; inconnue →
  `404`. Sous session (`401` sinon). Golden `photo.json`, type TS `PhotoUpload`.
- **Rattachement** (`internal/store/recipes.go`) : `photoId` inconnu (fk) ou déjà pris
  par une autre recette (unique) → `ValidationError` (`422 invalid_recipe`), distinguées du
  titre pris par le nom de la contrainte. `PUT` lit l'ancienne photo `FOR UPDATE` et la
  supprime si elle change ; `DELETE` la supprime (`RETURNING photo_id`), dans la même
  transaction que la recette.
- **Purge** (`Store.DeleteOrphanPhotos(ctx, cutoff)`, l'horloge vient de l'appelant) :
  photos sans recette créées avant `now − 24 h`, au démarrage puis toutes les heures dans
  la boucle `cleanUp` de `cmd/menus/main.go` (avec les sessions), arrêtée avec le contexte.
- **Tests** : `images_test.go` (CA4, CA4b, PNG transparent, erreurs, filtre boîte),
  `internal/images/imagestest` (images de test, JPEG avec EXIF GPS) ; `photos_test.go`
  du serveur (CA4, CA4b, erreurs, cache, session, débit, sémaphore sur un faux ; CA5 de bout
  en bout sur le vrai store) ; `store/photos_test.go` (CA5 : remplacement, retrait,
  suppression, purge 25 h / 23 h / rattachée).

## Photos (front, T10)

- **Parcours** (`components/PhotoField.tsx`, en haut du formulaire) : zone vide « Prendre ou
  choisir une photo » / « Appareil photo ou photothèque » → `<input type="file"
  accept="image/*" hidden>` **sans `capture`** → `CropScreen` → « Valider » ferme le
  recadrage et envoie aussitôt : aperçu pâli, `<progress>` et pourcentage, « Annuler
  l'envoi » ; puis aperçu 4:3 avec « Remplacer » (relance choix et recadrage) et « Retirer »
  (`photoId` à `null`). Échec : `ErrorBanner` (message du serveur pour un `4xx`, sinon
  message réseau), photo précédente gardée, « Réessayer l'envoi » renvoie le même JPEG.
  Fichier illisible → « Impossible de lire cette image. Choisis une autre photo. ». Le
  `photoId` reçu n'est enregistré qu'avec la recette ; une photo envoyée puis abandonnée est
  purgée par le serveur au bout de 24 h. L'aperçu d'un envoi réussi est le JPEG local (URL
  `blob:`), sans nouveau téléchargement.
- **Formulaire** (`RecipeFormScreen`) : `photoId` hors de `RecipeForm` (il vient de l'envoi,
  pas de la saisie), passé à `toInput(form, photoId)`. Un `photoId` différent de celui chargé,
  ou un envoi en cours, compte comme une modification (feuille « Quitter »). « Enregistrer »
  est désactivé pendant un envoi et affiche « Envoi de la photo… ».
- **Recadrage** (`components/CropScreen.tsx`, DESIGN §5 bis) : `<dialog>` natif ouvert par
  `showModal()` (fond inerte, focus piégé, Échap → `cancel` intercepté = « Annuler »), titre
  masqué « Recadrer la photo », fond `#000` et cadre blanc dans les deux thèmes (seules
  couleurs en dur hors `tokens.css` avec l'icône), extérieur en `--color-scrim`, pas de
  `TabBar`. Cadre (`frameSize`) : largeur de la place moins `--space-4` de chaque côté,
  réduit si la hauteur manque (téléphone en paysage, ordinateur). **Zoom minimal**
  (`coverZoom`) : `react-easy-crop` affiche l'image en `contain` à zoom 1 ; le minimum est
  le zoom où elle couvre le cadre, le maximum 5 fois plus. Curseur `<input type="range">`
  « Zoom » (focus initial), molette, pincement ; le cadre (`role="group"`) déplace la photo
  aux flèches. « Valider » reste désactivé tant que la bibliothèque n'a pas donné la zone
  (`onCropComplete`). Fondu d'ouverture coupé par `prefers-reduced-motion`. Après
  « Annuler » ou Échap, le focus revient au bouton qui a ouvert le recadrage.
- **CSP** : `react-easy-crop` injecte par défaut une balise `<style>`, refusée par
  `style-src 'self'` : `disableAutomaticStylesInjection` et import de
  `react-easy-crop/react-easy-crop.css` dans `CropScreen.tsx` (émis dans le CSS du build) ;
  nos classes passent devant par une spécificité plus forte (`.stage .frame`). Ses
  `transform` passent par le `style` de React (CSSOM), permis. L'image à recadrer est une URL
  `blob:` (`URL.createObjectURL`) : **`img-src` gagne `blob:`** dans `pageCSP`
  (`internal/server/auth.go`, seul écart avec `habits` ; seules les pages de l'app peuvent
  créer une telle URL). Une URL `data:` aurait copié la photo entière en mémoire.
- **Orientation (CA4b)** : la photo est chargée dans un `<img>` (`loadImage`, `decode()`),
  qui applique l'orientation EXIF (`image-orientation: from-image`, défaut des navigateurs
  actuels, pour l'affichage, `naturalWidth` et `drawImage`) ; jamais de lecture des octets.
  Safari décode aussi le HEIC ainsi ; la sortie est toujours du JPEG.
- **Canvas** (`lib/cropImage.ts`) : `cropToJpeg` dessine **seulement la zone recadrée**
  (`croppedAreaPixels`) dans un canvas de `outputSize` (jamais l'image entière : Safari
  limite un canvas à environ 16 Mpx), `imageSmoothingQuality = "high"`, puis
  `toBlob("image/jpeg", 0.9)`. `outputSize` : largeur multiple de 4 bornée par 1 600, la
  zone et `hauteur × 4/3`, hauteur = largeur × 3/4 : 4:3 exact, sans agrandissement
  (1 599 × 1 200 → 1 596 × 1 197).
- **Envoi** (`lib/upload.ts`) : `XMLHttpRequest` (seul à remonter la progression d'un envoi,
  `upload.onprogress`), champ `file`, `photo.jpg`. Erreurs : `errorFrom(status, texte)`
  partagé avec `api.ts` (code et message du serveur : `413`, `415`, `422`, `401`…) ; `413`
  sans JSON (proxy) → « Photo trop lourde : 10 Mo au plus. » ; réseau → `ApiError` 0 ;
  `AbortSignal` → code `aborted` (aussi quand le navigateur ne déclenche pas `abort`).
  Quitter le formulaire annule un envoi en cours.
- **Affichage** (`RecipeImage`, prop `size`) : `card` dans la grille (carré central de
  480 px, montré en 4:3 `object-fit: cover`, donc son centre ; `loading="lazy"`), `full` sur
  la fiche ; `alt` = titre. Une photo qui ne charge pas retombe sur l'aplat. Les photos sont
  servies `immutable` : un identifiant supprimé reste visible depuis le cache du navigateur,
  ce qui est sans effet puisque l'identifiant change à chaque photo.
- **Aperçu du formulaire** en 4:3 (et non 16:10 comme la maquette `form-sombre`) : il montre
  exactement la zone cadrée, celle de la fiche. La zone vide garde le 16:10 de `form-clair`.
- **Tests** : `lib/cropImage.test.ts` (`outputSize` pour des zones 4:3 de 4 à 8 000 px :
  ≤ 1 600 × 1 200, ratio à 1 % près, jamais d'agrandissement ; `frameSize`, `coverZoom`),
  `lib/upload.test.ts` (faux `XMLHttpRequest` : champ `file`, progression, `413`, `415`,
  `422`, `401`, `413` sans JSON, réseau, annulation). Vérifié à la main dans Chrome (390 et
  1 280 px, clair et sombre) : photo stockée en paysage avec orientation EXIF 6 → recadrage
  droit, fiche = zone cadrée (560 × 420, sans agrandissement), carte = son centre
  (420 × 420) ; photo de 4 000 × 3 000 → JPEG de 1 600 × 1 200 envoyé ; progression (envoi
  ralenti), « Annuler l'envoi », erreur puis « Réessayer l'envoi », fichier illisible,
  remplacement (ancienne photo supprimée en base), retrait, abandon après envoi (recette
  inchangée, photo orpheline), zoom au clavier, Échap, aucune violation de CSP
  (`securitypolicyviolation`). **Vérifié dans Safari du simulateur iOS** (iPhone 18 Pro) :
  le champ propose Photothèque, Prendre une photo et Choisir le fichier ; photo à
  orientation EXIF 6 choisie dans la photothèque → recadrage droit, pincement et
  glissement au doigt, fiche = zone cadrée, carte = son centre. Pas encore refait sur un
  vrai iPhone avec une photo HEIC de l'appareil photo.

## Sélection et courses (API, T11)

- **Schéma** (`migrations/004_selection.sql`) : `selection_recipes` (`recipe_id` pk, cascade
  → CA3 ; `servings` 1–50 ; `added_at` donne l'ordre des recettes), `selection_choices`
  (`ingredient_id` pk, cascade ; seulement les choix qui diffèrent du défaut),
  `selection_extras` (`label` 1–80 caractères, ordre de saisie = `id`). Une seule sélection :
  pas de colonne `selection_id`. Le numéro `003` est à T9 : l'exécuteur applique chaque
  fichier non encore vu, un trou ou un ordre d'arrivée différent ne gêne pas.
- **Domaine** (`internal/recipe/shopping.go`, pur) : `Selection` (recettes, lignes de
  toutes les recettes, choix, articles libres) → `BuildShoppingList` : regroupe les lignes
  par ingrédient, `Aggregate` (T3), `Checked` = `DefaultChecked(pantry)` (coché sauf placard)
  sauf choix enregistré, tri par `Key` puis id, `toBuy` / `pantry`, `ExportText` (articles
  cochés des deux sections fusionnés et triés, puis articles libres ; `Nom — display` ou
  `Nom` ; `\n` sans ligne finale). Notes non reprises. `ExtraLabel` : espaces autour
  retirés, 1 à 80 caractères. `ShortcutURL(nom, texte)` : `url.QueryEscape` puis `+` →
  `%20` (et non `url.PathEscape`, qui laisse `&`, `=` et `+` : un article « Sel & poivre »
  couperait le texte) ; une liste de 60 articles fait environ 3,6 Ko.
- **Store** (`internal/store/shopping.go`) : `Selection` en **quatre requêtes fixes**
  (recettes, lignes jointes aux recettes et ingrédients, choix, articles libres), quel que
  soit le nombre de recettes. `SelectRecipe` : un `INSERT … SELECT … ON CONFLICT DO UPDATE`
  (`servings` nil → portions de la recette ; recette inconnue → `ErrNotFound` ; la place
  dans la liste est gardée). `SetChoice` (transaction) : `ErrNotFound` si aucune recette
  sélectionnée n'utilise l'ingrédient, sinon enregistre le choix s'il diffère du défaut,
  supprime la ligne s'il y revient. `AddExtra` compte et insère en une requête (au-delà de
  50 : `ErrTooManyExtras`, une `ValidationError`). `ClearSelection` vide les trois tables en
  une transaction. Un choix sur un ingrédient qui quitte la liste reste en base (invisible,
  ignoré par `BuildShoppingList`) jusqu'à « Nouvelle liste ».
- **API** (`internal/server/shopping.go`) : toutes les routes répondent `200 ShoppingList`,
  recalculée après l'écriture. `GET /api/shopping` ; `PUT /recipes/{id}` `{servings?}`
  (corps vide, `{}` ou `null` → portions de la recette ; hors 1–50 → `422
  invalid_servings` ; non entier → `400`) ; `DELETE /recipes/{id}` ; `PUT /items/{id}`
  `{checked}` (absent → `422 invalid_choice`) ; `POST /extras` `{label}` (`422
  invalid_extra` : libellé vide, > 80, 51ᵉ article) ; `DELETE /extras/{id}` ; `DELETE
  /api/shopping` (« Nouvelle liste »). Recette, article ou ingrédient absent de la liste →
  `404 not_found` (pas d'idempotence : le front recharge la liste). `shortcutUrl` part de
  `Config.ShortcutName` (`SHORTCUT_NAME`).
- **Tests** : purs (`CA9`, `CA10` via la liste, `CA11`, ordre, URL et sa longueur) ; store
  en intégration (`CA9`, `CA3`, choix, 50 articles, vidage) ; serveur contre le vrai store
  (`CA3`, `CA9`, `CA11`, validation) ; `CA12` avec le vrai `auth.Manager` (deux connexions,
  deux handlers sur la même base, déconnexion de l'un, puis `DELETE`) ; `NF5` : 10 recettes
  de 15 lignes, compteur de requêtes pgx (`queryCounter`, comme `habits`) : **5 requêtes**
  par écriture (1 + 4 lectures) avec 1 ou 10 recettes, quelques ms. Faux store
  `fakeShopping` (dans `fakeStore`) pour le golden `shopping-list.json` (sélection CA9 avec
  les choix de CA11).
- Types TS du §7 ajoutés à `web/src/types.ts` (`ShoppingItem`, `ShoppingList`).

## Sélection et Courses (écran, T12)

- **État partagé** (`lib/selection.ts`) : un magasin hors React (`createSelection`, instance
  `selection`, lu par `useSelection` via `useSyncExternalStore`) qui garde la dernière
  `ShoppingList` reçue. Chargé à la connexion (`App.tsx`), à l'ouverture de Courses et au
  retour de l'app au premier plan (`visibilitychange`) : CA12. **Chaque écriture**
  (`selection.write(requête, {optimistic, report})`) affiche tout de suite un correctif
  optimiste (`withRecipe`, `withoutRecipe`, `withChecked`, `withoutExtra` : seulement ce que
  le toucher change, aucune quantité recalculée, NF2), puis la réponse de Go remplace tout.
  **Dernière réponse gagnante** : un ticket par requête, recharges comprises ; seule la
  réponse de la dernière s'applique. En cas d'échec de la dernière : retour à la liste
  d'avant, message de Go (`error`, affiché par l'écran courant ; `report: false` quand
  l'appelant l'affiche lui-même), puis rechargement silencieux pour montrer ce qui a été
  réellement enregistré. Un `404` (liste périmée, modifiée ailleurs) recharge sans message.
  Pas de rechargement pendant une écriture en cours (sa réponse est au moins aussi
  fraîche).
- **Rien de coché** = `exportText` vide (`canSend`) : texte construit par Go, les articles
  libres comptent. « Envoyer vers Rappels » et « Copier la liste » sont alors `disabled`
  avec « Coche au moins un article pour envoyer la liste. ». Leurs actions : section
  « Export (T13) ».
- **Carte** (`RecipeCard`, props `selected`, `onToggle`) : bouton +/✓ en haut à droite,
  `z-index` au-dessus du lien qui couvre la carte, `aria-pressed`, libellés « Ajouter
  « … » à la liste de courses » / « Retirer « … » de la liste de courses ». L'ajout envoie
  `PUT /api/shopping/recipes/{id}` avec `{}` (portions de la recette). Le contour de la
  carte ne suit plus que le focus du lien (`:has(.link:focus-visible)`).
- **Fiche** : `selectionButton(portionsDansLaListe | undefined, portionsAffichées)` (pure,
  testée) donne l'action, le libellé, la variante et `aria-pressed` des trois états
  (« Ajouter à la liste · N portions », « Dans la liste · N portions ✓ » secondaire,
  « Mettre à jour · N portions »). Le `Stepper` de la fiche reste aux portions de base à
  l'ouverture, même si la recette est dans la liste avec d'autres portions (d'où « Mettre à
  jour »). Un seul bouton : fixé au-dessus de la `TabBar` sur téléphone, dans l'encadré
  `--color-surface-2` (48 px, ombre) à partir de 1 000 px. Après une suppression, la
  sélection est rechargée (CA3 : la pastille suit).
- **`SelectionBar`** : lien « N recettes · Liste de courses → » vers `/shopping`, affiché
  par `RecipesScreen` dès que la sélection n'est pas vide ; fixé 12 px au-dessus de la
  `TabBar` sur téléphone, `sticky` en bas à droite (420 px) sur ordinateur.
- **Pastille** (`TabBar`, prop `selected`) : nombre de recettes, masquée à 0 ; le chiffre est
  `aria-hidden` et un texte masqué « , N recettes sélectionnées » complète le nom du lien.
- **Courses** (`screens/ShoppingScreen.tsx`) : « Nouvelle liste » (bouton discret en haut →
  `Sheet` « Commencer une nouvelle liste ? », « Vider la liste » / « Annuler », focus sur
  « Annuler », erreur dans la feuille) ; état vide (aucune recette **et** aucun article
  libre) avec le lien « Choisir des recettes » ; sinon les sections présentes seulement si
  elles ont du contenu, sauf « Articles libres » toujours là. Recettes choisies : titre,
  `Stepper` 1–50 (`groupLabel` « Portions pour … »), × « Retirer « … » de la liste ».
  `CheckRow` : `<label>` sur toute la ligne (52 px), vraie case `.visually-hidden`, focus
  montré sur le carré, `Nom — display` tel que renvoyé. Articles libres : formulaire
  (Entrée ou +), le texte reste tant que Go n'a pas répondu, message de Go sous le champ
  (`aria-invalid`) ; carré coché décoratif (un article libre est toujours exporté), ×
  « Supprimer « … » ». Barre d'actions fixe au-dessus de la `TabBar` sur téléphone ;
  sur ordinateur, colonne de 720 px comme Ingrédients et barre `sticky` en bas.
- **Tests** : `lib/selection.test.ts` (trois états du bouton, libellés, correctifs,
  dernière réponse gagnante, échec ancien ignoré, restauration et message, `404`,
  rechargement bloqué pendant une écriture), routes de la sélection dans `api.test.ts`.
  Vérifié à la main (390, 360 et 1 280 px, clair et sombre, clavier, aucune violation CSP) :
  `CA9`, `CA11` (texte lu par une seconde session), `CA3` (pastille 3 → 2), `CA12` (liste
  construite dans une session, retrouvée dans l'autre ; ajout fait ailleurs repris au
  retour au premier plan ; vide après « Nouvelle liste »), six touchers rapides sur le
  `Stepper` de Courses (3 → 9 à l'écran et en base), article libre vide (`422`).
- **Piège du dev local** : les cookies ne sont pas séparés par port. Deux apps sur
  `localhost` (ports différents) se partagent le cookie `session` dans un même navigateur ;
  ouvrir la seconde par `127.0.0.1` (avec `BASE_URL` assorti) évite de perdre la session.

## Export (T13)

- **« Envoyer vers Rappels »** (`ShoppingScreen`) : `window.location.href =
  list.shortcutUrl`, l'URL de Go telle quelle (NF2) ; pas `window.open`, refusé par une app
  ajoutée à l'écran d'accueil sur iOS. La sélection n'est pas touchée (CA12).
- **« Copier la liste »** : `navigator.clipboard.writeText(list.exportText)` appelé dans le
  toucher même (Safari n'ouvre le presse-papiers que pendant un geste) ; succès → `Toast`
  « Liste copiée » ; échec (refus, contexte non sécurisé : `clipboard` absent hors HTTPS et
  `localhost` / `127.0.0.1`) → `ErrorBanner` dans la barre d'actions, sans repli
  `execCommand`.
- **Pas d'envoi d'un texte périmé** : pendant une écriture, la liste affichée vient du
  correctif optimiste mais `exportText` et `shortcutUrl` de la réponse précédente. Le
  magasin expose `pending` (`lib/selection.ts`, vrai tant qu'une écriture est en cours) et
  les deux boutons sont `disabled` jusqu'à la réponse de Go.
- **`Toast`** (`components/Toast.tsx`) : région `role="status"` toujours présente (un lecteur
  d'écran n'annonce que le texte ajouté à une région qui existe déjà), message
  `{id, text}` (un nouvel `id` relance le minuteur), effacé après `toastDuration` = 2,5 s ;
  fond `--color-text`, texte `--color-bg` (s'inverse en sombre). Posé au-dessus de la barre
  d'actions (`position: absolute` dans `.actions`, fixe sur téléphone, `sticky` sur
  ordinateur).
- **`ShortcutSheet`** (lien « Configurer le Raccourci ») : `Sheet` « Configurer le
  Raccourci » (× « Fermer », Échap), introduction, six étapes numérotées, repli par
  « Copier ». Le nom affiché vient de `shortcutName(shortcutUrl)` (`lib/shortcut.ts`,
  paramètre `name` lu par `URL` / `URLSearchParams` ; repli « Courses zazi »), donc toujours
  celui de `SHORTCUT_NAME`. **Texte à garder aligné** : `shortcutSteps` / `shortcutFallback`
  (`lib/shortcut.ts`) et la section « Raccourci Apple » du `README.md` disent la même chose ;
  modifier les deux ensemble. `frenchSpaces` met des espaces insécables dans « » et avant
  « : » et « ; » (sinon un « » » ou un « : » commence une ligne à 360 px).
- **Tests** : `lib/shortcut.test.ts` (nom lu dans l'URL du golden, avec espaces et accents,
  avec `&` et `+`, absent, vide, URL invalide ; étapes avec le nom ; espaces insécables),
  `pending` dans `lib/selection.test.ts`. Vérifié à la main (390, 360 et 1 280 px, clair et
  sombre) : copie du texte exact de Go (presse-papiers remplacé par un faux dans le panneau
  du navigateur, qui refuse l'accès réel : le message d'erreur s'affiche alors), « Liste
  copiée » puis disparition après 2,5 s, boutons désactivés pendant une écriture puis
  réactivés, feuille ouverte puis fermée par Échap avec le focus rendu au lien, aucune
  violation CSP. **Pas vérifié** : `CA13` sur iPhone (le Raccourci, l'ouverture de
  `shortcuts://`, le collage dans Rappels) : à faire avec le Raccourci créé selon le README.

## Finitions et app installable (T14)

- **Manifeste** (`web/public/manifest.webmanifest`, copié tel quel dans `dist` par Vite) :
  `name` / `short_name` « Menus », `lang` `fr`, `start_url` et `scope` `/`, `display`
  `standalone`, `background_color` et `theme_color` `#ffffff`, icônes 192 et 512 en
  `purpose: "any"` seulement : **pas d'icône « maskable »** (F9, l'app vise l'iPhone),
  contrairement à `habits`. Servi en `application/manifest+json` (`static.go`, depuis T1 :
  l'image distroless n'a pas de `/etc/mime.types`) ; `TestStaticFiles` vérifie
  `200` et le type.
- **Icônes** (`web/public/`) : `apple-touch-icon.png` (180), `icon-192.png`, `icon-512.png`
  et `favicon.svg` (= `menus-icon.svg`), copiés de `docs/menus/menus-design/assets/icon/`
  (les remplacer par copie).
- **`index.html`** : `lang="fr"`, `viewport-fit=cover`, deux `theme-color` (`#FFFFFF` clair,
  `#0E0E0E` sombre, par `media`), `icon`, `manifest`, `apple-touch-icon`,
  `apple-mobile-web-app-capable`, `mobile-web-app-capable`, `apple-mobile-web-app-title`.
  Pas de `apple-mobile-web-app-status-bar-style` (défaut, comme `habits`) : à revoir si la
  barre d'état est mauvaise sur l'iPhone.
- **Revue** (sans nouvelle fonction) : aucun défilement horizontal à 360 px sur aucun écran
  (connexion, Recettes, deux fiches, formulaire en création et modification, Courses,
  Ingrédients) ; tous les boutons d'icône ont un libellé ; focus visible partout (contour
  3 px décalé de 2 px, ou sur la boîte pour la recherche, les cartes et les cases) ; toutes
  les transitions et animations passent par `--duration-*` (0 ms sous
  `prefers-reduced-motion`) ou ont leur bloc `prefers-reduced-motion` ; seule correction : le
  `Toast` utilisait 160 ms en dur. Couleurs en dur : seulement `CropScreen` (exception
  documentée en T10) et l'icône.
- **Écarts au design gardés** : la règle D§3 (44 × 44 px) n'est pas tenue par les maquettes
  elles-mêmes, reproduites telles quelles : puces de filtre (36 px de haut), « × » des
  étiquettes du formulaire (36 × 32), lien « Configurer le Raccourci » (32 px). Les champs de
  recherche et d'étiquettes font 36 à 40 px dans une boîte de 48 px, qui reçoit le toucher.
  Les cases de `CheckRow` et `Switch` sont masquées visuellement : la ligne ou la piste
  reçoit le toucher.
- **Vérifié à la main** (navigateur intégré, 360 et 1 280 px, clair et sombre) : parcours au
  clavier seul connexion → recette → sélection → copie (texte exact de Go, presse-papiers
  remplacé par un faux) ; aucune violation CSP (`securitypolicyviolation`) ; manifeste servi
  et lié. **Pas vérifié** : `CA16` sur un iPhone (ajout à l'écran d'accueil, plein écran,
  barre d'état dans les deux thèmes).
