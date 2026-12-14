/* tslint:disable */
/* eslint-disable */
// Typed error access (vulnfeed-sdk, SPEC-002 section 4.6a). Generated from
// codegen/templates/typescript-fetch/problem.mustache; do not edit.
// Import it as @d-bryan/vulnfeed-sdk-fetch/dist/problem.js.
import type { ErrorModel } from './models/ErrorModel.js';
import { ErrorModelFromJSON } from './models/ErrorModel.js';

/** The HTTP status of a failed call and, when the body is a problem document, its ErrorModel. */
export interface Problem {
    status: number;
    error?: ErrorModel;
}

/**
 * Turns the error a failed call throws into its status and ErrorModel, for any
 * status, declared or not. Anything that is not a response error is rethrown.
 */
export async function toProblem(e: unknown): Promise<Problem> {
    const response = (e instanceof Error && e.name === 'ResponseError') ? (e as { response?: unknown }).response : undefined;
    if (!(response instanceof Response)) {
        throw e;
    }
    const status = response.status;
    let body: unknown;
    try {
        body = JSON.parse(await response.clone().text());
    } catch {
        return { status };
    }
    if (body === null || typeof body !== 'object' || Array.isArray(body)) {
        return { status };
    }
    return { status, error: ErrorModelFromJSON(body) };
}
