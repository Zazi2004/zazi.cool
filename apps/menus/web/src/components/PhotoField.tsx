import { useEffect, useRef, useState } from "react";
import { ApiError } from "../api";
import { cropToJpeg, loadImage, type Area } from "../lib/cropImage";
import { uploadPhoto } from "../lib/upload";
import { Button } from "./Button";
import { CropScreen } from "./CropScreen";
import { ErrorBanner } from "./ErrorBanner";
import styles from "./PhotoField.module.css";

interface PhotoFieldProps {
  /** The photo of the form: the recipe's, or the one just sent. */
  photoId: number | null;
  onChange: (photoId: number | null) => void;
  /** True while a photo is being sent: « Enregistrer » waits for its id. */
  onBusyChange: (busy: boolean) => void;
}

type Step =
  | { kind: "idle" }
  | { kind: "cropping"; src: string; img: HTMLImageElement }
  | { kind: "sending"; preview: string; progress: number };

const unreadable = "Impossible de lire cette image. Choisis une autre photo.";
const sendFailed = "Impossible d’envoyer la photo. Vérifie ta connexion et réessaie.";

function CameraIcon({ size }: { size: number }) {
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2.4"
      strokeLinecap="square"
      strokeLinejoin="miter"
      aria-hidden="true"
    >
      <path d="M4 8h3l2-3h6l2 3h3v11H4z" />
      <circle cx="12" cy="13" r="3.5" />
    </svg>
  );
}

function CrossIcon() {
  return (
    <svg
      width="20"
      height="20"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2.6"
      strokeLinecap="square"
      strokeLinejoin="miter"
      aria-hidden="true"
    >
      <path d="M6 6l12 12M18 6L6 18" />
    </svg>
  );
}

/**
 * The photo of the recipe form (spec §5, DESIGN §4 « Formulaire » and §5 bis): choose a
 * photo, crop it in 4:3, send it with a progress bar, then replace or remove it. The id
 * received is kept by the form until « Enregistrer »; a photo sent then abandoned is
 * purged by the server after 24 h.
 */
