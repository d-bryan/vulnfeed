// Exposes the URI of the best match for a title.
import { Component, inject } from '@angular/core';
import { AsyncPipe } from '@angular/common';
import { map } from 'rxjs';
import { CpeService } from '@d-bryan/vulnfeed-sdk-angular';

@Component({
  selector: 'app-search-cpes',
  imports: [AsyncPipe],
  template: '{{ uri$ | async }}',
})
export class SearchCpesComponent {
  readonly uri$ = inject(CpeService)
    .searchCpes('Go Programming Language', 3)
    .pipe(map((result) => result.matches?.[0]?.uri));
}
