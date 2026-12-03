// Exposes the first golang/go CPE URI and the next cursor.
import { Component, inject } from '@angular/core';
import { AsyncPipe } from '@angular/common';
import { map } from 'rxjs';
import { CpeService } from '@d-bryan/vulnfeed-sdk-angular';

@Component({
  selector: 'app-list-cpes',
  imports: [AsyncPipe],
  template: '{{ page$ | async }}',
})
export class ListCpesComponent {
  readonly page$ = inject(CpeService)
    .listCpes('golang', 'go', 5)
    .pipe(
      map(({ items, nextCursor }) =>
        [items?.[0]?.uri, nextCursor].join(' '),
      ),
    );
}
