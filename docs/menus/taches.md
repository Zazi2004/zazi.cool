# Menus — tâches d'implémentation

Ce fichier découpe la v1 de **Menus** (`menus.zazi.cool`, `apps/menus/`) en tâches
d'implémentation. Chaque section se suffit à elle-même : un agent qui n'a que ce fichier,
la spec et le design doit pouvoir réaliser la tâche sans autre contexte.

- **Spec (fait foi pour le comportement)** : [`docs/specs/menus.md`](../specs/menus.md).
  Les références « F », « NF », « CA » et « § » renvoient à elle.
- **Design (fait foi pour la mise en page et les textes)** :
  [`docs/menus/menus-design/DESIGN.md`](menus-design/DESIGN.md), avec
  [`tokens.css`](menus-design/tokens.css) et les maquettes de `menus-design/screens/`.
  Les références « D§ » renvoient à `DESIGN.md`.
- Le §13 de la spec renvoie à ce fichier ; son découpage initial T1–T10 est affiné ici (15 tâches). Les écarts
  et leurs raisons sont dans la « Vue d'ensemble ».

## Règles communes à toutes les tâches

1. **Une tâche = une branche `feat/menus-<sujet>` (nom donné dans chaque section) + une PR
   vers `main`**, titrée en Conventional Commits : `feat(menus): …` (`chore(infra): …` pour
   T2). Commits atomiques, en anglais.
2. **Lire avant de coder** : le `CLAUDE.md` racine, puis `apps/menus/CLAUDE.md` dès qu'il
   existe (créé en T1), la spec et la section de `DESIGN.md` citée.
3. **Tests avec chaque tâche** : règles métier Go en tests table-driven, persistance en tests
   d'intégration contre PostgreSQL (`internal/dbtest`, comme `habits`), logique front pure en
   Vitest. Un CA chiffré de la spec devient un cas de test nommé (`CA8`, `CA10`…).
4. **`make lint` et `make test` verts** dans `apps/menus/` avant la PR ; rapporter le
   résultat fidèlement dans la description de la PR.
5. **Mettre à jour `apps/menus/CLAUDE.md`** à la fin de chaque tâche : une section courte
   par tâche (comme dans `apps/habits/CLAUDE.md`) avec les règles durables, les fichiers clés
   et les choix faits. Documentation en français, code et commentaires en anglais.
6. **Ne pas déployer.** Aucun `kubectl`, aucune migration en production, aucune modification
   de `infra/cluster` ou `infra/data` sans l'accord explicite de Noah. Demander avant
   d'ajouter une dépendance qui n'est pas listée ici.
7. **Le développeur découvre Go** : Go idiomatique et sans astuce ; expliquer les idiomes non
   évidents dans la description de la PR, pas dans les commentaires.
8. **Règles métier en Go uniquement (NF2)** : le front affiche ce que renvoie l'API. Seules
   exceptions prévues par la spec : la conversion de la saisie d'une quantité (`1/2`, `1,5`)
   en nombre, et le filtrage de la grille des recettes (§5).
9. **Format d'échange** : les types TS de `web/src/types.ts` reprennent mot pour mot ceux du
   §7. Tout nouveau type de réponse ajoute son golden file (voir T1, « golden files »).
10. **Un composant n'est créé qu'une fois**, par la tâche indiquée dans le tableau
    « Composants » ci-dessous ; les autres le réutilisent et peuvent l'étendre.

### Composants et écrans : qui les crée

Structure de `DESIGN.md` §2 (`web/src/components/`, `web/src/screens/`, `web/src/lib/`).

| Tâche | Crée |
|-------|------|
| T1 | `styles/tokens.css`, `styles/global.css`, police, `Button`, `IconButton`, `TextField`, `ErrorBanner`, `TabBar` (sans pastille), coquille d'app (`App.tsx`), `LoginScreen`, routeur, client API |
| T4 | `SearchField`, `Switch`, `IngredientsScreen`, `lib/fold.ts` (avancé de T6 pour la recherche) |
| T6 | `lib/aplatColor.ts`, `RecipeImage`, `RecipeCard` (sans bouton +), `Chip`, `RecipesScreen` |
| T7 | `Stepper`, `Sheet`, `Tag`, `IngredientList`, `MacrosBlock`, `RecipeScreen` |
| T8 | `TopBar`, `IngredientRowEditor`, `IngredientSheet`, `StepEditor`, `RecipeFormScreen`, `lib/quantity.ts` |
| T10 | `PhotoField`, `CropScreen` |
| T12 | `CheckRow`, `SelectionBar`, pastille de `TabBar`, bouton +/✓ de `RecipeCard`, bouton de sélection de la fiche, `ShoppingScreen` |
| T13 | `Toast`, `ShortcutSheet` |

---

## Vue d'ensemble

| N° | Titre | Étape | Dépend de | Exigences / CA | Taille |
|----|-------|-------|-----------|----------------|--------|
| T1 | Socle : Go, auth, SPA embarquée, connexion, CI | 1 | — | NF1, NF4, CA14 | L |
| T2 | Infra : manifests, base `menus`, secret SOPS, Flux | 2 | T1 | — | M |
| T3 | Calcul des quantités et clé de comparaison (Go pur) | 2 | T1 | F5, F7 (calcul), CA8, CA10 | M |
| T4 | Schéma des recettes, catalogue d'ingrédients, page Ingrédients | 2 | T1 | F3, CA6 (API) | M |
| T5 | API des recettes | 3 | T3, T4 | F1, F5 (API), CA1, CA2 (API), CA8 (API), CA15 | M |
| T6 | Écran Recettes : grille, recherche, filtres | 4 | T5 | F4, CA7 | M |
| T7 | Fiche recette : portions, suppression | 5 | T6 | F1 (suppr.), F5, CA8 (écran) | M |
| T8 | Formulaire recette (sans photo) | 6 | T7 | F1, F3 (création à la volée), CA1, CA2, CA6 (écran) | L |
| T9 | Photos côté serveur | 4 | T5 | F2, NF3, CA4, CA4b (API), CA5 | M |
| T10 | Photos côté front : choix, recadrage, envoi | 7 | T8, T9 | F2, NF3, NF7, CA4b | L |
| T11 | Sélection et liste de courses côté serveur | 4 | T3, T5 | F6, F7, F8 (texte), NF5, CA3, CA9, CA10, CA11, CA12 (API) | M |
| T12 | Écran Courses et sélection dans l'interface | 7 | T7, T11 | F6, F7, CA3, CA9, CA11, CA12 | L |
| T13 | Export vers Rappels et copie | 8 | T12 | F8, CA13 | S |
| T14 | Finitions : app installable, 360 px, clavier, sombre, bureau | 9 | T10, T13 | F9, NF6, CA16 | M |
| T15 | Déploiement en production | 10 | T2, T14 (donc toutes) | recette §14 | M |

### Ordre d'exécution et parallélisme

```
T1 ─┬─ T2 ───────────────────────────────────────────────────────────┐
    ├─ T3 ─┐                                                         │
    └─ T4 ─┴─ T5 ─┬─ T6 ─ T7 ─ T8 ─┬─ T10 ─┐                         │
                  ├─ T9 ───────────┘       ├─ T14 ─ T15 ◄────────────┘
                  └─ T11 ─(+T7)─ T12 ─ T13 ┘
```

- **Après T1** : T2, T3 et T4 en parallèle (fichiers disjoints ; T3 et T4 touchent tous
  deux `apps/menus/CLAUDE.md`, conflit trivial à résoudre au second merge).
- **Après T5** : trois couloirs en parallèle : le front des recettes (T6 → T7 → T8), les
  photos côté serveur (T9) et la liste de courses côté serveur (T11).
- T10 attend T8 (le formulaire) et T9 ; T12 attend T7 (la fiche) et T11. T10 et T12 peuvent
  tourner en parallèle (T10 touche le formulaire, T12 la grille, la fiche et Courses).
- T14 puis T15 ferment la marche. **L'app n'est déployée qu'une fois la v1 complète.**

### Changements par rapport au T1–T10 de la spec (§13)

- **Le job CI passe dans T1** (et non T2) : chaque PR suivante est ainsi vérifiée par la CI.
  T2 ne garde que l'infra du cluster.
- **Le calcul des quantités (ancien T6) remonte en T3**, juste après le socle : ce sont des
  fonctions pures sans dépendance, dont l'API des recettes (fiche à N portions) et la liste
  de courses ont besoin. Il porte aussi la clé de comparaison sans accents, utilisée partout.
- **L'ancien T3 (recettes et catalogue) est coupé en quatre** : schéma + catalogue +
  page Ingrédients (T4), API des recettes (T5), fiche (T7), formulaire (T8). Il dépassait
  largement une journée.
- **Les photos (ancien T4) sont coupées en deux** : serveur (T9) et front (T10). Le
  recadrage dans le navigateur est à lui seul une tâche délicate.
- **La liste de courses (ancien T7) est coupée en deux** : serveur (T11), puis interface
  (T12). Le texte exporté (`exportText`) est construit par Go en T11 ; l'ancien T8 (export)
  ne garde que les boutons, l'URL du Raccourci et le README (T13).
- **Le bureau (onglets en haut, fiche sur deux colonnes)** est traité dans les tâches des
  écrans concernés (T1 pour les onglets, T7 pour la fiche) et revérifié en T14.

---

## T1 — Socle : Go, auth, SPA embarquée, connexion, CI

**Branche** : `feat/menus-scaffold` · **Taille** : L · **Dépend de** : —

### Objectif
Créer `apps/menus/` sur le modèle de `apps/habits/` : serveur Go (auth par mot de passe,
sessions en base, contrôle `Origin`, CSP, limitation du débit), SPA React + Vite embarquée
dans le binaire, écran de connexion et coquille de navigation à trois onglets. À la fin,
`make up` démarre l'app, on se connecte et on voit trois onglets vides.

### Périmètre
- Inclus : tout le squelette Go et front, la migration des sessions, `/healthz`, `/readyz`,
  `/version`, `POST /api/login`, `POST /api/logout`, `GET /api/session`, les tokens, la
  police, le shell avec la `TabBar` (bas sur téléphone, haut sur ordinateur), l'écran de
  connexion et ses quatre états, Makefile, Compose, Dockerfile, `.env.example`, README,
  `apps/menus/CLAUDE.md`, le job CI, la ligne « Menus » du tableau des projets du `CLAUDE.md`
  racine (statut « Développement »).
- Laissé à d'autres tâches : les manifests Kubernetes (T2), tout le métier (T3+), le
  manifeste PWA et les icônes (T14). Les trois onglets affichent un simple titre en attendant.

### Fichiers et sources
Copier puis adapter (module Go `zazi.cool/menus`, noms `habits` → `menus`) :

