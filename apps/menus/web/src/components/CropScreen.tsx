// The library's own sheet, emitted as a file by Vite: its automatic <style> tag would be
// refused by the CSP (style-src 'self'), hence disableAutomaticStylesInjection below.
import "react-easy-crop/react-easy-crop.css";
import { useEffect, useId, useRef, useState } from "react";
import Cropper, { type Area as CropperArea, type Point } from "react-easy-crop";
import { coverZoom, frameSize, type Area, type Size } from "../lib/cropImage";
import { Button } from "./Button";
import styles from "./CropScreen.module.css";

interface CropScreenProps {
  /** URL of the chosen photo (an object URL). */
  src: string;
  /** Its size once oriented, as the <img> gives it (naturalWidth × naturalHeight). */
  photo: Size;
  onCancel: () => void;
  /** The framed area, in pixels of the photo. */
  onConfirm: (area: Area) => void;
}

/** Space around the frame, --space-4 (DESIGN §5 bis). */
const MARGIN = 16;
/** How far the slider zooms in, from the zoom where the photo just covers the frame. */
const ZOOM_RANGE = 5;

/**
 * Full-screen crop of a recipe photo (DESIGN §5 bis): a fixed 4:3 frame, the photo moved
 * with a finger, the mouse or the arrow keys, zoomed by pinching, the wheel or the slider,
 * never smaller than the frame. A native modal <dialog>: the rest of the page is inert,
 * the focus stays inside and Escape cancels.
 */
export function CropScreen({ src, photo, onCancel, onConfirm }: CropScreenProps) {
  const dialog = useRef<HTMLDialogElement>(null);
  const stage = useRef<HTMLDivElement>(null);
  const slider = useRef<HTMLInputElement>(null);
  const titleId = useId();
  const sliderId = useId();

  const [room, setRoom] = useState<Size>({ width: 0, height: 0 });
  const [crop, setCrop] = useState<Point>({ x: 0, y: 0 });
  const [zoom, setZoom] = useState(0);
  // Known once the photo is loaded and placed: « Valider » waits for it.
  const [area, setArea] = useState<Area | null>(null);

  const frame = frameSize(room, MARGIN);
  const minZoom = coverZoom(photo, room, frame);
  const maxZoom = minZoom * ZOOM_RANGE;
  // Starts at the smallest zoom, and stays above it when the screen turns.
  const shownZoom = Math.min(maxZoom, Math.max(minZoom, zoom));

  useEffect(() => {
    const el = dialog.current;
    if (el && !el.open) el.showModal();
    slider.current?.focus();
  }, []);

  useEffect(() => {
    const el = stage.current;
    if (!el) return;
    const observer = new ResizeObserver(() => {
      setRoom({ width: el.clientWidth, height: el.clientHeight });
    });
    observer.observe(el);
    return () => observer.disconnect();
  }, []);

  return (
    <dialog
      ref={dialog}
      className={styles.dialog}
      aria-labelledby={titleId}
      // Escape: cancel the crop rather than let the browser close the dialog.
      onCancel={(e) => {
        e.preventDefault();
        onCancel();
      }}
    >
      <h2 id={titleId} className="visually-hidden">
        Recadrer la photo
      </h2>
      <div ref={stage} className={styles.stage}>
        {frame.width > 0 && (
          <Cropper
            image={src}
            crop={crop}
            zoom={shownZoom}
            minZoom={minZoom}
            maxZoom={maxZoom}
            aspect={4 / 3}
            cropSize={frame}
            showGrid={false}
            objectFit="contain"
            disableAutomaticStylesInjection
            classes={{ containerClassName: styles.container, cropAreaClassName: styles.frame }}
            mediaProps={{ alt: "" }}
            cropperProps={{
              role: "group",
              "aria-label": "Cadre : les flèches déplacent la photo",
            }}
            onCropChange={setCrop}
            onZoomChange={setZoom}
            onCropComplete={(_: CropperArea, pixels: CropperArea) => setArea(pixels)}
          />
        )}
      </div>

      <div className={styles.controls}>
        <label htmlFor={sliderId} className={styles.zoomLabel}>
          Zoom
        </label>
        <input
          ref={slider}
          id={sliderId}
          className={styles.slider}
          type="range"
          min={minZoom}
          max={maxZoom}
          step="any"
          value={shownZoom}
          onChange={(e) => setZoom(Number(e.target.value))}
        />
      </div>

      <div className={styles.bar}>
        <Button variant="secondary" onClick={onCancel}>
          Annuler
        </Button>
        <Button disabled={area === null} onClick={() => area && onConfirm(area)}>
          Valider
        </Button>
      </div>
    </dialog>
  );
}
