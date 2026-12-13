// Exposes how many Debian 12 definitions name one CVE.
import { Component, inject } from '@angular/core';
import { AsyncPipe } from '@angular/common';
import { map } from 'rxjs';
import { OvalService } from '@d-bryan/vulnfeed-sdk-angular';

@Component({
  selector: 'app-list-oval-by-cve',
  imports: [AsyncPipe],
  template: '{{ count$ | async }}',
})
export class ListOvalByCveComponent {
  readonly count$ = inject(OvalService)
    .listOvalByCve('debian', '12', 'CVE-2024-6387')
    .pipe(map((res) => res.definitions?.length ?? 0));
}
