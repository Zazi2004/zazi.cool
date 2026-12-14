import { useEffect, useRef, useState } from "react";
import {
  ApiError,
  createRecipe,
  getRecipe,
  listIngredients,
  listRecipes,
  updateRecipe,
} from "../api";
import { Button } from "../components/Button";
import { ErrorBanner } from "../components/ErrorBanner";
import { IngredientRowEditor } from "../components/IngredientRowEditor";
import { IngredientSheet } from "../components/IngredientSheet";
import { PhotoField } from "../components/PhotoField";
import { Sheet } from "../components/Sheet";
import { StepEditor } from "../components/StepEditor";
import { Stepper } from "../components/Stepper";
import { TagField } from "../components/TagField";
import { TextField } from "../components/TextField";
import { TopBar } from "../components/TopBar";
import { allTags } from "../lib/filter";
import {
  emptyForm,
  emptyLine,
  fieldOf,
  formFromRecipe,
  isModified,
  move,
  newKey,
  toInput,
  type FormField,
  type FormLine,
  type MacroKey,
  type RecipeForm,
} from "../lib/recipeForm";
import { followLink, navigate, setLeaveGuard } from "../router";
import type { Ingredient } from "../types";
import styles from "./RecipeFormScreen.module.css";

const titleTaken = "Une recette porte déjà ce titre. Choisis-en un autre.";
const loadFailed = "Impossible de charger la recette.";
const saveFailed = "Impossible d’enregistrer. Vérifie ta connexion et réessaie.";
const recipeGone = "Cette recette a été supprimée entre-temps.";

const macroFields: { key: MacroKey; label: string }[] = [
  { key: "kcal", label: "Énergie (kcal)" },
  { key: "protein", label: "Protéines (g)" },
  { key: "carbs", label: "Glucides (g)" },
  { key: "fat", label: "Lipides (g)" },
];

type Errors = Partial<Record<FormField, string>>;
type Load = "loading" | "ready" | "missing" | "failed";

function Icon({ d, size = 20 }: { d: string; size?: number }) {
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2.6"
      strokeLinecap="square"
      strokeLinejoin="miter"
      aria-hidden="true"
    >
      <path d={d} />
    </svg>
  );
}

const plus = "M12 5v14M5 12h14";

/**
 * Creation (`id` absent) and edition of a recipe (spec §5 « Formulaire recette »,
 * DESIGN §4 « Formulaire » and §5). The whole recipe is sent on « Enregistrer »; leaving
 * the app's screens with unsaved changes asks first (the browser's back button is not
 * covered: it cannot be intercepted reliably).
 */
