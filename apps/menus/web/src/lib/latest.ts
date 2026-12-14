/**
 * Keeps only the answer of the last request when several are in flight: each call to
 * `start` returns a ticket, and `isLatest(ticket)` tells whether no request started
 * after it. A quick series of taps on the Stepper sends one request per tap; an older
 * answer arriving last must not replace a newer one (T7, NF2).
 */
export interface Latest {
  start(): number;
  isLatest(ticket: number): boolean;
}

export function latest(): Latest {
  let last = 0;
  return {
    start: () => ++last,
    isLatest: (ticket) => ticket === last,
  };
}
