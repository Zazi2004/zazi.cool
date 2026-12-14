import { afterEach, describe, expect, it, vi } from "vitest";
import { ApiError } from "../api";
import { uploadPhoto } from "./upload";

/** A stand-in for XMLHttpRequest: the test plays the server's part. */
class FakeXHR {
  static last: FakeXHR;
  method = "";
  url = "";
  withCredentials = false;
  status = 0;
  responseText = "";
  body: unknown = null;
  upload: { onprogress: ((e: ProgressEvent) => void) | null } = { onprogress: null };
  onload: (() => void) | null = null;
  onerror: (() => void) | null = null;
  onabort: (() => void) | null = null;

  constructor() {
    FakeXHR.last = this;
  }
  open(method: string, url: string) {
    this.method = method;
    this.url = url;
  }
  send(body: unknown) {
    this.body = body;
  }
  abort() {
    this.onabort?.();
  }
  answer(status: number, text: string) {
    this.status = status;
    this.responseText = text;
    this.onload?.();
  }
}

function stubXHR() {
  vi.stubGlobal("XMLHttpRequest", FakeXHR);
}

afterEach(() => vi.unstubAllGlobals());

const photo = new Blob(["jpeg"], { type: "image/jpeg" });

describe("uploadPhoto", () => {
  it("posts the photo in the file field and resolves to its id", async () => {
    stubXHR();
    const done = uploadPhoto(photo);
    const xhr = FakeXHR.last;
    expect(xhr.method).toBe("POST");
    expect(xhr.url).toBe("/api/photos");
    const file = (xhr.body as FormData).get("file");
    expect(file).toBeInstanceOf(Blob);
    expect((file as File).name).toBe("photo.jpg");
    xhr.answer(201, JSON.stringify({ id: 7 }));
    expect(await done).toEqual({ id: 7 });
  });

  it("reports the progress of the upload", async () => {
    stubXHR();
    const progress: number[] = [];
    const done = uploadPhoto(photo, { onProgress: (p) => progress.push(p) });
    const xhr = FakeXHR.last;
    xhr.upload.onprogress?.({ lengthComputable: true, loaded: 25, total: 100 } as ProgressEvent);
    xhr.upload.onprogress?.({ lengthComputable: false, loaded: 50, total: 0 } as ProgressEvent);
    xhr.upload.onprogress?.({ lengthComputable: true, loaded: 100, total: 100 } as ProgressEvent);
    xhr.answer(201, JSON.stringify({ id: 1 }));
    await done;
    expect(progress).toEqual([0.25, 1]);
  });

  it.each([
    [413, "too_large", "Photo trop lourde : 10 Mo au plus."],
    [415, "unsupported_format", "Format non pris en charge : JPEG ou PNG uniquement."],
    [422, "invalid_photo", "Cette image est illisible."],
    [401, "unauthorized", "Connexion requise."],
  ])("gives the server's error on %i", async (status, code, message) => {
    stubXHR();
    const done = uploadPhoto(photo);
    FakeXHR.last.answer(status, JSON.stringify({ error: code, message }));
    const err = await done.catch((e: unknown) => e);
    expect(err).toBeInstanceOf(ApiError);
    expect(err).toMatchObject({ status, code, message });
  });

  it("explains a 413 refused by a proxy without JSON", async () => {
    stubXHR();
    const done = uploadPhoto(photo);
    FakeXHR.last.answer(413, "<html>Request Entity Too Large</html>");
    await expect(done).rejects.toMatchObject({
      status: 413,
      code: "too_large",
      message: "Photo trop lourde : 10 Mo au plus.",
    });
  });

  it("rejects with a network error when the server cannot be reached", async () => {
    stubXHR();
    const done = uploadPhoto(photo);
    FakeXHR.last.onerror?.();
    await expect(done).rejects.toMatchObject({ status: 0, code: "network" });
  });

  it("aborts with the signal", async () => {
    stubXHR();
    const controller = new AbortController();
    const done = uploadPhoto(photo, { signal: controller.signal });
    controller.abort();
    await expect(done).rejects.toMatchObject({ code: "aborted" });
  });
});
