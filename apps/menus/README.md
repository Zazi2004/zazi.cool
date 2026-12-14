# Menus — `menus.zazi.cool`

Recettes et liste de courses personnelles (un seul utilisateur, pensé pour le téléphone).
Spécification : [`docs/specs/menus.md`](../../docs/specs/menus.md) ; design :
[`docs/menus/menus-design/DESIGN.md`](../../docs/menus/menus-design/DESIGN.md) ; tâches :
[`docs/menus/taches.md`](../../docs/menus/taches.md) ; contexte : [`CLAUDE.md`](CLAUDE.md).

Pour l'instant (T1, socle) : `/healthz`, `/readyz`, `/version`, la connexion en JSON
(`/api/login`, `/api/logout`, `/api/session`) et le front React embarqué (écran de connexion,
trois onglets vides). Le reste arrive avec les tâches suivantes.

## Prérequis

Docker (Compose v2), `make`, Go 1.27+ et Node 24+ (front dans `web/`).

## Démarrage rapide

```sh
make up        # app + PostgreSQL dans Docker → http://127.0.0.1:8080
curl localhost:8080/healthz
curl localhost:8080/readyz
curl localhost:8080/version   # « local » en Compose, le SHA git avec `make build`
```

`.env` est créé depuis `.env.example` si absent. En local, le mot de passe est
`menus-dev-password` ; `make hash-password` produit le hash d'un autre mot de passe
(`ADMIN_PASSWORD_HASH`). Les migrations sont appliquées au démarrage.

## Développement

```sh
make dev       # PostgreSQL dans Docker, serveur Go sur la machine, Vite sur http://localhost:5173
make test      # tests Go (dont intégration PostgreSQL) et tests du front (Vitest)
make lint      # gofmt + go vet, puis tsc + Prettier
make fmt       # formate le code Go et le front
make web-build # construit le front dans web/dist (embarqué dans le binaire)
make build     # image Docker taguée avec le SHA git (injecté dans /version)
make migrate   # applique les migrations sur DATABASE_URL
make down      # arrête les conteneurs (le volume de la base est conservé)
```

Si le port 8080 ou 5438 est déjà pris (d'autres apps utilisent aussi 8080), changer `PORT`
ou `DB_PORT` (et `DATABASE_URL`) dans `.env`.

## Raccourci Apple

« Envoyer vers Rappels » (onglet Courses) ouvre le Raccourci **« Courses zazi »** (nom réglé
par `SHORTCUT_NAME`) avec la liste en texte, un article par ligne ; le Raccourci ajoute un
rappel par ligne dans la liste « Courses » de Rappels. À créer une fois sur l'iPhone. Les
mêmes étapes sont dans l'app (lien « Configurer le Raccourci » de Courses,
`web/src/lib/shortcut.ts`) : modifier les deux ensemble.

1. Dans Rappels, crée une liste « Courses » si elle n'existe pas. Pour classer les articles
   par rayon, ouvre ses infos et choisis le type « Courses » ; sinon, les articles arrivent
   quand même, sans rayons.
2. Dans l'app Raccourcis, touche + et nomme le nouveau raccourci « Courses zazi »,
   exactement.
3. Ajoute l'action « Séparer le texte » : comme texte, choisis la variable « Entrée du
   raccourci », séparée par « Nouvelles lignes ». Si l'éditeur affiche en haut « Recevoir …
   de », choisis « Texte ».
4. Ajoute l'action « Répéter avec chaque élément », sur le résultat de « Séparer le texte ».
5. Dans la boucle, ajoute l'action « Ajouter un rappel » : texte « Élément répété », liste
   « Courses ».
6. Touche OK. Au premier envoi, iOS demande d'ouvrir Raccourcis puis d'accéder à Rappels :
   accepte.

**Sans le Raccourci** : touche « Copier la liste », puis colle dans un nouveau rappel de la
liste « Courses ». Rappels crée un rappel par ligne.

Une liste très longue fait une longue URL (environ 3,6 Ko pour 60 articles) ; si l'envoi
échoue, « Copier la liste » reste disponible.
