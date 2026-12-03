// Exposes the first CVE ID on a page of five, and the next cursor.
import { Component, inject } from '@angular/core';
import { AsyncPipe } from '@angular/common';
import { map } from 'rxjs';
import { CveService } from '@d-bryan/vulnfeed-sdk-angular';

@Component({
  selector: 'app-list-cve-ids',
  imports: [AsyncPipe],
  template: '{{ page$ | async }}',
})
export class ListCveIdsComponent {
  readonly page$ = inject(CveService)
    .listCveIds(undefined, 5)
    .pipe(map((page) => [page.items?.[0], page.nextCursor].join(' ')));
}
