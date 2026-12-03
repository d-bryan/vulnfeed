// Exposes the first Debian 12 openssl definition and the cursor.
import { Component, inject } from '@angular/core';
import { AsyncPipe } from '@angular/common';
import { map } from 'rxjs';
import { OvalService } from '@d-bryan/vulnfeed-sdk-angular';

@Component({
  selector: 'app-list-oval-by-package',
  imports: [AsyncPipe],
  template: '{{ page$ | async }}',
})
export class ListOvalByPackageComponent {
  readonly page$ = inject(OvalService)
    .listOvalByPackage('debian', '12', 'openssl', undefined, 5)
    .pipe(
      map(({ items, nextCursor }) =>
        [items?.[0]?.definitionId, nextCursor].join(' '),
      ),
    );
}
