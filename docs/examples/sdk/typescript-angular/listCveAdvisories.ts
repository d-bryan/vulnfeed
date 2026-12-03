// Exposes the first Cisco advisory ID on a page of five, and the next cursor.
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
      map((page) => [page.items?.[0]?.advisoryId, page.nextCursor].join(' ')),
    );
}
