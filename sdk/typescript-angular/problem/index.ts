// Typed error access (vulnfeed-sdk, SPEC-002 section 4.6a). Generated from
// codegen/templates/typescript-angular/problem.mustache; do not edit.
// A secondary entry point: import it as @d-bryan/vulnfeed-sdk-angular/problem.
import { HttpErrorResponse } from '@angular/common/http';
import { ErrorModel } from '@d-bryan/vulnfeed-sdk-angular';

/** The HTTP status of a failed call and, when the body is a problem document, its ErrorModel. */
export interface Problem {
    status: number;
    error?: ErrorModel;
}

/** Turns an HttpErrorResponse into its status and ErrorModel, for any status, declared or not. */
export function toProblem(e: HttpErrorResponse): Problem {
    let body: unknown = e.error;
    if (typeof body === 'string') {
        try {
            body = JSON.parse(body);
        } catch {
            return { status: e.status };
        }
    }
    if (body === null || typeof body !== 'object' || Array.isArray(body)) {
        return { status: e.status };
    }
    return { status: e.status, error: body as ErrorModel };
}
