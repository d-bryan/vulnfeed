// Exposes how many sources the server reports.
import { Component, inject } from '@angular/core';
import { AsyncPipe } from '@angular/common';
import { map } from 'rxjs';
import { MetaService } from '@d-bryan/vulnfeed-sdk-angular';

@Component({
  selector: 'app-list-sources',
  imports: [AsyncPipe],
  template: '{{ count$ | async }}',
})
export class ListSourcesComponent {
  readonly count$ = inject(MetaService)
    .listSources()
    .pipe(map((sources) => sources.items?.length ?? 0));
}
