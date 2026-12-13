// Exposes the first CVE ID and the next cursor.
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
    .pipe(
      map(({ items, nextCursor }) =>
        [items?.[0], nextCursor].join(' '),
      ),
    );
}
