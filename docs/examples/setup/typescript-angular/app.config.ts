// Provides the SDK's services app-wide: an HttpClient on fetch, and the server's base URL.
import { ApplicationConfig } from '@angular/core';
import { provideHttpClient, withFetch } from '@angular/common/http';
import { BASE_PATH } from '@d-bryan/vulnfeed-sdk-angular';

export const appConfig: ApplicationConfig = {
  providers: [provideHttpClient(withFetch()), { provide: BASE_PATH, useValue: 'http://127.0.0.1:8080' }],
};
