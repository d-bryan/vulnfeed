// Exposes the first Debian 12 advisory ID, and the next cursor.
import { Component, inject } from '@angular/core';
import { AsyncPipe } from '@angular/common';
import { map } from 'rxjs';
import { OvalService } from '@d-bryan/vulnfeed-sdk-angular';

@Component({
  selector: 'app-list-oval-advisories',
  imports: [AsyncPipe],
  template: '{{ page$ | async }}',
})
export class ListOvalAdvisoriesComponent {
  readonly page$ = inject(OvalService)
    .listOvalAdvisories('debian', '12', 5)
    .pipe(
      map(({ items, nextCursor }) =>
        [items?.[0]?.advisoryId, nextCursor].join(' '),
      ),
    );
}
