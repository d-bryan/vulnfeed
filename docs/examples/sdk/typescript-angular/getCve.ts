// Exposes how many NVD records the server holds for one CVE.
import { Component, inject } from '@angular/core';
import { AsyncPipe } from '@angular/common';
import { map } from 'rxjs';
import { CveService } from '@d-bryan/vulnfeed-sdk-angular';

@Component({
  selector: 'app-get-cve',
  imports: [AsyncPipe],
  template: '{{ count$ | async }}',
})
export class GetCveComponent {
  readonly count$ = inject(CveService)
    .getCve('CVE-2024-3400')
    .pipe(map((cve) => cve.nvd?.length ?? 0));
}