| À créer dans `apps/menus/` | Source |
|----------------------------|--------|
| `go.mod`, `go.sum` | `apps/habits/go.mod` (directive `ignore` pour `web/node_modules`, `pgx`, `golang.org/x/crypto`) |
| `cmd/menus/main.go`, `main_test.go` | `apps/habits/cmd/habits/` ; retirer `TZ_NAME`, `EDIT_WINDOW_DAYS` ; ajouter `RATE_LIMIT_WRITES` (défaut 120) et `SHORTCUT_NAME` (défaut `Courses zazi`), lus et validés au démarrage |
| `cmd/hashpw/main.go` | `apps/habits/cmd/hashpw/` |
| `internal/auth/` | `apps/habits/internal/auth/` |
| `internal/ratelimit/` | `apps/habits/internal/ratelimit/` |
| `internal/migrate/`, `internal/dbtest/` | `apps/habits/internal/migrate/`, `internal/dbtest/` |
| `internal/store/store.go`, `sessions.go` (+ tests) | `apps/habits/internal/store/` (sans les fichiers métier) |
| `internal/server/server.go`, `auth.go`, `static.go` (+ tests) | `apps/habits/internal/server/` (sans `habits.go`, `days.go`, `stats.go`) |
| `migrations/001_sessions.sql`, `migrations.go`, `migrations_test.go` | `apps/habits/migrations/` (seulement la migration des sessions) |
| `web/` (`embed.go`, `index.html`, `package.json`, `package-lock.json`, `tsconfig.json`, `vite.config.ts`, `.npmrc`, `.prettierrc.json`, `.prettierignore`) | `apps/habits/web/` ; **sans** `motion`, **avec** `@fontsource/bricolage-grotesque` (NF8) |
| `web/src/api.ts`, `router.ts`, `main.tsx`, `types.ts`, `golden.test.ts` (+ tests) | `apps/habits/web/src/` |
| `web/src/styles/tokens.css` | copie exacte de `docs/menus/menus-design/tokens.css` |
| `Makefile`, `compose.yaml`, `Dockerfile`, `.dockerignore`, `.env.example`, `README.md` | `apps/habits/` |
| `CLAUDE.md` | nouveau, structure de `apps/habits/CLAUDE.md` |

Hors de `apps/menus/` :
- `.github/workflows/ci.yml` : ajouter `menus` à la liste `for app in …`, à `outputs` du job
  `changes`, un job `menus` copié de `habits` (`node: true`) et `menus` dans `needs` du job
  `required`.
- `CLAUDE.md` racine : ligne « Menus | `apps/menus/` | `menus.zazi.cool` | Développement »
  dans le tableau des projets, et `menus/` dans l'arbre du §3.
- En-têtes de copie (NF1, §11 « trois copies ») : l'en-tête de chaque fichier copié
  (`auth`, `ratelimit`, `server/auth.go`) cite sa source et rappelle de reporter les
  correctifs. **Ajouter aussi `apps/menus`** dans l'en-tête de rappel des copies existantes
  (décision du 2026-12-13) : `apps/habits/internal/auth/auth.go`,
  `apps/habits/internal/ratelimit/ratelimit.go`, `apps/home/internal/auth/`,
  `apps/home/internal/ratelimit/` (et `server/auth.go` s'il porte un tel en-tête).
  Commentaires seulement, aucun code modifié dans ces apps.

### Références
Spec §1, §5 « Navigation » et « Connexion », §7 (routes d'auth, format d'erreur), §9, NF1,
NF4, NF8, CA14. DESIGN D§1, D§2 (structure), D§3, D§4 « Connexion » (`connexion-clair`,
`-sombre`, `-erreur`, `-bloque`) et « Bureau » (onglets en haut), D§8 (balises
`theme-color`).

### Points d'attention
- **Port de la base locale : `5438`** (`DB_PORT` et `DATABASE_URL` de `.env.example`, port
  par défaut dans `compose.yaml`). Vérifié libre : 5433 undercover, 5434 pastebin, 5435
  linktree, 5436 home, 5437 habits. Mettre à jour le commentaire de `.env.example`.
- `.env.example` documente toutes les variables du §9 ; le hash bcrypt de dev est celui
  d'un mot de passe de dev (`menus-dev-password`), produit par `make hash-password`, entre
  apostrophes comme dans `habits`.
- **Corps JSON limité à 64 Ko** (contre 16 Ko dans `habits`), **sauf `POST` et
  `PUT /api/recipes` : 256 Ko** (NF4). Rendre la limite paramétrable par route
  (`decodeJSON(w, r, &v, limit)` ou équivalent) dès T1 ; les routes des recettes arrivent en
  T5. Au-delà, `413`.
- **Limitation des écritures** (nouveau par rapport à `habits`) : un second `ratelimit.Limiter`
  (`RATE_LIMIT_WRITES` par IP et par minute) appliqué à toute requête `/api/` non `GET`
  sauf `login` (qui a le sien, `RATE_LIMIT_LOGIN` par heure). Au-delà, `429` au format JSON.
- **CSP** : reprendre `pageCSP` de `apps/habits/internal/server/auth.go` telle quelle
  (`style-src 'self'`, `font-src 'self'`, `img-src 'self' data:`). Aucune balise `<style>`,
  aucun attribut `style` dans `index.html`. Le `style` de React (CSSOM) reste permis.
  `assetsInlineLimit: 0` dans `vite.config.ts` (pas de police en `data:`).
- **Police (NF8)** : dépendance npm **`@fontsource/bricolage-grotesque`** (OFL, validée).
  Importer **seulement** les graisses 500, 700 et 800 en sous-ensemble latin (par exemple
  `@fontsource/bricolage-grotesque/latin-500.css`, `latin-700.css`, `latin-800.css` : vérifier
  les noms exacts dans le paquet), dans `main.tsx` ou `global.css`, pour que Vite émette les
  `woff2` en fichiers. Pas d'import global du paquet (il chargerait toutes les graisses et
  tous les sous-ensembles). Vérifier que `font-display: swap` est bien présent dans les CSS
  du paquet. Aucune requête vers Google ; `font-src 'self'` suffit. Aucun téléchargement
  manuel de fichier de police.
- **Style** : CSS Modules + variables de `tokens.css` (D§2, pas de dépendance). Aucune couleur
  en dur hors `tokens.css` ; thème sombre par `prefers-color-scheme` (déjà dans les tokens).
- **Zones sûres iOS** : `viewport-fit=cover` dans la balise `viewport` ; `TabBar` de 49 px +
  `env(safe-area-inset-bottom)` ; `env(safe-area-inset-top)` en haut de chaque écran.
- **Champs** : `font-size` ≥ 16 px (sinon iOS zoome au focus).
- **Bureau** : au-delà d'environ 1 000 px, les onglets passent en barre du haut, onglet
  actif sur fond `--color-tab-active`, conteneur `max-width: 1240px`. `aria-current="page"`
  sur l'onglet actif.
- **Connexion** : erreur `401` → « Mot de passe incorrect. » (`ErrorBanner` sous le champ) ;
  `429` → « Trop de tentatives. Réessaie dans quelques minutes. » et bouton désactivé.
  Pas de `TabBar` sur cet écran.
- **Routes du front** : `/`, `/recipes/new`, `/recipes/{id}`, `/recipes/{id}/edit`,
  `/shopping`, `/ingredients`, `/login`. Le serveur sert `index.html` pour toute URL hors
  `/api/`, `/healthz`, `/readyz`, `/version` et fichiers du build ; un fichier manquant sous
  `/assets/` donne `404` (comportement de `habits`, `static.go`).
