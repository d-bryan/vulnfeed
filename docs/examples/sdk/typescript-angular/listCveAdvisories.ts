// Exposes the first Cisco advisory ID and the next cursor.
import { Component, inject } from '@angular/core';
import { AsyncPipe } from '@angular/common';
import { map } from 'rxjs';
import { CveService } from '@d-bryan/vulnfeed-sdk-angular';

@Component({
  selector: 'app-list-cve-advisories',
  imports: [AsyncPipe],
  template: '{{ page$ | async }}',
})
export class ListCveAdvisoriesComponent {
  readonly page$ = inject(CveService)
    .listCveAdvisories('cisco', 5)
    .pipe(
      map(({ items, nextCursor }) =>
        [items?.[0]?.advisoryId, nextCursor].join(' '),
      ),
    );
}
