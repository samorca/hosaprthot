/// <reference types="vite/client" />

interface ImportMetaEnv {
  /**
   * Optional browser-facing API base URL.
   *
   * Leave empty during normal local Vite development to use the reverse
   * proxy configured in vite.config.ts.
   *
   * Example production value:
   *
   *   https://api.example.com
   */
  readonly VITE_API_BASE_URL?: string;

  /**
   * Public property and rate-plan identifiers used by the guest booking
   * website. These identifiers are public; never place credentials here.
   */
  readonly VITE_PUBLIC_ORGANIZATION_SLUG?: string;
  readonly VITE_DEMO_MODE?: string;

  /**
   * Human-readable application name displayed in the frontend.
   */
  readonly VITE_APP_NAME?: string;

  /**
   * Build/release identifier exposed to the frontend.
   *
   * This must never contain a secret.
   */
  readonly VITE_APP_VERSION?: string;

  /**
   * Runtime environment label.
   *
   * Expected values:
   *
   *   development
   *   test
   *   staging
   *   production
   */
  readonly VITE_APP_ENV?: string;
}

interface ImportMeta {
  readonly env: ImportMetaEnv;
}
