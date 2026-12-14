/** Name used when the URL from the server cannot be read (it always can, in practice). */
export const defaultShortcutName = "Courses zazi";

/**
 * Name of the Apple Shortcut the app calls, read from ShoppingList.shortcutUrl (the
 * `name` parameter Go builds from SHORTCUT_NAME), so the setup sheet never disagrees
 * with the button. Go writes spaces as %20, which URLSearchParams decodes.
 */
export function shortcutName(shortcutUrl: string): string {
  try {
    return new URL(shortcutUrl).searchParams.get("name")?.trim() || defaultShortcutName;
  } catch {
    return defaultShortcutName;
  }
}

/**
 * Steps of the « Configurer le Raccourci » sheet. The « Raccourci Apple » section of
 * apps/menus/README.md says the same thing: change both together.
 */
export function shortcutSteps(name: string): string[] {
  return [
    "Dans Rappels, crée une liste « Courses » si elle n’existe pas. Pour classer les articles par rayon, ouvre ses infos et choisis le type « Courses » ; sinon, les articles arrivent quand même, sans rayons.",
    `Dans l’app Raccourcis, touche + et nomme le nouveau raccourci « ${name} », exactement.`,
    "Ajoute l’action « Séparer le texte » : comme texte, choisis la variable « Entrée du raccourci », séparée par « Nouvelles lignes ». Si l’éditeur affiche en haut « Recevoir … de », choisis « Texte ».",
    "Ajoute l’action « Répéter avec chaque élément », sur le résultat de « Séparer le texte ».",
    "Dans la boucle, ajoute l’action « Ajouter un rappel » : texte « Élément répété », liste « Courses ».",
    "Touche OK. Au premier envoi, iOS demande d’ouvrir Raccourcis puis d’accéder à Rappels : accepte.",
  ].map(frenchSpaces);
}

/** What to do when the Shortcut is not there: the copy goes through the clipboard. */
export const shortcutFallback = frenchSpaces(
  "Sans le Raccourci : touche « Copier la liste », puis colle dans un nouveau rappel de la liste « Courses ». Rappels crée un rappel par ligne.",
);

/**
 * French typography: a non-breaking space inside « » and before : and ;, so a line never
 * starts with a closing guillemet or a colon.
 */
export function frenchSpaces(text: string): string {
  return text.replace(/« /g, "«\u00a0").replace(/ ([»:;])/g, "\u00a0$1");
}
