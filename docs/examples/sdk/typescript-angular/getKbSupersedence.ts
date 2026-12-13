// Exposes how many updates supersede one KB.
import { Component, inject } from '@angular/core';
import { AsyncPipe } from '@angular/common';
import { map } from 'rxjs';
import { MsrcService } from '@d-bryan/vulnfeed-sdk-angular';

@Component({
  selector: 'app-get-kb-supersedence',
  imports: [AsyncPipe],
  template: '{{ count$ | async }}',
})
export class GetKbSupersedenceComponent {
  readonly count$ = inject(MsrcService)
    .getKbSupersedence('4503327')
    .pipe(map((kb) => kb.supersededBy.kbIds?.length ?? 0));
}
