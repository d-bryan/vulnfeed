// Exposes the first CVE ID matching PAN-OS, and the next cursor.
import { Component, inject } from '@angular/core';
import { AsyncPipe } from '@angular/common';
import { map } from 'rxjs';
import { CveService } from '@d-bryan/vulnfeed-sdk-angular';

@Component({
  selector: 'app-list-cves-by-cpe',
  imports: [AsyncPipe],
  template: '{{ page$ | async }}',
})
export class ListCvesByCpeComponent {
  readonly page$ = inject(CveService)
    .listCvesByCpe('cpe:/a:paloaltonetworks:pan-os', 1)
    .pipe(map((page) => [page.items?.[0]?.cveId, page.nextCursor].join(' ')));
}