export function PhotoField({ photoId, onChange, onBusyChange }: PhotoFieldProps) {
  const input = useRef<HTMLInputElement>(null);
  const zone = useRef<HTMLDivElement>(null);
  const upload = useRef<AbortController | null>(null);
  const [step, setStep] = useState<Step>({ kind: "idle" });
  const [error, setError] = useState<string | null>(null);
  /** The JPEG of a failed upload, sent again by « Réessayer ». */
  const [failed, setFailed] = useState<Blob | null>(null);
  /** The JPEG just sent, shown instead of downloading it again. */
  const [local, setLocal] = useState<{ id: number; url: string } | null>(null);
  const [announce, setAnnounce] = useState("");

  const sending = step.kind === "sending";
  useEffect(() => onBusyChange(sending), [sending, onBusyChange]);

  // Leaving the form stops an upload; the object URLs are freed with the field.
  const localUrl = local?.url;
  useEffect(() => () => upload.current?.abort(), []);
  useEffect(() => () => void (localUrl && URL.revokeObjectURL(localUrl)), [localUrl]);

  function choose() {
    input.current?.click();
  }

  async function onFile(file: File) {
    setError(null);
    setFailed(null);
    const src = URL.createObjectURL(file);
    try {
      setStep({ kind: "cropping", src, img: await loadImage(src) });
    } catch {
      URL.revokeObjectURL(src);
      setError(unreadable);
    }
  }

  function closeCrop() {
    if (step.kind === "cropping") URL.revokeObjectURL(step.src);
    setStep({ kind: "idle" });
    // The dialog is gone: the focus comes back to the button that opened it.
    requestAnimationFrame(() => zone.current?.querySelector("button")?.focus());
  }

  async function confirmCrop(area: Area) {
    if (step.kind !== "cropping") return;
    const { src, img } = step;
    // « Valider » closes the crop screen at once; the zone shows the upload next.
    setStep({ kind: "idle" });
    requestAnimationFrame(() => zone.current?.focus());
    let jpeg: Blob;
    try {
      jpeg = await cropToJpeg(img, area);
    } catch {
      setError(unreadable);
      return;
    } finally {
      URL.revokeObjectURL(src);
    }
    await send(jpeg);
  }

  async function send(jpeg: Blob) {
    setError(null);
    setFailed(null);
    const preview = URL.createObjectURL(jpeg);
    const controller = new AbortController();
    upload.current = controller;
    setStep({ kind: "sending", preview, progress: 0 });
    setAnnounce("Envoi de la photo…");
    try {
      const { id } = await uploadPhoto(jpeg, {
        signal: controller.signal,
        onProgress: (progress) => setStep({ kind: "sending", preview, progress }),
      });
      setLocal({ id, url: preview });
      onChange(id);
      setAnnounce("Photo envoyée.");
    } catch (e) {
      URL.revokeObjectURL(preview);
      if (e instanceof ApiError && e.code === "aborted") {
        setAnnounce("Envoi annulé.");
      } else {
        setFailed(jpeg);
        setAnnounce("");
        setError(
          e instanceof ApiError && e.status !== 0 && e.status < 500 ? e.message : sendFailed,
        );
      }
    } finally {
      if (upload.current === controller) upload.current = null;
      setStep({ kind: "idle" });
    }
  }

  const shown =
    photoId === null
      ? null
      : local?.id === photoId
        ? local.url
        : `/api/photos/${photoId}?size=full`;

  return (
    <div ref={zone} className={styles.field} tabIndex={-1}>
      {/* No `capture` attribute: iOS then offers the photo library, the camera and files. */}
      <input
        ref={input}
        type="file"
        accept="image/*"
        hidden
        onChange={(e) => {
          const file = e.target.files?.[0];
          // Cleared so that choosing the same file again is still a change.
          e.target.value = "";
          if (file) void onFile(file);
        }}
      />

      {step.kind === "sending" ? (
        <div className={styles.sending}>
          <img className={[styles.photo, styles.faded].join(" ")} src={step.preview} alt="" />
          <div className={styles.progressRow}>
            <label className={styles.progressLabel}>
              Envoi de la photo
              <progress className={styles.progress} max={1} value={step.progress} />
            </label>
            <span className={styles.percent} aria-hidden="true">
              {Math.round(step.progress * 100)} %
            </span>
          </div>
          <Button
            variant="secondary"
            size="md"
            fullWidth
            icon={<CrossIcon />}
            onClick={() => upload.current?.abort()}
          >
            Annuler l’envoi
          </Button>
        </div>
      ) : shown !== null ? (
        <div className={styles.preview}>
          <img className={styles.photo} src={shown} alt="Photo actuelle de la recette" />
          <div className={styles.actions}>
            <Button
              variant="secondary"
              size="md"
              fullWidth
              icon={<CameraIcon size={20} />}
              onClick={choose}
            >
              Remplacer
            </Button>
            <Button
              variant="secondary"
              size="md"
              fullWidth
              icon={<CrossIcon />}
              onClick={() => {
                setError(null);
                setFailed(null);
                onChange(null);
                setAnnounce("Photo retirée.");
                // « Retirer » is gone: the focus goes to the empty zone that replaces it.
                requestAnimationFrame(() => zone.current?.querySelector("button")?.focus());
              }}
            >
              Retirer
            </Button>
          </div>
        </div>
      ) : (
        <button type="button" className={styles.empty} onClick={choose}>
          <CameraIcon size={36} />
          <span>Prendre ou choisir une photo</span>
          <span className={styles.hint}>Appareil photo ou photothèque</span>
        </button>
      )}

      {error && <ErrorBanner>{error}</ErrorBanner>}
      {failed && !sending && (
        <Button variant="secondary" size="md" fullWidth onClick={() => void send(failed)}>
          Réessayer l’envoi
        </Button>
      )}
      <p role="status" className="visually-hidden">
        {announce}
      </p>

      {step.kind === "cropping" && (
        <CropScreen
          src={step.src}
          photo={{ width: step.img.naturalWidth, height: step.img.naturalHeight }}
          onCancel={closeCrop}
          onConfirm={(area) => void confirmCrop(area)}
        />
      )}
    </div>
  );
}