- **Golden files** : reprendre le mécanisme de `habits` (`TestGoldenFiles` écrit les réponses
  réelles dans `web/src/golden/*.json`, `golden.test.ts` les vérifie avec `satisfies` et
  l'égalité des clés ; `npm test` lance `tsc --noEmit` avant Vitest). En T1, un seul golden :
  `session.json` (`GET /api/session`).
- **Pas de service worker** (hors périmètre).

### Critères de fin
- [ ] `make up` démarre la base (healthcheck) puis l'app ; `make dev`, `make test`,
      `make lint`, `make fmt`, `make build`, `make migrate`, `make hash-password` fonctionnent.
- [ ] Tests Go (repris et adaptés de `habits`) : `CA14` en table : sans session, `GET` et
      `POST` sur des routes `/api/` (y compris une route inconnue) → `401` ; `POST` avec un
      `Origin` étranger → `403` ; 11 tentatives de connexion en une heure → la 11ᵉ en `429`.
- [ ] Test : `RATE_LIMIT_WRITES + 1` écritures en une minute → la dernière en `429` ; les
      `GET` ne sont pas comptés.
- [ ] Test : corps JSON de 64 Ko + 1 octet → `413` (la limite de 256 Ko des recettes est
      testée en T5).
- [ ] Le build (`web/dist/assets`) ne contient que les `woff2` latins 500, 700 et 800.
- [ ] En-têtes de rappel de `habits` et `home` mis à jour (diff limité aux commentaires).
- [ ] Test : l'en-tête `Content-Security-Policy` des pages est exactement `pageCSP` ;
      `/healthz` → `200`, `/readyz` → `200` base jointe et `503` sinon, `/version` → SHA.
- [ ] Test de migration sur base vide ; test du routeur front (`router.test.ts`) ; golden
      `session.json` vérifié.
- [ ] Manuel : connexion, erreur, blocage, déconnexion ; console sans violation de CSP ;
      onglets en bas à 390 px et en haut à 1 280 px, dans les deux thèmes.
- [ ] Le job `menus` de la CI passe sur la PR ; `ci / required` vert.
- [ ] `apps/menus/CLAUDE.md` créé (contexte, configuration, commandes, conventions, port
      5438, règles durables de la spec : unicité sans casse ni accents, arrondis, NF2, photos
      4:3, pas de `capture`, police hébergée), `README.md` (démarrage rapide).

---

## T2 — Infra : manifests, base `menus`, secret SOPS, Flux

**Branche** : `chore/infra-menus` · **Taille** : M · **Dépend de** : T1 (noms, port,
variables d'environnement, sondes)

### Objectif
Préparer tout ce qu'il faut pour que le premier déploiement (T15) ne soit qu'une PR de
`newTag` : namespace, Deployment, Service, Ingress `menus.zazi.cool`, Middlewares, secret
chiffré avec des valeurs d'exemple, Kustomization Flux **suspendue**, base `menus` et sa
sauvegarde. Rien n'est déployé.

### Périmètre
- Inclus : `infra/apps/menus/**`, le bloc Flux, les ajouts dans `infra/data` (création de la
  base, sauvegarde) **avec l'accord de Noah**, la section « Première fois pour menus » de
  `infra/README.md`.
- Laissé à T15 : la clé `menus` dans `app-db-passwords.enc.yaml`, le vrai secret, le
  `newTag`, le retrait de `suspend: true`, toute commande contre le cluster.

### Fichiers et sources
Copier `infra/apps/habits/` (même schéma : app suspendue tant qu'il n'y a pas d'image) :
- `infra/apps/menus/base/{namespace,deployment,service,ingress,middleware,kustomization}.yaml`
  (namespace avec l'annotation `kustomize.toolkit.fluxcd.io/prune: disabled`, premier `host`
  de l'Ingress = `menus.zazi.cool`, Middlewares `redirect-https` et `security-headers`) ;
- `infra/apps/menus/overlays/prod/kustomization.yaml` (`newTag: ""`, `secret.enc.yaml` dans
  `resources`), `secret.example.yaml`, `secret.enc.yaml` (valeurs d'exemple chiffrées avec
  `sops encrypt --in-place`, la clé publique est dans `.sops.yaml`) ;
- `infra/flux/clusters/prod/apps.yaml` : bloc `Kustomization` `menus` copié de `habits`,
  avec `suspend: true` ;
- `infra/data/create-databases.sh` : `create_app_db menus "$MENUS_DB_PASSWORD"` ;
  `infra/data/databases-job.yaml` : variable `MENUS_DB_PASSWORD` (clé `menus`, comme
  `HABITS_DB_PASSWORD`) ; `infra/data/backup/cronjob.yaml` : `menus` dans la liste des bases ;
- `infra/README.md` : section « Première fois pour menus » calquée sur celle de `habits`.

Modèle : commit `b941d9b` (« add habits manifests, Flux Kustomization and database »).

### Références
Spec §8, §9, §11 (taille des sauvegardes), NF3, NF9 (mémoire du pod). `CLAUDE.md` racine §2,
§8. `infra/README.md` §5, §6, « Vérifier un déploiement » ; `infra/flux/README.md`
« Migrer une app » ; `.github/scripts/flux-suspended.sh`.

### Points d'attention
- **`infra/data` est de l'infrastructure partagée** : demander l'accord de Noah avant de le
  modifier. La clé `menus` n'existera dans `app-db-passwords.enc.yaml` qu'en T15 : tant
  qu'elle manque, le Job `create-databases` ne démarre pas. Le README doit le dire (comme
  pour `habits`).
- **Ressources (NF9)** : une seule réplique (limitation du débit en mémoire) ; `limits`
  `memory: 192Mi`, comme `home` (une photo de 4 000 × 4 000 décodée occupe environ 64 Mo) ;
  `requests` `cpu: 10m`, `memory: 32Mi` ; `limits` `cpu: 200m`. Copier ces valeurs de
  `infra/apps/home/base/deployment.yaml`.
- `readOnlyRootFilesystem: true` reste possible : l'envoi des photos est lu en flux (T9),
  sans fichier temporaire.
- Variables d'environnement : `BASE_URL=https://menus.zazi.cool`, `TRUST_PROXY=true`,
  `RATE_LIMIT_LOGIN`, `RATE_LIMIT_WRITES`, `SHORTCUT_NAME` en clair dans le Deployment ;
  `DATABASE_URL` et `ADMIN_PASSWORD_HASH` dans le secret.
- Sondes : `livenessProbe` sur `/healthz`, `readinessProbe` sur `/readyz`.
- Un `newTag` vide + `suspend: true` : le job `bump` de la CI ne fera rien (il le signale
  par un avertissement) et `deploy-verify` ignore l'app.

### Critères de fin
- [ ] `kubectl kustomize infra/apps/menus/overlays/prod` produit les objets attendus (sans
      accès au cluster) ; `ci / scan` (Trivy, mauvaises configurations) vert.
- [ ] `.github/scripts/flux-suspended.sh menus` renvoie 0 (suspendue).
- [ ] `secret.enc.yaml` ne contient aucune valeur en clair (`gitleaks` vert).
- [ ] `infra/README.md` décrit pas à pas la première mise en service (clé de base, Job,
      sauvegarde, hash, `sops edit`, PR de déploiement, `verify`).
- [ ] `apps/menus/CLAUDE.md` : section « Déploiement » (namespace, Flux suspendu, ressources).

---

## T3 — Calcul des quantités et clé de comparaison (Go pur)

**Branche** : `feat/menus-quantities` · **Taille** : M · **Dépend de** : T1

### Objectif
Écrire, dans `internal/recipe`, les fonctions pures du §4 : clé de comparaison sans casse
ni accents, unités, mise à l'échelle, regroupement par famille, arrondis et mise en forme.
Elles servent à la fiche (T5) et à la liste de courses (T11). Ni HTTP, ni SQL.

### Périmètre
- Inclus : `Key(string) string`, le type `Unit` et sa table (code, affichage singulier et
  pluriel, famille, facteur), `FormatLine` (une ligne de fiche mise à l'échelle et
  arrondie seule, dans son unité saisie, sans arrondi aux portions de base), `Aggregate` (regroupement de lignes d'un ingrédient sur plusieurs
  recettes, avec portions), la mise en forme française. Un golden `fold.json` pour aligner
  la recherche du front sur la clé Go.
- Laissé à d'autres tâches : la validation d'une recette (T5), la construction de la liste
  de courses et du texte exporté (T11).

### Fichiers et sources
- `apps/menus/internal/recipe/key.go`, `key_test.go`
- `apps/menus/internal/recipe/unit.go`, `quantity.go`, `quantity_test.go`
- `apps/menus/internal/server/golden_test.go` (ou équivalent) : écrit
  `web/src/golden/fold.json` (paires entrée → clé) ; `web/src/golden.test.ts` le charge
  (la fonction TS `fold` qui l'utilisera est créée en T6 ; en T3, seul le fichier est produit).
- Modèle de style : `apps/habits/internal/habit/day.go` et `period.go` (fonctions pures,
  tests en table).

### Références
Spec §4 « Ingrédient (catalogue) », « Ligne d'ingrédient », « Calcul des quantités » (arrondis,
unité affichée, fiche aux portions de base), §12 « Prises au découpage en tâches », CA8,
CA10, D1.

### Points d'attention
- **Clé** : minuscules, accents français retirés par une **table** (à â ä → a, ç → c,
  é è ê ë → e, î ï → i, ô ö → o, ù û ü → u, ÿ → y, et les ligatures œ → oe, æ → ae),
  espaces de début et de fin retirés, espaces multiples réduits à un. Aucune dépendance
  (pas de `golang.org/x/text`), aucune extension PostgreSQL. Gérer les majuscules accentuées
  (É, À, Œ…).
- **Arrondis** (§4 point 3) : travailler en flottants pour la mise à l'échelle, puis
  **passer en entiers le plus tôt possible** pour éviter les erreurs (`1.25` n'est pas exact
  en binaire) :
  - pièce : plafond, avec une marge (`math.Ceil(x - 1e-9)`) pour que `2.0000000001` donne 2 ;
  - masse, volume : **sur la valeur en g ou en ml** ; **< 100 → à 1 près** (12,5 g → 13 g,
    3 g reste 3 g) ; **≥ 100 → à 5 près** (237 g → 235 g, 237,5 g → 240 g) ; jamais 0 pour
    une quantité non nulle (0,3 g → 1 g) ;
  - c. à soupe, c. à café, pincée : au demi **supérieur** (1,2 → 1,5) ;
  - toute valeur **à mi-chemin s'arrondit au-dessus** ; ajouter une petite marge
    (`+ 1e-9`) avant `math.Floor(x + 0.5)` pour que 12,4999999 issu d'un calcul flottant
    donne bien 13.
- **Unité affichée pour la masse et le volume** (§4 point 4) :
  - à partir de 1 000 g ou ml : toujours en kg ou en l, à 0,1 près, **calculé en entiers sur
    la valeur déjà arrondie** (1 250 g → (1250 + 50) / 100 = 13 → « 1,3 kg ») et sans
    décimale inutile (1 000 g → « 1 kg », pas « 1,0 kg ») ;
  - sinon, dans Courses (`Aggregate`) : l'**unité commune** si toutes les lignes
    additionnées de la famille utilisent la même unité (40 cl + 40 cl → « 80 cl »), l'unité
    de base (g, ml) sinon (40 cl + 200 ml → « 600 ml ») ;
  - sur la fiche (`FormatLine`) : l'**unité saisie** de la ligne (40 cl × 1,5 → « 60 cl ») ;
  - l'arrondi se fait toujours en g ou ml, puis la valeur est ré-exprimée dans l'unité
    affichée, avec au plus une décimale (330 ml en cl → « 33 cl » ; 495 ml en cl →
    « 49,5 cl »). Documenter ce choix dans `apps/menus/CLAUDE.md`.
- **Fiche aux portions de base** (§4, dernier paragraphe) : quand les portions affichées
  sont les portions de base, `FormatLine` affiche la quantité **enregistrée telle quelle**,
  sans arrondi, dans l'unité saisie (12 g reste « 12 g », ½ oignon reste « 0,5 pièce »,
  0,4 c. à café reste « 0,4 c. à café »). Le passage en kg ou en l à partir de 1 000
  s'applique quand même, avec la valeur exacte et sans zéro inutile (1 500 g → « 1,5 kg »,
  1 250 g → « 1,25 kg », 1 000 ml → « 1 l », §4). Un test par exemple.
- **Ordre fixe des familles** : masse, volume, pièce, c. à soupe, c. à café, pincée, jointes
  par « + » (`100 g + 2 pièces`).
- **Affichage** : virgule décimale ; pluriel « pièces », « pincées » **à partir de 2**
  (« 1 pièce », « 1,5 pincée », « 2 pincées ») ; « c. à soupe » invariable ; espace normale
  entre nombre et unité. Une ligne sans quantité donne `""`. Un ingrédient dont aucune ligne
  n'a de quantité donne `""`.

### Critères de fin
- [ ] Tests table-driven nommés : `CA8` (curry 4 → 6 portions : 200 g → « 300 g », 1 pièce
      → « 2 pièces », 1 c. à soupe → « 1,5 c. à soupe ») ; CA9 sur le calcul seul (oignon
      1 × 4/4 + 1 × 4/2 → « 3 pièces » ; riz 150 g × 4/2 → « 300 g »).
- [ ] `CA10`, un cas par phrase : 2 pièces + 100 g d'oignon → « 100 g + 2 pièces » ;
      600 g + 700 g → « 1,3 kg » ; 3 g → « 3 g » ; 25 g de beurre (2 portions de base)
      sélectionnés pour 1 portion → « 13 g » ; 40 cl de lait de coco × 1,5 → « 60 cl » ;
      40 cl + 200 ml → « 600 ml ».
- [ ] Cas limites testés : 0,3 g → « 1 g » ; 12,5 g → « 13 g » ; 99,4 g → « 99 g » ;
      99,6 g → « 100 g » ; 237 g → « 235 g » ; 237,5 g → « 240 g » ; 998 g → « 1 kg »
      (arrondi à 1 000, puis passage en kg) ; 1 000 g → « 1 kg » ; 1 049 g ; 1 250 g → « 1,3 kg » ; 1 500 ml → « 1,5 l » ; 40 cl +
      40 cl → « 80 cl » ; c. à café 0,4 × 2 → « 1 » ; pincée 1 → « 1 pincée », 2 →
      « 2 pincées » ; ligne sans quantité ; ingrédient sans aucune quantité ; mélange de
      toutes les familles dans l'ordre fixe.
- [ ] Fiche aux portions de base : 12 g → « 12 g », 0,5 pièce → « 0,5 pièce », 40 cl →
      « 40 cl » (aucun arrondi).
- [ ] `Key` : « Crème brûlée » = « creme brulee », « Œufs » = « oeufs », « Oignon » =
      « oignon », « Lentilles   corail » = « lentilles corail ».
- [ ] `web/src/golden/fold.json` généré par `go test` et commité.
- [ ] `apps/menus/CLAUDE.md` : section « Calcul des quantités » (règles et cas tranchés).

---

## T4 — Schéma des recettes, catalogue d'ingrédients, page Ingrédients

**Branche** : `feat/menus-ingredients` · **Taille** : M · **Dépend de** : T1 (et T3 pour
`recipe.Key` : si T3 n'est pas encore mergée, se baser sur sa branche ou attendre)

### Objectif
Créer le schéma des recettes (sans les photos) et livrer le catalogue d'ingrédients de bout
en bout : API (liste avec `usedBy`, création, renommage, bascule « placard », suppression)
et page Ingrédients.

### Périmètre
- Inclus : migration `002_recipes.sql` (`ingredients`, `tags`, `recipes` sans `photo_id`,
  `recipe_ingredients`, `recipe_tags`), le store et les routes `/api/ingredients`, la page
  `/ingredients` (liste alphabétique avec lettres de section, recherche, interrupteur
  « Placard », renommage en ligne, « Supprimer » pour un ingrédient inutilisé).
- Laissé à d'autres tâches : l'API des recettes (T5), la création d'un ingrédient depuis le
  formulaire (T8, qui réutilise `POST /api/ingredients`), les photos (T9 ajoute `photos` et
  `recipes.photo_id`).

### Fichiers et sources
- `apps/menus/migrations/002_recipes.sql` (+ cas dans `migrations_test.go`)
- `apps/menus/internal/store/ingredients.go`, `ingredients_test.go` ; modèle :
  `apps/habits/internal/store/habits.go` (erreur PostgreSQL `23505` → `ErrNameTaken`)
- `apps/menus/internal/server/ingredients.go`, `ingredients_test.go` ; modèle :
  `apps/habits/internal/server/habits.go` (DTO distincts du domaine, `writeError`)
- `apps/menus/web/src/screens/IngredientsScreen.tsx`, `components/SearchField.tsx`,
  `components/Switch.tsx`, types dans `web/src/types.ts`, goldens `ingredient.json` et
  `ingredient-list.json`

### Références
Spec §4 « Ingrédient (catalogue) », §5 « Ingrédients », §7 (routes `/api/ingredients`), §8
(tables), F3, CA6. DESIGN D§2 (`SearchField`, `Switch`), D§3, D§4 « Ingrédients »
(`ingredients-clair`, `-sombre`, `-renommer`).

### Points d'attention
- **Schéma** (§8) : `name_key` et `title_key` uniques, calculés en Go par `recipe.Key` ;
  `recipes.servings` avec `check` 1–50 ; `recipe_ingredients` : pk (`recipe_id`, `position`),
  `ingredient_id` en `on delete restrict`, `check` sur la liste des unités et « `unit` non
  nul si et seulement si `quantity` non nul » ; `recipe_tags` en cascade des deux côtés.
- **`usedBy`** = nombre de recettes distinctes qui utilisent l'ingrédient, calculé dans la
  même requête que la liste (pas de requête par ingrédient).
- **Conflit de nom** : `POST` → `409 {"error":"ingredient_exists","message":"…","ingredient":{…}}`
  avec l'ingrédient existant (CA6 : le front le sélectionne). `PATCH` vers un nom dont la clé
  appartient à **un autre** ingrédient → `409` ; renommer « oignon » en « Oignon » est permis.
- **Suppression** d'un ingrédient utilisé → `409` (code `ingredient_in_use`) ; la contrainte
  `restrict` est le filet de sécurité, le test explicite se fait avant.
- **Validation** : nom de 1 à 60 caractères (points de code, après normalisation des
  espaces) → `422` sinon.
- **Écran** : tri par clé (sans accents) ; **lettre de section = première lettre de la clé,
  en majuscule, sans accent** (« Échalote » sous « E », « Œufs » sous « O » ; la maquette qui
  montre « É » est dépassée) ; noms affichés **tels qu'enregistrés**, sans changer la casse ; toucher le nom passe la ligne en renommage (champ + ✓ + ×,
  Échap annule, Entrée valide) ; l'interrupteur `Switch` (`role="switch"`) est absent pour un
  ingrédient inutilisé, remplacé par « Supprimer ». Recherche locale par clé (fonction `fold`
  du front : si T6 n'est pas encore là, créer `lib/fold.ts` ici et le signaler dans le tableau
  des composants).
- `PATCH` ne modifie que les champs présents (`name?`, `pantry?`).

### Critères de fin
- [x] Tests store (intégration) : création, doublon « Oignon » / « oignon » →
      `ErrNameTaken` avec l'existant, renommage, `usedBy` (recette insérée directement en
      SQL dans le test), suppression refusée si utilisé.
