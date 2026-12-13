// Exposes how many of two CVE IDs the server knows.
import { Component, inject } from '@angular/core';
import { AsyncPipe } from '@angular/common';
import { map } from 'rxjs';
import { CveService } from '@d-bryan/vulnfeed-sdk-angular';

@Component({
  selector: 'app-get-cves-batch',
  imports: [AsyncPipe],
  template: '{{ count$ | async }}',
})
export class GetCvesBatchComponent {
  readonly count$ = inject(CveService)
    .getCvesBatch({ cveIds: ['CVE-2024-3400', 'CVE-2024-3094'] })
    .pipe(map((batch) => batch.cves?.length ?? 0));
}
