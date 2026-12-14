// Cropping of a recipe photo in the browser (spec NF3, DESIGN §5 bis): the pure sizes
// first, then the drawing of the cropped area into a JPEG.

/** A rectangle in pixels of the photo, as react-easy-crop gives `croppedAreaPixels`. */
export interface Area {
  x: number;
  y: number;
  width: number;
  height: number;
}

export interface Size {
  width: number;
  height: number;
}

/** Largest photo sent: the server keeps 1 600 × 1 200 at most (NF3). */
export const MAX_WIDTH = 1600;

/**
 * Size of the JPEG made from a cropped area: exactly 4:3 (a multiple of 4 × 3), never
 * larger than the area (no enlargement) nor than 1 600 × 1 200. react-easy-crop may give
 * 1 599 × 1 200 for a 4:3 area: the width comes from the exact ratio, not from rounding
 * both sides.
 */
export function outputSize(area: Size): Size {
  const widest = Math.min(MAX_WIDTH, area.width, (area.height * 4) / 3);
  const width = Math.max(4, Math.floor(widest / 4) * 4);
  return { width, height: (width / 4) * 3 };
}

/**
 * The 4:3 frame of the crop screen: as wide as the room minus `margin` on each side, and
 * smaller when the room is too low for it (a phone held sideways).
 */
export function frameSize(room: Size, margin: number): Size {
  const width = Math.max(
    0,
    Math.min(room.width - 2 * margin, ((room.height - 2 * margin) * 4) / 3),
  );
  return { width, height: (width * 3) / 4 };
}

/**
 * The smallest zoom at which the photo covers the frame. react-easy-crop shows the photo
 * at zoom 1 fitted inside its container (`contain`); below this zoom the frame would show
 * black edges.
 */
export function coverZoom(photo: Size, room: Size, frame: Size): number {
  if (photo.width <= 0 || photo.height <= 0 || room.width <= 0 || room.height <= 0) return 1;
  const fit = Math.min(room.width / photo.width, room.height / photo.height);
  return Math.max(frame.width / (photo.width * fit), frame.height / (photo.height * fit));
}

/**
 * Loads a photo into an <img>, which applies its EXIF orientation (CSS `image-orientation:
 * from-image` is the default of current browsers, for display and for drawImage): a
 * portrait photo from an iPhone stays upright (CA4b). Safari also decodes HEIC this way.
 */
export async function loadImage(src: string): Promise<HTMLImageElement> {
  const img = new Image();
  img.src = src;
  await img.decode();
  return img;
}

/**
 * Draws only the cropped area into a canvas of `outputSize` and encodes it in JPEG. The
 * whole photo is never drawn at full size: Safari limits a canvas to about 16 million
 * pixels, less than a 48 Mpx iPhone photo.
 */
export function cropToJpeg(img: HTMLImageElement, area: Area): Promise<Blob> {
  const size = outputSize(area);
  const canvas = document.createElement("canvas");
  canvas.width = size.width;
  canvas.height = size.height;
  const ctx = canvas.getContext("2d");
  if (!ctx) return Promise.reject(new Error("canvas 2d context unavailable"));
  ctx.imageSmoothingQuality = "high";
  ctx.drawImage(img, area.x, area.y, area.width, area.height, 0, 0, size.width, size.height);
  return new Promise((resolve, reject) =>
    canvas.toBlob(
      (blob) => (blob ? resolve(blob) : reject(new Error("JPEG encoding failed"))),
      "image/jpeg",
      0.9,
    ),
  );
}