- [x] Tests serveur en table : `CA6` (API) : `POST` « Oignon » alors qu'« oignon » existe →
      `409` + `ingredient` ; `DELETE` d'un ingrédient utilisé → `409` ; nom vide ou de 61
      caractères → `422` ; sans session → `401`.
- [x] Goldens `ingredient.json`, `ingredient-list.json` vérifiés côté TS.
- [x] Manuel : page Ingrédients conforme aux trois maquettes, clair et sombre, 360 px.
- [x] `apps/menus/CLAUDE.md` : section « Catalogue d'ingrédients ».

---

## T5 — API des recettes

**Branche** : `feat/menus-recipes-api` · **Taille** : M · **Dépend de** : T3, T4

### Objectif
Livrer le CRUD des recettes côté serveur : validation, enregistrement complet en une
transaction (lignes, étapes, étiquettes, macros), lecture avec quantités mises à l'échelle
(`?servings=N`) et cycle de vie des étiquettes.

### Périmètre
- Inclus : `GET /api/recipes`, `GET /api/recipes/{id}?servings=N`, `POST`, `PUT`, `DELETE`,
  la validation du §4, la suppression des étiquettes orphelines, les goldens.
- Laissé à d'autres tâches : les écrans (T6, T7, T8), les photos (`photoId` existe dans les
  types mais n'est accepté qu'à `null` jusqu'à T9), la sélection (T11).

### Fichiers et sources
- `apps/menus/internal/recipe/recipe.go`, `recipe_test.go` : types du domaine, `Input.Validate`
  (erreurs `*ValidationError` en français, modèle `apps/habits/internal/habit/habit.go`)
- `apps/menus/internal/store/recipes.go`, `recipes_test.go`
- `apps/menus/internal/server/recipes.go`, `recipes_test.go`
- `web/src/types.ts` (types du §7), goldens `recipe.json`, `recipe-list.json`

### Références
Spec §4 « Recette », « Ligne d'ingrédient », §7 (routes et types), §8, F1, F5, CA1, CA2,
CA8, CA15.

### Points d'attention
- **Validation** (`422`, code `invalid_recipe`, message français affiché tel quel) : titre
  1–120 caractères ; `servings` entier 1–50 ; 0–60 lignes ; `quantity` `null` ou > 0 ;
  `unit` dans la liste fermée, **`null` si et seulement si** `quantity` est `null` ; note
  ≤ 80 caractères ; `ingredientId` existant (sinon `422`) ; 0–40 étapes de 1–2 000
  caractères ; 0–10 étiquettes de 1–30 caractères, dédoublonnées par clé ; macros `null` ou
  ≥ 0. **Bornes supérieures** (§4) : `quantity` ≤ 100 000 avec 3 décimales au plus ; chaque
  macro ≤ 10 000 avec 1 décimale au plus (vérifier le nombre de décimales sans erreur de
  flottant, par exemple `math.Abs(x*1000 - math.Round(x*1000)) < 1e-6`).
- **Titre pris** (clé identique, autre recette) → `409` (`title_taken`) avec le message du
  design : « Une recette porte déjà ce titre. Choisis-en un autre. ».
- **`PUT` = remplacement complet** dans **une transaction** : mise à jour de `recipes`,
  suppression puis réinsertion des lignes (`position` = index) et des liens d'étiquettes,
  création des étiquettes nouvelles (par clé), puis suppression des étiquettes devenues
  orphelines. Même chose à la création et à la suppression.
- **`GET /api/recipes`** : `RecipeSummary[]` trié par clé de titre, `tags` triés, une seule
  requête (agrégation des étiquettes en SQL), tableau vide `[]` et non `null`.
