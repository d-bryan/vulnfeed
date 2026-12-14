import type { Middleware } from '@d-bryan/vulnfeed-sdk-fetch';
import { useSyncExternalStore } from 'react';

/** One HTTP request an SDK call made, as the "SDK call" card shows it. */
export interface CallRecord {
  id: number;
  key: string;
  label: string;
  method: string;
  url: string;
  /** The HTTP status, or null when the request never got a response. */
  status: number | null;
  durationMs: number;
  at: Date;
}

const latest = new Map<string, CallRecord>();
const listeners = new Set<() => void>();
let nextId = 1;

function store(record: Omit<CallRecord, 'id'>) {
  latest.set(record.key, { ...record, id: nextId++ });
  listeners.forEach((l) => l());
}

/** The key a call's records are filed under: its label and parameters. */
export function callKey(label: string, params: Record<string, unknown>): string {
  return `${label}(${JSON.stringify(params)})`;
}

/**
 * SDK middleware for one call: times the request and records its outcome under
 * `key`. Pass it through `api.withMiddleware(...)`; the SDK middleware itself
 * cannot see which method made the request, so the caller names it.
 */
export function recordCall(key: string, label: string): Middleware {
  let started = 0;
  const finish = (url: string, init: RequestInit, status: number | null) =>
    store({
      key,
      label,
      method: (init.method ?? 'GET').toUpperCase(),
      url,
      status,
      durationMs: Math.max(0, Math.round(performance.now() - started)),
      at: new Date(),
    });
  return {
    pre: async () => {
      started = performance.now();
    },
    post: async ({ url, init, response }) => {
      finish(url, init, response.status);
    },
    onError: async ({ url, init, response }) => {
      finish(url, init, response?.status ?? null);
    },
  };
}

export function latestCall(key: string): CallRecord | undefined {
  return latest.get(key);
}

export function clearCallLog(): void {
  latest.clear();
  listeners.forEach((l) => l());
}

function subscribe(listener: () => void) {
  listeners.add(listener);
  return () => listeners.delete(listener);
}

/** The latest record for `key`, re-rendering when a new one arrives. */
export function useLatestCall(key: string): CallRecord | undefined {
  return useSyncExternalStore(subscribe, () => latest.get(key));
}