export function RecipeFormScreen({ id }: { id?: number }) {
  const editing = id !== undefined;
  const backPath = editing ? `/recipes/${id}` : "/";

  const [load, setLoad] = useState<Load>("loading");
  const [initial, setInitial] = useState<RecipeForm>(emptyForm);
  const [form, setForm] = useState<RecipeForm>(emptyForm);
  const [catalogue, setCatalogue] = useState<Ingredient[]>([]);
  const [knownTags, setKnownTags] = useState<string[]>([]);
  const [errors, setErrors] = useState<Errors>({});
  const [saving, setSaving] = useState(false);
  const [editingLine, setEditingLine] = useState<string | null>(null);
  const [macrosOpen, setMacrosOpen] = useState(false);
  const [leaveTo, setLeaveTo] = useState<string | null>(null);
  // The photo is not part of RecipeForm: its id comes from the upload, not from typing.
  const [initialPhotoId, setInitialPhotoId] = useState<number | null>(null);
  const [photoId, setPhotoId] = useState<number | null>(null);
  const [uploading, setUploading] = useState(false);

  const titleInput = useRef<HTMLInputElement>(null);
  const lastStep = useRef<HTMLTextAreaElement | null>(null);
  const focusLastStep = useRef(false);
  const sections = useRef<Partial<Record<FormField, HTMLElement | null>>>({});

  const modified =
    load === "ready" && (isModified(form, initial) || photoId !== initialPhotoId || uploading);
  const modifiedRef = useRef(modified);
  modifiedRef.current = modified;

  useEffect(() => {
    let current = true;
    Promise.all([listIngredients(), listRecipes(), editing ? getRecipe(id) : null]).then(
      ([ingredients, recipes, recipe]) => {
        if (!current) return;
        setCatalogue(ingredients);
        setKnownTags(allTags(recipes));
        const loaded = recipe ? formFromRecipe(recipe) : emptyForm();
        setInitial(loaded);
        setForm(loaded);
        setMacrosOpen(Object.values(loaded.macros).some((m) => m !== ""));
        setInitialPhotoId(recipe?.photoId ?? null);
        setPhotoId(recipe?.photoId ?? null);
        setLoad("ready");
      },
      (e: unknown) =>
        current && setLoad(e instanceof ApiError && e.status === 404 ? "missing" : "failed"),
    );
    return () => {
      current = false;
    };
  }, [editing, id]);

  // Leaving through the app (Annuler, tabs, logo) asks first when something would be lost.
  useEffect(() => {
    setLeaveGuard((to) => {
      if (!modifiedRef.current) return true;
      setLeaveTo(to);
      return false;
    });
    // Reload or close the tab: the browser asks with its own words.
    const onBeforeUnload = (e: BeforeUnloadEvent) => {
      if (modifiedRef.current) e.preventDefault();
    };
    window.addEventListener("beforeunload", onBeforeUnload);
    return () => {
      setLeaveGuard(null);
      window.removeEventListener("beforeunload", onBeforeUnload);
    };
  }, []);

  useEffect(() => {
    if (focusLastStep.current) {
      focusLastStep.current = false;
      lastStep.current?.focus();
    }
  }, [form.steps.length]);

  function update(change: Partial<RecipeForm>, field?: FormField) {
    setForm((f) => ({ ...f, ...change }));
    if (field && errors[field]) setErrors((e) => ({ ...e, [field]: undefined }));
  }

  function setLine(line: FormLine) {
    setForm((f) => ({ ...f, lines: f.lines.map((l) => (l.key === line.key ? line : l)) }));
    if (errors.ingredients) setErrors((e) => ({ ...e, ingredients: undefined }));
  }

  function removeLine(key: string) {
    setForm((f) => ({ ...f, lines: f.lines.filter((l) => l.key !== key) }));
  }

  function addLine() {
    const line = emptyLine();
    setForm((f) => ({ ...f, lines: [...f.lines, line] }));
    setEditingLine(line.key);
  }

  function closeSheet() {
    // A new row left without ingredient is not kept.
    setForm((f) => ({
      ...f,
      lines: f.lines.filter((l) => l.key !== editingLine || l.ingredientId !== null),
    }));
    setEditingLine(null);
  }

  function addStep() {
    focusLastStep.current = true;
    update({ steps: [...form.steps, { key: newKey(), text: "" }] }, "steps");
  }

  function showError(field: FormField, message: string) {
    setErrors({ [field]: message });
    if (field === "macros") setMacrosOpen(true);
    if (field === "title") titleInput.current?.focus();
    else requestAnimationFrame(() => sections.current[field]?.scrollIntoView({ block: "center" }));
  }

  async function save() {
    if (uploading) return;
    const result = toInput(form, photoId);
    if (!result.ok) {
      showError(result.field, result.message);
      return;
    }
    setSaving(true);
    setErrors({});
    try {
      const saved = editing
        ? await updateRecipe(id, result.input)
        : await createRecipe(result.input);
      navigate(`/recipes/${saved.id}`, { force: true, replace: true });
    } catch (e) {
      setSaving(false);
      if (!(e instanceof ApiError) || e.status === 0 || e.status >= 500)
        showError("general", saveFailed);
      else if (e.code === "title_taken") showError("title", titleTaken);
      else if (e.status === 404) showError("general", recipeGone);
      else showError(fieldOf(e.message), e.message);
    }
  }

  const title = editing ? "Modifier la recette" : "Nouvelle recette";
  const cancel = () => navigate(backPath);

  if (load !== "ready") {
    return (
      <div className={styles.screen}>
        <TopBar title={title} onCancel={cancel} />
        {load !== "loading" && (
          <div className={styles.content}>
            <ErrorBanner>
              {load === "missing" ? "Cette recette n'existe pas." : loadFailed}
            </ErrorBanner>
            <a href="/" className={styles.textLink} onClick={(e) => followLink(e, "/")}>
              Retour aux recettes
            </a>
          </div>
        )}
      </div>
    );
  }

  const lineIndex = form.lines.findIndex((l) => l.key === editingLine);
  const sheetLine = lineIndex >= 0 ? form.lines[lineIndex] : undefined;

  return (
    <div className={styles.screen}>
      <TopBar title={title} onCancel={cancel} />

      <form
        className={styles.content}
        noValidate
        onSubmit={(e) => {
          e.preventDefault();
          void save();
        }}
      >
        <section className={styles.section} aria-labelledby="photo-title">
          <h2 id="photo-title" className={styles.sectionTitle}>
            Photo
          </h2>
          <PhotoField photoId={photoId} onChange={setPhotoId} onBusyChange={setUploading} />
        </section>

        <TextField
          ref={titleInput}
          label="Titre"
          value={form.title}
          maxLength={120}
          autoComplete="off"
          error={errors.title}
          onChange={(e) => update({ title: e.target.value }, "title")}
        />

        <div ref={(el) => void (sections.current.servings = el)} className={styles.servings}>
          <Stepper
            label="Portions"
            groupLabel="Portions, de 1 à 50"
            unitLabel="portion"
            labelClassName={styles.servingsLabel}
            value={form.servings}
            min={1}
            max={50}
            onChange={(servings) => update({ servings }, "servings")}
          />
          {errors.servings && <ErrorBanner>{errors.servings}</ErrorBanner>}
        </div>

        <div ref={(el) => void (sections.current.tags = el)}>
          <TagField
            tags={form.tags}
            known={knownTags}
            error={errors.tags}
            onChange={(tags) => update({ tags }, "tags")}
          />
        </div>

        <section
          ref={(el) => void (sections.current.ingredients = el)}
          className={styles.section}
          aria-labelledby="ingredients-title"
        >
          <h2 id="ingredients-title" className={styles.sectionTitle}>
            Ingrédients
          </h2>
          {form.lines.length > 0 && (
            <p className={styles.hint}>Touche une ligne pour la modifier.</p>
          )}
          {form.lines.length > 0 && (
            <ol className={styles.lines}>
              {form.lines.map((line, i) => (
                <IngredientRowEditor
                  key={line.key}
                  line={line}
                  number={i + 1}
                  isFirst={i === 0}
                  isLast={i === form.lines.length - 1}
                  onEdit={() => setEditingLine(line.key)}
                  onMove={(delta) => update({ lines: move(form.lines, i, delta) })}
                />
              ))}
            </ol>
          )}
          {errors.ingredients && <ErrorBanner>{errors.ingredients}</ErrorBanner>}
          <Button
            variant="secondary"
            size="md"
            fullWidth
            icon={<Icon d={plus} />}
            onClick={addLine}
          >
            Ajouter un ingrédient
          </Button>
        </section>

        <section
          ref={(el) => void (sections.current.steps = el)}
          className={styles.section}
          aria-labelledby="steps-title"
        >
          <h2 id="steps-title" className={styles.sectionTitle}>
            Étapes
          </h2>
          {form.steps.length > 0 && (
            <ol className={styles.steps}>
              {form.steps.map((step, i) => (
                <StepEditor
                  key={step.key}
                  text={step.text}
                  number={i + 1}
                  isFirst={i === 0}
                  isLast={i === form.steps.length - 1}
                  textareaRef={i === form.steps.length - 1 ? lastStep : undefined}
                  onChange={(text) =>
                    update(
                      { steps: form.steps.map((s) => (s.key === step.key ? { ...s, text } : s)) },
                      "steps",
                    )
                  }
                  onMove={(delta) => update({ steps: move(form.steps, i, delta) }, "steps")}
                  onRemove={() =>
                    update({ steps: form.steps.filter((s) => s.key !== step.key) }, "steps")
                  }
                />
              ))}
            </ol>
          )}
          {errors.steps && <ErrorBanner>{errors.steps}</ErrorBanner>}
          <Button
            variant="secondary"
            size="md"
            fullWidth
            icon={<Icon d={plus} />}
            onClick={addStep}
          >
            Ajouter une étape
          </Button>
        </section>

        <section ref={(el) => void (sections.current.macros = el)} className={styles.macros}>
          <button
            type="button"
            className={styles.macrosToggle}
            aria-expanded={macrosOpen}
            aria-controls="macros-panel"
            onClick={() => setMacrosOpen((o) => !o)}
          >
            <span>
              Macros par portion <span className={styles.optional}>· facultatif</span>
            </span>
            <Icon d={macrosOpen ? "M6 14l6-6 6 6" : "M6 10l6 6 6-6"} />
          </button>
          <div id="macros-panel" className={styles.macrosPanel} hidden={!macrosOpen}>
            {macroFields.map(({ key, label }) => (
              <TextField
                key={key}
                label={label}
                inputMode="decimal"
                autoComplete="off"
                value={form.macros[key]}
                onChange={(e) =>
                  update({ macros: { ...form.macros, [key]: e.target.value } }, "macros")
                }
              />
            ))}
            {errors.macros && <ErrorBanner>{errors.macros}</ErrorBanner>}
          </div>
        </section>

        <div className={styles.saveBar}>
          <div className={styles.saveInner}>
            {errors.general && <ErrorBanner>{errors.general}</ErrorBanner>}
            <Button
              type="submit"
              fullWidth
              disabled={saving || uploading}
              icon={<Icon d="M5 12l5 5L20 7" />}
            >
              {uploading ? "Envoi de la photo…" : "Enregistrer"}
            </Button>
          </div>
        </div>
      </form>

      {sheetLine && (
        <IngredientSheet
          key={sheetLine.key}
          line={sheetLine}
          number={lineIndex + 1}
          ingredients={catalogue}
          onCreated={(ingredient) =>
            setCatalogue((list) =>
              list.some((i) => i.id === ingredient.id) ? list : [...list, ingredient],
            )
          }
          onSave={setLine}
          onRemove={() => removeLine(sheetLine.key)}
          onClose={closeSheet}
        />
      )}

      <Sheet
        open={leaveTo !== null}
        onClose={() => setLeaveTo(null)}
        title="Quitter sans enregistrer ?"
      >
        <p className={styles.muted}>Tes modifications seront perdues.</p>
        <Button fullWidth data-autofocus onClick={() => setLeaveTo(null)}>
          Continuer à modifier
        </Button>
        <Button
          variant="secondary"
          fullWidth
          onClick={() => {
            const to = leaveTo ?? backPath;
            setLeaveTo(null);
            navigate(to, { force: true });
          }}
        >
          Quitter sans enregistrer
        </Button>
      </Sheet>
    </div>
  );
}
