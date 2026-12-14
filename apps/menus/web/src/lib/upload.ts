// Upload of a recipe photo (POST /api/photos, spec §7). fetch does not report the
// progress of a request body, XMLHttpRequest does (`upload.onprogress`). Errors are the
// same ApiError as the rest of the API client: the server's code and French message
// (413 too_large, 415 unsupported_format, 422 invalid_photo, 401 unauthorized…).

import { ApiError, errorFrom, networkMessage } from "../api";
import type { PhotoUpload } from "../types";

const tooHeavyMessage = "Photo trop lourde : 10 Mo au plus.";

export interface UploadOptions {
  /** Called with the share sent, from 0 to 1. */
  onProgress?: (share: number) => void;
  /** Aborting rejects with an ApiError of code "aborted". */
  signal?: AbortSignal;
}

/** Sends a photo as the `file` field of a multipart form; resolves to its id. */
export function uploadPhoto(photo: Blob, options: UploadOptions = {}): Promise<PhotoUpload> {
  const { onProgress, signal } = options;
  return new Promise((resolve, reject) => {
    if (signal?.aborted) {
      reject(new ApiError(0, "aborted", "Envoi annulé."));
      return;
    }
    const xhr = new XMLHttpRequest();
    xhr.open("POST", "/api/photos");
    xhr.withCredentials = true;
    xhr.upload.onprogress = (e) => {
      if (e.lengthComputable && e.total > 0) onProgress?.(e.loaded / e.total);
    };
    xhr.onload = () => {
      signal?.removeEventListener("abort", abort);
      if (xhr.status === 201) {
        try {
          resolve(JSON.parse(xhr.responseText) as PhotoUpload);
        } catch {
          reject(errorFrom(xhr.status, ""));
        }
        return;
      }
      const err = errorFrom(xhr.status, xhr.responseText);
      // A proxy may refuse a large body before the server, without its JSON.
      if (xhr.status === 413 && err.code === "error") {
        reject(new ApiError(413, "too_large", tooHeavyMessage));
        return;
      }
      reject(err);
    };
    xhr.onerror = () => {
      signal?.removeEventListener("abort", abort);
      reject(new ApiError(0, "network", networkMessage));
    };
    const aborted = () => reject(new ApiError(0, "aborted", "Envoi annulé."));
    xhr.onabort = aborted;
    // Rejects even when the browser fires no abort event (a request not sent yet).
    function abort() {
      xhr.abort();
      aborted();
    }
    signal?.addEventListener("abort", abort, { once: true });

    const form = new FormData();
    form.append("file", photo, "photo.jpg");
    xhr.send(form);
  });
}
