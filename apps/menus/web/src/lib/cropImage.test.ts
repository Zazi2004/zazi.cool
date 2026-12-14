import { describe, expect, it } from "vitest";
import { MAX_WIDTH, coverZoom, frameSize, outputSize } from "./cropImage";

describe("outputSize", () => {
  it("keeps a 4:3 area of 1 600 × 1 200 as is", () => {
    expect(outputSize({ width: 1600, height: 1200 })).toEqual({ width: 1600, height: 1200 });
  });

  it("reduces a large area to 1 600 × 1 200", () => {
    expect(outputSize({ width: 4000, height: 3000 })).toEqual({ width: 1600, height: 1200 });
    expect(outputSize({ width: 6048, height: 4536 })).toEqual({ width: 1600, height: 1200 });
  });

  it("gives an exact 4:3 for a rounded area of 1 599 × 1 200", () => {
    expect(outputSize({ width: 1599, height: 1200 })).toEqual({ width: 1596, height: 1197 });
  });

  it("never enlarges a small area", () => {
    expect(outputSize({ width: 800, height: 600 })).toEqual({ width: 800, height: 600 });
    expect(outputSize({ width: 801, height: 601 })).toEqual({ width: 800, height: 600 });
  });

  it("keeps at least 4 × 3 for a tiny area", () => {
    expect(outputSize({ width: 1, height: 1 })).toEqual({ width: 4, height: 3 });
  });

  // NF3: for 4:3 areas of every size, never more than 1 600 × 1 200, ratio within 1 %.
  it("stays 4:3 and within 1 600 × 1 200 for areas of every size", () => {
    for (let width = 4; width <= 8000; width += 7) {
      for (const height of [Math.round((width * 3) / 4), Math.floor((width * 3) / 4) - 1]) {
        const out = outputSize({ width, height });
        expect(out.width).toBeLessThanOrEqual(MAX_WIDTH);
        expect(out.height).toBeLessThanOrEqual(1200);
        expect(out.width).toBeLessThanOrEqual(Math.max(4, width));
        expect(Math.abs(out.width / out.height / (4 / 3) - 1)).toBeLessThan(0.01);
        expect(Number.isInteger(out.width) && Number.isInteger(out.height)).toBe(true);
      }
    }
  });
});

describe("frameSize", () => {
  it("leaves the margin on each side of a phone", () => {
    expect(frameSize({ width: 390, height: 600 }, 16)).toEqual({ width: 358, height: 268.5 });
  });

  it("is limited by the height when the room is low", () => {
    expect(frameSize({ width: 800, height: 332 }, 16)).toEqual({ width: 400, height: 300 });
  });

  it("is empty before the room is measured", () => {
    expect(frameSize({ width: 0, height: 0 }, 16)).toEqual({ width: 0, height: 0 });
  });
});

describe("coverZoom", () => {
  const room = { width: 390, height: 600 };
  const frame = frameSize(room, 16);

  it("lets a landscape photo fill the frame width at zoom ≥ 1", () => {
    // 4000 × 3000 fitted in 390 × 600: 390 × 292.5, the frame is 358 × 268.5.
    expect(coverZoom({ width: 4000, height: 3000 }, room, frame)).toBeCloseTo(358 / 390);
  });

  it("zooms a portrait photo until it covers the frame width", () => {
    // 3000 × 4000 fitted: 390 × 520; covering the frame needs 268.5 high: width decides.
    expect(coverZoom({ width: 3000, height: 4000 }, room, frame)).toBeCloseTo(358 / 390);
    // A tall panorama: fitted 150 × 600, the width must grow to 358.
    expect(coverZoom({ width: 1000, height: 4000 }, room, frame)).toBeCloseTo(358 / 150);
  });

  it("zooms a wide panorama until it covers the frame height", () => {
    // 4000 × 1000 fitted: 390 × 97.5, the height must grow to 268.5.
    expect(coverZoom({ width: 4000, height: 1000 }, room, frame)).toBeCloseTo(268.5 / 97.5);
  });

  it("is 1 when nothing is known yet", () => {
    expect(coverZoom({ width: 0, height: 0 }, room, frame)).toBe(1);
  });
});