- **`GET /api/recipes/{id}?servings=N`** : `N` entier 1–50 sinon `422` ; `shownServings` = N
  ou `servings` ; `display` de chaque ligne vient de T3 (`FormatLine`) ; `quantity` reste la
  valeur enregistrée (non mise à l'échelle).
- `steps` en `text[]` ; macros en `numeric` lues en `float64` (ou `*float64` pour `null`).
- `DELETE` : `204` ; la cascade retire la recette de la sélection une fois T11 en place
  (CA3 est testé en T11).
- **Corps de 256 Ko** pour `POST` et `PUT /api/recipes` (NF4 ; 64 Ko ailleurs) : utiliser la
  limite par route préparée en T1.

### Critères de fin
- [x] Test `CA1` (intégration serveur + store) : créer « Curry de lentilles » (4 portions,
      200 g de lentilles corail, 1 pièce d'oignon note « émincé », 1 c. à soupe de curry
      placard), le relire : identique, note comprise ; créer « curry de LENTILLES » → `409`.
- [x] Test `CA2` (API) : ajouter une ligne, permuter deux étapes, retirer une étiquette, relire ;
      l'étiquette retirée n'est plus utilisée → absente de la table `tags` et de
      `GET /api/recipes`.
- [x] Test `CA8` (API) : `GET /api/recipes/{id}?servings=6` → « 300 g », « 2 pièces »,
      « 1,5 c. à soupe » ; `servings` enregistré toujours 4 ; `?servings=0` et `51` → `422`.
- [x] Test NF4 : une recette de 40 étapes de 2 000 caractères (environ 80 Ko) est acceptée ;
      un corps de 256 Ko + 1 octet → `413`.
- [x] Tests de validation en table (une ligne par règle ci-dessus, bornes supérieures et
      nombre de décimales compris) ; `photoId` non nul →
      `422` (jusqu'à T9) ; recette inconnue → `404`.
- [x] `CA15` : goldens `recipe.json` et `recipe-list.json` générés et vérifiés côté TS.
- [x] `apps/menus/CLAUDE.md` : section « Recettes (API) ».

---

## T6 — Écran Recettes : grille, recherche, filtres

**Branche** : `feat/menus-recipes-grid` · **Taille** : M · **Dépend de** : T5

### Objectif
Livrer l'onglet Recettes : grille de cartes (photo ou aplat coloré avec initiale), recherche
par titre sans casse ni accents, puces d'étiquettes en ET, bouton « + » de création, états
vides.

### Périmètre
- Inclus : `RecipesScreen`, `RecipeCard` (sans bouton de sélection), `RecipeImage` (aplat
  seulement tant que T10 n'est pas là ; prévoir la prop `photoId`), `Chip`, `lib/aplatColor.ts`,
  `lib/fold.ts`, états « première utilisation » et « aucun résultat », grille bureau.
- Laissé à d'autres tâches : bouton +/✓ et barre de sélection (T12), photo réelle (T10).

### Fichiers et sources
- `apps/menus/web/src/screens/RecipesScreen.tsx` (+ module CSS)
- `components/RecipeCard.tsx`, `RecipeImage.tsx`, `Chip.tsx`
- `lib/aplatColor.ts` (code donné dans D§2), `lib/fold.ts` (+ `fold.test.ts`), `lib/filter.ts`
  (+ test) pour la combinaison recherche + étiquettes

### Références
Spec §5 « Recettes », F4, CA7. DESIGN D§1 (aplat), D§2 (`Chip`, `RecipeCard`,
`RecipeImage`, `aplatColor`), D§4 « Recettes » (`recettes-clair`, `-sombre`, `-vide`,
`-vide-sombre`, `-aucun`), « Bureau » (`bureau-recettes`).

### Points d'attention
- **Filtrage côté front** (exception prévue au §5) sur la liste complète de
  `GET /api/recipes`. `fold` (TS) doit donner **la même clé que Go** : le test lit
  `web/src/golden/fold.json` (produit par T3) et compare chaque paire.
- Puces : sélection multiple, `aria-pressed`, combinaison en **ET** ; liste des étiquettes =
  union des `tags` des recettes, triée.
- « Aucun résultat » : texte de la maquette (« Aucune recette pour « … » », rappel des
  étiquettes, bouton « Tout effacer »).
- `RecipeImage` sans photo : `role="img"` + `aria-label` « {Titre}, sans photo » ; initiale en
  blanc sur `aplatColor(title)`. La couleur dépend du titre : la poser par une classe ou par
  `style.setProperty` (CSSOM, permis par la CSP), pas par un attribut `style` dans le HTML.
- Grille : 2 colonnes sur téléphone, `repeat(auto-fill, minmax(210px, 1fr))` sur ordinateur.
- Le « + » rouge en haut à droite mène à `/recipes/new` (écran livré en T8 ; d'ici là la
  route affiche le placeholder de T1).

### Critères de fin
- [x] Test `CA7` (Vitest, `filter.test.ts`) : trois recettes « végé » dont une « rapide » →
      les deux puces ne gardent qu'une recette ; « creme » trouve « Crème brûlée ».
- [x] `fold.test.ts` vérifie toutes les paires de `fold.json`.
- [x] Test de `aplatColor` (déterministe, dans la palette).
- [x] Manuel : cinq maquettes reproduites, clair et sombre, 360 px, grille bureau.
- [x] `apps/menus/CLAUDE.md` : section « Écran Recettes ».

---

## T7 — Fiche recette : portions, suppression

**Branche** : `feat/menus-recipe-page` · **Taille** : M · **Dépend de** : T6

### Objectif
Livrer la fiche `/recipes/{id}` : photo ou aplat, titre, étiquettes, sélecteur de portions
qui redemande les quantités au serveur, ingrédients (avec la section « Épices et placard »),
étapes numérotées, macros, « Modifier » et « Supprimer » avec confirmation, mise en page bureau
sur deux colonnes.

### Périmètre
- Inclus : `RecipeScreen`, `Stepper`, `Sheet`, `Tag`, `IngredientList`, `MacrosBlock`.
- Laissé à d'autres tâches : le bouton de sélection fixe à trois états (T12 ; laisser sa
  place dans la mise en page), la photo réelle (T10), le formulaire (T8).

### Fichiers et sources
- `apps/menus/web/src/screens/RecipeScreen.tsx`
- `components/Stepper.tsx`, `Sheet.tsx`, `Tag.tsx`, `IngredientList.tsx`, `MacrosBlock.tsx`
- `Sheet` : partir de `apps/habits/web/src/ui/HabitSheet.tsx` (`<dialog>` natif avec
  `showModal()`, qui piège le focus et ferme avec Échap).

### Références
Spec §5 « Fiche recette », F1 (suppression), F5, CA8. DESIGN D§2 (`Stepper`, `Sheet`,
`Tag`, `IngredientList`, `MacrosBlock`), D§3, D§4 « Fiche recette » (`fiche-clair`,
`fiche-sombre`, `fiche-supprimer`, `-sombre`), « Bureau » (`bureau-fiche`).

### Points d'attention
- **NF2** : le Stepper n'additionne rien ; chaque changement appelle
  `GET /api/recipes/{id}?servings=N` et affiche `display`. **Seule la réponse de la dernière
  demande est appliquée** (comme `today.ts` dans `habits`) : un toucher rapide ne doit pas
  laisser une réponse plus ancienne écraser une plus récente.
- Stepper : bornes 1–50, boutons `disabled` aux bornes, libellés « Retirer une portion » /
  « Ajouter une portion ». La recette enregistrée n'est jamais modifiée.
- **Quantités** : affichées telles que `display` les renvoie. Le serveur applique le §4 :
  aux portions de base, quantité enregistrée sans arrondi (« 12 g », « 0,5 pièce ») ; après
  un changement de portions, arrondi et unité saisie de la ligne (« 60 cl »). Ne rien
  recalculer côté front. Noms affichés tels qu'enregistrés (la maquette les met en
  minuscules : ne pas les transformer).
- Ingrédients `pantry` regroupés sous « Épices et placard » ; quantité en `--color-accent`,
  note en gris. Ligne sans quantité : nom seul.
- `MacrosBlock` masqué si les quatre valeurs sont `null`.
- **Suppression** : `Sheet` « Supprimer « {titre} » ? Cette action est définitive. » ; après
  `204`, retour à `/`. Pas de fenêtre modale centrée.
- **Bureau** : deux colonnes (photo et actions à gauche, contenu à droite) au-delà d'environ
  1 000 px, une colonne en dessous.
- Recette inconnue (`404`) : message et lien vers Recettes.

### Critères de fin
- [x] Test Vitest de la logique « dernière réponse gagnante » (fonction pure extraite).
- [x] Manuel `CA8` (écran) : curry 4 → 6 portions affiche « 300 g », « 2 pièces »,
      « 1,5 c. à soupe » ; recharger la fiche la remet à 4.
- [x] Manuel : suppression avec confirmation ; Échap ferme la feuille ; quatre maquettes
      reproduites ; bureau sur deux colonnes ; 360 px.
- [x] `apps/menus/CLAUDE.md` : section « Fiche recette ».

---

## T8 — Formulaire recette (sans photo)

**Branche** : `feat/menus-recipe-form` · **Taille** : L · **Dépend de** : T7

### Objectif
Livrer la création et la modification d'une recette (`/recipes/new`, `/recipes/{id}/edit`) :
titre, portions, étiquettes avec autocomplétion, lignes d'ingrédients éditées dans une
feuille (quantité, unité, ingrédient avec autocomplétion et création à la volée, note),
étapes, macros repliées, « Enregistrer » fixe, confirmation en quittant.

### Périmètre
- Inclus : `RecipeFormScreen`, `TopBar`, `IngredientRowEditor`, `IngredientSheet`,
  `StepEditor`, `lib/quantity.ts` (saisie → nombre), état du formulaire et détection des
  modifications.
- Laissé à T10 : la zone photo (laisser son emplacement en haut du formulaire, sans contrôle
  actif).

### Fichiers et sources
- `apps/menus/web/src/screens/RecipeFormScreen.tsx`, `lib/recipeForm.ts` (+ test : état,
  conversion vers `RecipeInput`, détection « modifié »)
- `components/TopBar.tsx`, `IngredientRowEditor.tsx`, `IngredientSheet.tsx`, `StepEditor.tsx`
- `lib/quantity.ts` (+ `quantity.test.ts`)
- Réutilise `Sheet`, `Stepper`, `Chip`, `TextField`, `ErrorBanner`, `Button`, `IconButton`.

### Références
Spec §4 (bornes), §5 « Formulaire recette », §7 (`RecipeInput`, `POST /api/ingredients`),
F1, F3, CA1, CA2, CA6. DESIGN D§2, D§3, **D§5 (lignes d'ingrédients)**, D§4 « Formulaire »
(`form-clair`, `form-sombre`, `form-ligne`, `form-ligne-sombre`, `form-titre-manquant`,
`form-titre-pris`, `form-quitter`).

### Points d'attention
- **Quantité** : `inputMode="decimal"`, aide « ex. 1/2 ou 1,5 ». `parseQuantity` accepte
  `1,5`, `1.5`, `1/2`, `1 1/2`, espaces autour ; vide → `null` ; `0`, négatif, `1/0`, texte →
  erreur affichée dans la feuille. C'est la seule conversion faite côté front (§4). Les bornes
  (≤ 100 000, 3 décimales au plus) sont validées par Go (`422`) ; le front peut afficher
  le message de l'API sous le champ, sans dupliquer la règle.
- **Unité** : `role="radiogroup"` 3 × 3 (g, kg, ml, cl, l, pièce, c. à soupe, c. à café,
  pincée), « pièce » par défaut ; envoyée à `null` si la quantité est vide.
- **Ingrédient** : combobox (ARIA 1.2 : `role="combobox"`, `aria-expanded`,
  `aria-activedescendant`, `role="listbox"`) filtrée par `fold` sur `GET /api/ingredients` ;
  dernière option « Créer « {saisie} » » si aucune option n'a exactement la même clé. Créer
  appelle `POST /api/ingredients` ; sur `409`, **sélectionner l'ingrédient renvoyé** (CA6).
  Un ingrédient créé puis abandonné reste au catalogue (« utilisé dans aucune recette »).
- « Ajouter un ingrédient » ajoute une ligne vide et ouvre directement la feuille ; une
  ligne restée sans ingrédient à la fermeture est retirée.
- ↑ / ↓ : le premier ↑ et le dernier ↓ sont `disabled` (pas masqués) ; libellés « Monter la
  ligne 2 », « Supprimer l'étape 3 »… Pas de glisser-déposer.
- **Étiquettes** : puces supprimables ; autocomplétion sur l'union des étiquettes de
  `GET /api/recipes` (la spec n'a pas de route `/api/tags`) ; Entrée crée l'étiquette ;
  10 au plus.
- **Erreurs** : `422` → message dans un `ErrorBanner` sous le champ concerné (`aria-invalid`,
  `aria-describedby`) ; titre vide → « Donne un titre à la recette. » (contrôle local
  immédiat, revalidé par Go) ; `409` → « Une recette porte déjà ce titre. Choisis-en un
  autre. ».
- « Enregistrer » toujours visible (barre fixe + safe area) ; après succès, aller à la fiche.
- **Quitter avec des modifications** (bouton « Annuler » de la `TopBar`) : `Sheet` « Quitter
  sans enregistrer ? Tes modifications seront perdues. », « Continuer à modifier »
  (principal), « Quitter sans enregistrer ». Le bouton retour du navigateur n'est pas
  interceptable de façon fiable : ne gérer que les sorties de l'app (documenter ce choix).
- Macros repliées par défaut (`aria-expanded`), saisie décimale (`inputMode="decimal"`,
  virgule acceptée).
- Tous les champs en `font-size` ≥ 16 px.

### Critères de fin
- [x] `quantity.test.ts` : tous les formats ci-dessus, en table.
- [x] `recipeForm.test.ts` : conversion vers `RecipeInput` (unité `null` sans quantité,
      positions dans l'ordre affiché), détection des modifications, réordonnancement.
- [x] Manuel `CA1` de bout en bout depuis l'écran, puis `CA2` (ajouter une ligne, permuter
      deux étapes, retirer une étiquette) ; `CA6` : taper « oignon » propose « Oignon » ;
      créer « Oignon » alors qu'« oignon » existe sélectionne l'existant.
- [x] Manuel : sept maquettes reproduites, clair et sombre, 360 px, au clavier seul.
- [x] `apps/menus/CLAUDE.md` : section « Formulaire recette ».

---

## T9 — Photos côté serveur

**Branche** : `feat/menus-photos-api` · **Taille** : M · **Dépend de** : T5

### Objectif
Recevoir une photo, la valider, la recadrer en 4:3 si besoin, la ré-encoder en JPEG en deux
tailles sans métadonnées, la stocker en `bytea`, la servir avec un cache long, la rattacher
aux recettes et purger les photos orphelines.

### Périmètre
- Inclus : migration `003_photos.sql` (`photos` + `recipes.photo_id` fk nullable),
  `internal/images` adapté, `POST /api/photos`, `GET /api/photos/{id}?size=card|full`,
  `photoId` accepté dans `RecipeInput`, suppression de l'ancienne photo dans la transaction
  de la recette, purge horaire.
- Laissé à T10 : tout le front (choix, recadrage, envoi, affichage).

### Fichiers et sources
- `apps/menus/internal/images/images.go`, `images_test.go` : copiés de
  `apps/home/internal/images/` (en-tête de copie à mettre à jour), adaptés (voir ci-dessous)
- Lecture en flux du multipart : `apps/linktree/internal/api/admin.go`, `uploadImage`
  (`MultipartReader`, `LimitReader` à limite + 1 octet)
- Purge : boucle de `apps/home/cmd/home/main.go` (`cleanupEvery`, ticker) et requête
  d'orphelines de `apps/home/internal/content/store.go`
- `apps/menus/internal/store/photos.go`, `internal/server/photos.go` (+ tests),
  `cmd/menus/main.go` (purge au démarrage puis toutes les heures, arrêt propre)
- `go.mod` : `golang.org/x/image` (déjà utilisé par `linktree` et `home`, pour `draw`)

### Références
Spec §7 (routes photos, codes d'erreur des photos, paragraphe sur les orphelines), §8
(`photos`), NF3, NF9, CA4, CA4b, CA5.

### Points d'attention
- **Limites** : 10 Mo (`MaxBytesReader` à 10 Mo + marge pour l'enveloppe multipart, lecture
  à 10 Mo + 1 octet) → `413` au-delà ; `DecodeConfig` **avant** le décodage complet ; côté
  > **4 000 px** → `422` (`MaxInputSide = 4000`, comme `home`). Codes du §7 : format non
  accepté (GIF, WebP…) → **`415`** (CA4 ; `home` renvoie une erreur de validation, à
  changer) ; fichier illisible → `422` ; `size` inconnu dans `GET /api/photos/{id}` → `422`.
- **Pas de `ParseMultipartForm`** : il écrit les gros fichiers sur disque, or le système de
  fichiers du conteneur est en lecture seule.
- **Traitement** : si le rapport largeur/hauteur s'écarte de 4/3 de plus de 1 %, recadrer au
  centre en 4:3 ; réduire à 1 600 × 1 200 au plus (`full`) ; `card` = carré central de
  l'image 4:3 (côté = hauteur), réduit à 480 × 480. **Toujours du JPEG qualité 85**, même
  pour un PNG (aplatir la transparence sur du blanc) : `home` garde le PNG transparent, pas
  ici. Le ré-encodage retire EXIF et GPS.
- **Mémoire (NF9)** : le pod est limité à 192 Mi ; décoder une image de 4 000 × 4 000
  occupe environ 64 Mo. Traiter **une photo à la fois** (sémaphore d'une place dans le
  handler) pour que deux envois simultanés ne dépassent pas la limite.
- **Rattachement** : `photoId` d'un `RecipeInput` doit exister (sinon `422`). Remplacer ou
  retirer la photo d'une recette, ou supprimer la recette, supprime l'ancienne ligne de
  `photos` **dans la même transaction** que l'écriture de la recette. Une même photo ne peut
  pas être rattachée à deux recettes (`422`, ou contrainte `unique` sur `recipes.photo_id`).
- **Purge** : photos non référencées par aucune recette et créées il y a plus de 24 h ;
  au démarrage puis toutes les heures ; l'horloge est injectée pour les tests.
- **Service** : `image/jpeg`, `Cache-Control: private, max-age=31536000, immutable` ; `size`
  absent ou inconnu → `422` (§7) ; photo inconnue → `404`. Route
  sous session (`401` sinon).
- La réponse `201 {id}` ajoute un golden `photo.json`.
- La limitation des écritures (T1) s'applique aussi aux envois de photos.

### Critères de fin
- [x] Test `CA4` : JPEG 4 000 × 3 000 généré dans le test avec un bloc EXIF contenant une
      position GPS → `full` fait 1 600 px de large, `card` 480 × 480, aucun des deux ne
      contient de segment APP1/`Exif` ; fichier de 11 Mo → `413` ; GIF → `415`.
- [x] Test `CA4b` (API) : image 1 000 × 1 000 → `full` en 1 000 × 750 recadrée au centre
      (vérifier un pixel témoin du haut retiré) ; 1 600 × 1 190 (dans la tolérance) n'est
      pas recadrée.
- [x] Test `CA5` : remplacer la photo d'une recette supprime l'ancienne ligne de `photos` ;
      retirer la photo et supprimer la recette aussi ; une photo orpheline de 25 h est
      purgée, une de 23 h et une rattachée sont gardées.
- [x] Tests : PNG transparent → JPEG ; côté de 4 001 px → `422` ; fichier illisible → `422` ;
      `size=foo` → `422` ; en-tête `Cache-Control`.
- [x] `apps/menus/CLAUDE.md` : section « Photos ».

---

## T10 — Photos côté front : choix, recadrage, envoi

**Branche** : `feat/menus-photos-ui` · **Taille** : L · **Dépend de** : T8, T9

### Objectif
Permettre d'ajouter, remplacer et retirer la photo d'une recette depuis le formulaire, avec
un écran de recadrage 4:3 plein écran (`react-easy-crop`), une réduction à 1 600 × 1 200 dans
le navigateur, un envoi avec barre de progression, puis afficher les photos sur les cartes et
la fiche.

### Périmètre
- Inclus : `PhotoField` (zone vide, aperçu avec « Remplacer » et « Retirer », envoi en
  cours avec progression, erreur), `CropScreen` (D§5 bis), `lib/cropImage.ts`, affichage
  réel dans `RecipeImage` (`card` dans la grille, `full` sur la fiche), ajout de la
  dépendance `react-easy-crop` (validée par NF7).
- Laissé : rien d'autre ; le serveur est fait en T9.

### Fichiers et sources
- `apps/menus/web/src/components/PhotoField.tsx`, `CropScreen.tsx`, `lib/cropImage.ts`
  (+ test de la partie pure : calcul des dimensions de sortie), `lib/upload.ts`
- `web/package.json` / `package-lock.json` : `react-easy-crop` (installation par `npm ci`
  en CI ; versionner le lock)
- Mise à jour de `RecipeImage.tsx`, `RecipeFormScreen.tsx`

### Références
Spec §4 « photo », §5 « Formulaire recette » (photo), NF3, NF7, F2, CA4b, CA5. DESIGN D§3
(attribut `capture`), **D§5 bis (recadrage)**, D§4 « Formulaire » (états de la zone photo).

### Points d'attention
- **`<input type="file" accept="image/*">` sans `capture`** : iOS propose alors
  photothèque, appareil photo et fichiers. Aide sous la zone : « Appareil photo ou
  photothèque » (et non le texte des maquettes).
- **`react-easy-crop` et la CSP** : la bibliothèque injecte par défaut une balise `<style>`,
  bloquée par `style-src 'self'`. Passer `disableAutomaticStylesInjection` et importer sa
  feuille (`react-easy-crop/react-easy-crop.css`) dans le module CSS, pour qu'elle soit
  émise en fichier par Vite. Ses `transform` passent par le `style` de React (CSSOM), ce qui
  est permis. Vérifier la console : aucune violation.
- **Orientation EXIF** : charger l'image par `createImageBitmap(file, { imageOrientation:
  "from-image" })` ou un `<img>` (orientation appliquée par défaut par Safari et Chrome
  récents), jamais en lisant les octets. Une photo portrait d'iPhone doit apparaître droite
  dans le recadrage (CA4b).
- **Mémoire iOS** : Safari limite la surface d'un `<canvas>` (environ 16 millions de pixels).
  Ne jamais dessiner l'image entière en taille réelle : dessiner **directement la zone
  recadrée** (`croppedAreaPixels`) dans un canvas de sortie de 1 600 × 1 200 au plus, puis
  `canvas.toBlob(…, "image/jpeg", 0.9)`. Les photos HEIC sont décodées par Safari, la sortie
  est toujours du JPEG.
- **Cadre** : 4:3 fixe, largeur de l'écran moins `--space-4` de chaque côté, bordure blanche
  `--border-width`, extérieur en `--color-scrim`, fond `#000` dans les deux thèmes ; zoom
  minimal = l'image couvre le cadre ; curseur `<input type="range">` libellé « Zoom » ;
  « Annuler » (secondaire) et « Valider » (principal) dans une barre fixe avec
  `env(safe-area-inset-bottom)` ; Échap annule ; `role="dialog"`, `aria-modal`, titre
  accessible « Recadrer la photo » ; pas de `TabBar`.
- **Arrondis** : `croppedAreaPixels` peut donner 1 599 × 1 200 ; le serveur tolère 1 %
  (T9). Calculer la taille de sortie à partir du ratio exact 4:3.
- **Progression** : `fetch` ne remonte pas la progression d'un envoi ; utiliser
  `XMLHttpRequest` (`upload.onprogress`) dans `lib/upload.ts`, avec le même traitement des
  erreurs que `api.ts` (`413`, `415`, `422`, `401`).
- « Valider » ferme le recadrage et lance l'envoi ; le `photoId` reçu n'est enregistré qu'avec
  la recette (« Enregistrer ») ; une photo envoyée puis abandonnée est purgée par le serveur
  au bout de 24 h. « Remplacer » relance choix + recadrage ; « Retirer » met `photoId` à
  `null`. L'enregistrement est désactivé pendant un envoi.
- `prefers-reduced-motion` respecté par l'écran de recadrage.

### Critères de fin
- [x] Test Vitest des calculs purs (dimensions de sortie pour des zones 4:3 de toutes
      tailles, jamais plus de 1 600 × 1 200, ratio respecté à 1 % près).
- [x] Manuel `CA4b` **sur un iPhone** (ou simulateur iOS) : photo portrait → recadrage dans le
      bon sens ; après validation, la fiche affiche exactement la zone cadrée et la carte
      son centre en carré. *(Vérifié dans Safari du simulateur iOS — iPhone 18 Pro — avec
      une photo à orientation EXIF 6 choisie dans la photothèque, et dans Chrome ; reste à
      refaire sur un vrai iPhone avec une photo de l'appareil photo.)*
- [x] Manuel : ajout, remplacement, retrait, abandon du formulaire après envoi ; barre de
      progression visible ; recadrage au clavier (curseur, Échap) ; aucune violation de CSP.
- [x] `apps/menus/CLAUDE.md` : section « Photos (front) » (CSP de `react-easy-crop`,
      orientation, canvas).

---

## T11 — Sélection et liste de courses côté serveur

**Branche** : `feat/menus-shopping-api` · **Taille** : M · **Dépend de** : T3, T5

### Objectif
Enregistrer la sélection unique côté serveur (recettes et portions, choix sur les articles,
articles libres) et calculer la `ShoppingList` du §7 : additions et arrondis (T3), sections
« À acheter » et « À vérifier dans le placard », articles cochés ou non, et texte exporté.

### Périmètre
- Inclus : migration `004_selection.sql`, store, `internal/recipe/shopping.go` (construction
  pure de la liste, de `exportText` et de `shortcutUrl`), toutes les routes `/api/shopping`,
  golden `shopping-list.json`, mesure de NF5.
- Laissé à d'autres tâches : l'interface (T12), les boutons d'envoi et la `Sheet` du
  Raccourci (T13).

### Fichiers et sources
- `apps/menus/migrations/004_selection.sql`
- `apps/menus/internal/recipe/shopping.go`, `shopping_test.go`
- `apps/menus/internal/store/shopping.go`, `shopping_test.go`
- `apps/menus/internal/server/shopping.go`, `shopping_test.go`
- Modèle pour compter les requêtes : le traceur pgx des tests de
  `apps/habits/internal/store/stats_test.go`.

### Références
Spec §4 « Sélection », « Texte exporté », §7 (routes et types `ShoppingItem`,
`ShoppingList`), §8 (`selection_*`), F6, F7, F8, NF5, CA3, CA9, CA10, CA11, CA12.

### Points d'attention
- **Tables** : `selection_recipes` (`recipe_id` pk, fk `on delete cascade` → CA3),
  `servings` 1–50 (`check`) ; `selection_choices` (`ingredient_id` pk, cascade) ;
  `selection_extras` (label 1–80 caractères, 50 au plus → `422`).
- **Choix** : défaut = coché pour un ingrédient normal, décoché pour un « placard ». `PUT
  /api/shopping/items/{ingredientId}` enregistre le choix s'il **diffère** du défaut et
  **supprime** la ligne s'il redevient égal. Un ingrédient absent de la liste courante →
  `404`.
- `PUT /api/shopping/recipes/{recipeId}` `{servings}` ajoute ou met à jour (upsert) ;
  `servings` absent → portions de base de la recette (§4 « par défaut ») ; recette inconnue
  → `404`.
- `DELETE /api/shopping` vide les trois tables (« Nouvelle liste ») ; un envoi vers Rappels
  ne vide rien.
- **Calcul** : lignes de toutes les recettes sélectionnées en **une requête** (avec portions
  de base, portions choisies, ingrédient, `pantry`), puis fonction pure : mise à l'échelle,
  `Aggregate` (T3), répartition `toBuy` / `pantry`, tri par clé. Les notes ne sont pas
  reprises. Toute route d'écriture répond par la liste recalculée.
- **`exportText`** : une ligne par article **coché**, ingrédients des deux sections fusionnés
  et triés par clé, puis articles libres dans l'ordre de saisie, tels quels ; format
  `Nom — display` (tiret cadratin entouré d'espaces) ou `Nom` sans quantité ; lignes
  séparées par `\n`, sans ligne vide finale.
- **`shortcutUrl`** (§5 « Courses », §7) : construite par Go à partir de `SHORTCUT_NAME`
  (passé à la configuration du serveur, déjà lu en T1) et de `exportText` :
  `shortcuts://run-shortcut?name=<nom>&input=text&text=<exportText>`. Espaces en `%20`,
  pas en `+` (Raccourcis ne décode pas le `+`) ; `\n` → `%0A`, `—` et accents en UTF-8.
  Fait en T11 avec `url.QueryEscape` puis `+` → `%20` : `url.PathEscape`, prévu au départ,
  laisse `&`, `=` et `+` tels quels et un article « Sel & poivre » couperait le texte.
- **NF5** : < 200 ms côté serveur pour 10 recettes ; viser un nombre fixe de requêtes
  (indépendant du nombre de recettes), vérifié par le traceur.
- Tableaux vides en `[]`, jamais `null`.

### Critères de fin
- [x] Test `CA9` (pur + intégration) : curry pour 4 + riz cantonais (2 portions de base,
      150 g de riz, 1 oignon, sel sans quantité) pour 4 → `toBuy` : `Lentilles corail —
      200 g`, `Oignon — 3 pièces`, `Riz — 300 g` ; `pantry` (décochés) : `Curry — 1 c. à
      soupe`, `Sel`.
- [x] Test `CA10` via la liste (2 oignons + 100 g d'oignon ; 600 g + 700 g de farine ;
      3 g de levure).
- [x] Test `CA11` : décocher « Riz », cocher « Sel », ajouter « Papier toilette » →
      `exportText` = ingrédients cochés en ordre alphabétique puis `Papier toilette`, sans
      `Riz`.
- [x] Test `CA3` : supprimer une recette sélectionnée la retire de la liste.
- [x] Test `CA12` (API) : la sélection relue par un second client (autre session) est
      identique ; elle survit à tout sauf `DELETE /api/shopping`, qui la vide.
- [x] Test NF5 : 10 recettes de 15 lignes, `PUT` puis mesure < 200 ms et nombre de requêtes
      constant.
- [x] Tests de validation (portions 0 et 51, label vide ou de 81 caractères, 51ᵉ article
      libre) ; golden `shopping-list.json` (avec `shortcutUrl`).
- [x] Test de `shortcutUrl` : nom « Courses zazi » → `name=Courses%20zazi` ; texte avec
      accents, `—` et plusieurs lignes correctement encodé ; une liste de 60 articles donne
      une URL de quelques Ko au plus (§11).
- [x] `apps/menus/CLAUDE.md` : section « Sélection et courses (API, T11) ».

---

## T12 — Écran Courses et sélection dans l'interface

**Branche** : `feat/menus-shopping-ui` · **Taille** : L · **Dépend de** : T7, T11

### Objectif
Brancher la sélection partout dans l'interface : bouton +/✓ des cartes, barre « N recettes ·
Liste de courses → », pastille de l'onglet Courses, bouton à trois états de la fiche, et
page Courses (recettes choisies avec portions, deux sections à cocher, articles libres,
« Nouvelle liste »).

### Périmètre
- Inclus : `ShoppingScreen`, `CheckRow`, `SelectionBar`, pastille de `TabBar`, bouton de
  `RecipeCard`, bouton de sélection de `RecipeScreen`, état partagé de la sélection
  (chargé par `GET /api/shopping` au démarrage et remplacé par chaque réponse), états vides,
  « rien de coché » (boutons désactivés et message).
- Laissé à T13 : le comportement de « Envoyer vers Rappels », « Copier la liste » et
  « Configurer le Raccourci » (qui ouvre une `Sheet`) ; ici, les boutons sont placés,
  désactivés quand rien n'est coché,
  sans action).

### Fichiers et sources
- `apps/menus/web/src/screens/ShoppingScreen.tsx`
- `components/CheckRow.tsx`, `SelectionBar.tsx`, mises à jour de `TabBar.tsx`,
  `RecipeCard.tsx`, `screens/RecipeScreen.tsx`, `screens/RecipesScreen.tsx`
- `lib/selection.ts` (+ test) : état de la sélection, choix du libellé du bouton de la fiche
- Modèle de mise à jour optimiste et de restauration en cas d'erreur :
  `apps/habits/web/src/today.ts`

### Références
Spec §4 « Sélection », §5 « Recettes » (bouton +, barre), « Fiche recette » (trois états),
« Courses », F6, F7, CA3, CA9, CA11, CA12. DESIGN D§2 (`CheckRow`, `SelectionBar`,
`TabBar`, `RecipeCard`), D§3 (libellés), D§4 « Recettes », « Fiche recette » (trois états,
deux sans maquette), « Courses » (`courses-clair`, `-sombre`, `-rien`, `-nouvelle`, `-vide`,
`-vide-sombre`).

### Points d'attention
- **Bouton de la fiche** (fixe au-dessus de la `TabBar`) : « Ajouter à la liste · N
  portions » (principal) si absente ; « Dans la liste · N portions ✓ » (secondaire,
  `aria-pressed="true"`, un toucher la retire) si présente avec les portions affichées ;
  « Mettre à jour · N portions » (principal) si présente avec d'autres portions (un toucher
  enregistre). Choix du libellé = fonction pure testée.
- **Carte** : « + » / « ✓ » en haut à droite, `aria-pressed`, libellés « Ajouter « {titre} »
  à la liste de courses » / « Retirer « {titre} » de la liste de courses ». L'ajout depuis la
  carte utilise les portions de base (route sans `servings` ou avec `servings` = base).
- **Sections** : « À acheter » (cochés par défaut), « À vérifier dans le placard » (texte
  « Coche ce qu'il faut racheter. », décochés par défaut) ; `CheckRow` = toute la ligne
  cliquable, 52 px au moins, vraie case à cocher masquée visuellement. Afficher
  `Nom — display` tel que renvoyé, sans recalcul.
- **Portions des recettes choisies** : `Stepper` 1–50 ; **dernière réponse gagnante** comme
  sur la fiche (plusieurs touchers rapides).
- « Nouvelle liste » (lien discret en haut) → `Sheet` de confirmation puis
  `DELETE /api/shopping`.
- Rien de coché : les deux boutons d'envoi sont `disabled` et le message « Coche au moins un
  article pour envoyer la liste. » est affiché.
- `SelectionBar` fixée au-dessus de la `TabBar` (ombre `--shadow-hard`), visible dès que la
  sélection n'est pas vide ; la pastille de l'onglet Courses montre le nombre de recettes.
- Sélection partagée entre appareils (CA12) : recharger la liste à l'ouverture de l'onglet
  Courses et au retour de l'app au premier plan (`visibilitychange`).

### Critères de fin
- [x] Tests Vitest : libellé du bouton de la fiche (trois états) ; application des réponses
      (dernière gagnante, restauration en cas d'erreur).
- [x] Manuel `CA9` et `CA11` depuis l'écran ; `CA3` (supprimer une recette sélectionnée la
      retire de Courses et de la pastille) ; `CA12` (ordinateur puis téléphone).
- [x] Manuel : six maquettes Courses, états de la fiche, barre et pastille, clair et sombre,
      360 px, clavier.
- [x] `apps/menus/CLAUDE.md` : section « Sélection et Courses (écran) ».

---

## T13 — Export vers Rappels et copie

**Branche** : `feat/menus-export` · **Taille** : S · **Dépend de** : T12

### Objectif
Rendre la liste utilisable dans Rappels : « Envoyer vers Rappels » ouvre le Raccourci Apple
avec le texte exporté, « Copier la liste » le copie avec un toast « Liste copiée », et le
README explique pas à pas comment créer le Raccourci « Courses zazi ».

### Périmètre
- Inclus : actions des deux boutons, `Toast`, `Sheet` « Configurer le Raccourci » qui reprend
  les étapes du README, section « Raccourci Apple » du `README.md` de l'app.
- Laissé : `exportText` et `shortcutUrl` sont déjà construits par Go (T11) ; le front ne
  fabrique aucune URL.

### Fichiers et sources
- `apps/menus/web/src/components/Toast.tsx`, `components/ShortcutSheet.tsx` (réutilise
  `Sheet`), mise à jour de `screens/ShoppingScreen.tsx`
- `apps/menus/README.md`

### Références
Spec §5 « Courses » (actions), « Raccourci Apple », §7 (`shortcutUrl`), §9
(`SHORTCUT_NAME`), §11 (longueur d'URL), F8, CA13. DESIGN D§2 (`Toast`), D§4 « Courses » (`courses-copiee`).

### Points d'attention
- « Envoyer vers Rappels » ouvre `ShoppingList.shortcutUrl` **telle quelle** (NF2), par
  `window.location.href` (pas `window.open`, bloqué en mode autonome iOS).
- Copie : `navigator.clipboard.writeText` (contexte sécurisé : HTTPS ou `localhost`) ; en
  cas d'échec, message d'erreur (pas de repli par `document.execCommand`). `Toast`
  `role="status"`, disparaît après environ 2,5 s.
- La sélection reste intacte après l'envoi (CA12).
- README : créer le Raccourci « Courses zazi » (entrée : texte ; « Séparer le texte » par
  nouvelles lignes ; « Répéter avec chaque élément » → « Ajouter un rappel » dans la liste
  « Courses »), le cas d'une liste Rappels qui n'est pas de type « Courses » (§11), et le
  repli « Copier » puis coller dans Rappels.
- **`Sheet` « Configurer le Raccourci »** (§5 « Raccourci Apple ») : mêmes étapes que le
  README, en texte statique dans l'app (le dépôt est privé : pas de lien vers GitHub). Le
  nom du Raccourci affiché doit être celui de `SHORTCUT_NAME` : le lire dans `shortcutUrl`
  (paramètre `name`, avec `URL`/`URLSearchParams`) plutôt que de l'écrire en dur. Garder le
  texte de la `Sheet` et celui du README alignés (le dire dans `apps/menus/CLAUDE.md`).

### Critères de fin
- [ ] Test Vitest : extraction du nom du Raccourci depuis `shortcutUrl` (nom avec espaces
      et accents).
- [ ] Manuel : la `Sheet` s'ouvre, se ferme par Échap, et reprend les étapes du README.
- [ ] Manuel `CA13` sur iPhone avec le Raccourci installé selon le README : un rappel par
      article coché ; « Copier » puis coller dans Rappels donne le même résultat.
- [ ] `apps/menus/CLAUDE.md` : section « Export ».

---

## T14 — Finitions : app installable, 360 px, clavier, sombre, bureau

**Branche** : `feat/menus-polish` · **Taille** : M · **Dépend de** : T10, T13

### Objectif
Rendre l'app installable sur l'écran d'accueil (manifeste, icônes, métadonnées) et faire une
passe complète d'accessibilité et de mise en page sur tous les écrans : 360 px, clavier,
thème sombre, mouvement réduit, bureau, CSP.

### Périmètre
- Inclus : `web/public/manifest.webmanifest`, icônes, balises `<head>`, type MIME du
  manifeste, corrections trouvées pendant la revue (sans nouvelle fonction).
- Laissé : toute nouvelle fonction ; les écarts de comportement trouvés sont signalés à
  Noah, pas corrigés en douce.

### Fichiers et sources
- `apps/menus/web/public/manifest.webmanifest` (modèle `apps/habits/web/public/`),
  `apple-touch-icon.png`, `icon-192.png`, `icon-512.png`, `favicon.svg` copiés de
  `docs/menus/menus-design/assets/icon/` (`menus-icon.svg` comme favicon)
- `apps/menus/web/index.html` : `apple-touch-icon`, deux balises
  `<meta name="theme-color" media="(prefers-color-scheme: …)">` (`#FFFFFF` / `#0E0E0E`),
  `apple-mobile-web-app-capable`, `lang="fr"`
- `apps/menus/internal/server/static.go` : type `application/manifest+json` (l'image
  distroless n'a pas de `/etc/mime.types`, comme `habits`)

### Références
Spec §3 (app installable), F9, NF6, CA16. DESIGN D§1 (mouvement), D§3 (règles
d'accessibilité), D§4 « 360 px » (`r360-*`) et « Bureau », D§8 (manifeste).

### Points d'attention
- Manifeste : `display: "standalone"`, `lang: "fr"`, `name` « Menus », `start_url` `/`,
  icônes 192 et 512 déclarées avec `purpose: "any"` seulement : **pas d'icône
  « maskable »** (F9 ; l'app vise l'iPhone), contrairement à `habits`.
- **360 px** : aucun défilement horizontal sur aucun écran (comparer à `r360-recettes`,
  `r360-fiche`, `r360-form`, `r360-courses`).
- **Clavier** : tout est atteignable et utilisable ; `focus-visible` de 3 px décalé de 2 px ;
  feuilles fermées par Échap avec retour du focus sur le bouton d'origine.
- Libellés de tous les boutons d'icône (−, +, ↑, ↓, ×, ✓) conformes à D§3.
- Zones tactiles ≥ 44 × 44 px ; lignes de 52 à 60 px.
- `prefers-reduced-motion` coupe les transitions (`--duration-*` des tokens) et les animations
  de feuille.
- Revue dans les deux thèmes ; aucune couleur en dur hors `tokens.css`.

### Critères de fin
- [ ] Test serveur : `GET /manifest.webmanifest` → `200` et `Content-Type:
      application/manifest+json`.
- [ ] Manuel `CA16` : ajout à l'écran d'accueil d'un iPhone, ouverture en plein écran, barre
      d'état correcte dans les deux thèmes ; toutes les pages utilisables à 360 px ;
      console sans violation de CSP sur chaque écran.
- [ ] Manuel : parcours complet au clavier seul (connexion → recette → sélection → copie).
- [ ] Liste des écarts au design restants (s'il y en a) dans la description de la PR.
- [ ] `apps/menus/CLAUDE.md` : section « Finitions et app installable ».

---

## T15 — Déploiement en production

**Branche** : `chore/infra-deploy-menus` (PR `chore(infra): deploy menus <sha7>`) ·
**Taille** : M · **Dépend de** : T2 et T14 (donc toutes les tâches)

### Objectif
Mettre la v1 en production sur `menus.zazi.cool` selon le schéma « première fois » des apps
suspendues (`habits`, `home`), vérifier de l'extérieur, dérouler la recette du §14 et ajouter
l'app au monitoring d'uptime.

### Périmètre
- Inclus : préparation de la PR de déploiement (`newTag` = SHA de l'image publiée par la CI
  de `main`, retrait de `suspend: true` dans `infra/flux/clusters/prod/apps.yaml`), liste des
  commandes à lancer par Noah, suivi de `deploy-verify`, recette, mise à jour des docs.
- Exclu pour l'agent : toute commande contre le cluster, `sops edit`, l'ajout de la clé de
  base, le merge (faits par Noah).

### Fichiers et sources
- `infra/apps/menus/overlays/prod/kustomization.yaml` (`newTag`)
- `infra/flux/clusters/prod/apps.yaml` (retrait de `suspend: true` du bloc `menus`)
- `CLAUDE.md` racine : tableau des projets, statut « Production (AAAA-MM-JJ) » ; arbre du §3
  et schéma du §2 (namespace `menus`)
- `apps/menus/CLAUDE.md` : statut « Production »
- `docs/specs/menus.md` §14 : cases cochées après la recette
- Procédure : `infra/README.md` « Première fois pour menus » (écrite en T2),
  `docs/workflow/cycle-de-vie.md` « Déploiement » (étape 3, gabarit), workflows
  `.github/workflows/deploy-verify.yml` et `verify.yml`

### Références
Spec §13, §14. `CLAUDE.md` racine §8 et §10. `docs/workflow/cycle-de-vie.md`.

### Points d'attention
- **Ordre (Noah)** : 1) clé `menus` dans `infra/data/secrets/app-db-passwords.enc.yaml`
  (`sops edit`) ; 2) appliquer les secrets et `infra/data`, attendre le Job
  `create-databases`, puis `kubectl apply -k infra/data/backup` ; 3) `make -C apps/menus
  hash-password` ; 4) `sops edit infra/apps/menus/overlays/prod/secret.enc.yaml` (même mot
  de passe dans `DATABASE_URL`, hash de l'étape 3) ; 5) merger la PR (newTag + retrait de
  `suspend`) ; Flux déploie ; 6) `deploy-verify` lance `verify`.
- Le SHA de `newTag` doit être celui d'une image **publiée** (`ghcr.io/zazi2004/menus:<sha7>`,
  job « Build and push image » de `main` vert), entre guillemets.
- Si `verify` est rouge : `git revert` de la PR (Flux réapplique l'état suspendu), constat
  écrit, tâche `fix/menus-…`.
- **Uptime (non bloquant)** : le service n'est pas encore choisi (`CLAUDE.md` racine,
  décisions ouvertes). Noter « ajouter `https://menus.zazi.cool/healthz` au service
  d'uptime » comme reste à faire, dans la PR et dans `apps/menus/CLAUDE.md` ; ce manque
  n'empêche pas de clore le déploiement.
- Surveiller la taille du `pg_dump` de `menus` après quelques photos (§11).

### Critères de fin
- [ ] Run `deploy-verify` vert pour le SHA : `/version` = SHA, `/healthz` et `/readyz` en
      `200`, redirection HTTP → HTTPS, certificat valide.
- [ ] Recette §14 entièrement cochée dans la spec (iPhone : installation, connexion, deux
      vraies recettes avec photo prise à l'appareil photo ; sélection avec portions
      différentes ; Raccourci ; reprise sur ordinateur ; console sans violation de CSP).
- [ ] Reste à faire « monitoring d'uptime » noté (ou `/healthz` ajouté si le service a été
      choisi entre-temps).
- [ ] `CLAUDE.md` racine (tableau des projets, §2, §3) et `apps/menus/CLAUDE.md` à jour.

---

## Décisions prises au découpage (2026-12-13)

Les 16 points relevés pendant le découpage ont été tranchés par Noah et reportés dans la
spec : voir [`docs/specs/menus.md`](../specs/menus.md) §12, « Prises au découpage en
tâches », ainsi que §4 (calcul, arrondis, unité affichée, fiche aux portions de base), §5
(Courses, Ingrédients, Raccourci), §7 (codes d'erreur des photos, `shortcutUrl`), NF3,
NF4, NF8, NF9, F9 et CA10. Les tâches ci-dessus en tiennent compte ; en cas d'écart entre
ce fichier et la spec, la spec fait foi.
