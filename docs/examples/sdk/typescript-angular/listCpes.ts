// Exposes the first golang/go CPE URI on a page of five, and the next cursor.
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
    .pipe(map((page) => [page.items?.[0]?.uri, page.nextCursor].join(' ')));
}
