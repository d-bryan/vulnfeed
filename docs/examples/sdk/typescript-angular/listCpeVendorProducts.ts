// Exposes the first CPE vendor on a page of five, and the next cursor.
import { Component, inject } from '@angular/core';
import { AsyncPipe } from '@angular/common';
import { map } from 'rxjs';
import { CpeService } from '@d-bryan/vulnfeed-sdk-angular';

@Component({
  selector: 'app-list-cpe-vendor-products',
  imports: [AsyncPipe],
  template: '{{ page$ | async }}',
})
export class ListCpeVendorProductsComponent {
  readonly page$ = inject(CpeService)
    .listCpeVendorProducts(5)
    .pipe(map((page) => [page.items?.[0]?.vendor, page.nextCursor].join(' ')));
}
