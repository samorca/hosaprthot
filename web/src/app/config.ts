export type AppEnvironment =
  | "development"
  | "test"
  | "staging"
  | "production";

export interface AppConfig {
  name: string;
  version: string;
  environment: AppEnvironment;

  /**
   * Base URL for requests to the Gold Crown International Hotel API.
   *
   * An empty string means same-origin requests, which is preferred during
   * local development because Vite proxies /api, /healthz, and /readyz to
   * the local Go API.
   */
  apiBaseUrl: string;

  publicOrganizationSlug: string;

  isDemo: boolean;

  isDevelopment: boolean;
  isTest: boolean;
  isStaging: boolean;
  isProduction: boolean;
}

const DEFAULT_NAME = "Gold Crown Intl";
const DEFAULT_VERSION = "dev";
const DEFAULT_ENVIRONMENT: AppEnvironment = "development";

function normalizeString(
  value: string | undefined,
  fallback: string,
): string {
  const normalized = value?.trim();

  return normalized || fallback;
}

function normalizeEnvironment(
  value: string | undefined,
): AppEnvironment {
  switch (value?.trim().toLowerCase()) {
    case "test":
      return "test";

    case "staging":
      return "staging";

    case "production":
      return "production";

    case "development":
    case undefined:
    case "":
      return "development";

    default:
      throw new Error(
        `Unsupported VITE_APP_ENV value: ${value}`,
      );
  }
}

function normalizeApiBaseUrl(
  value: string | undefined,
): string {
  const normalized = value?.trim();

  if (!normalized) {
    return "";
  }

  // Keep API URL joining predictable by removing trailing slashes.
  return normalized.replace(/\/+$/, "");
}

function createAppConfig(): AppConfig {
  const environment = normalizeEnvironment(
    import.meta.env.VITE_APP_ENV,
  );

  return Object.freeze({
    name: normalizeString(
      import.meta.env.VITE_APP_NAME,
      DEFAULT_NAME,
    ),

    version: normalizeString(
      import.meta.env.VITE_APP_VERSION,
      DEFAULT_VERSION,
    ),

    environment,

    apiBaseUrl: normalizeApiBaseUrl(
      import.meta.env.VITE_API_BASE_URL,
    ),

    publicOrganizationSlug: normalizeString(
      import.meta.env.VITE_PUBLIC_ORGANIZATION_SLUG,
      "gold-crown-intl",
    ),

    isDemo: import.meta.env.VITE_DEMO_MODE === "true",

    isDevelopment:
      environment === "development",

    isTest:
      environment === "test",

    isStaging:
      environment === "staging",

    isProduction:
      environment === "production",
  });
}

/**
 * Browser-safe Gold Crown International Hotel application configuration.
 *
 * Anything available here must be treated as public because Vite exposes
 * VITE_* variables to browser JavaScript.
 */
export const appConfig: AppConfig =
  createAppConfig();

/**
 * Builds a URL pointing at the Gold Crown International Hotel backend.
 *
 * Examples:
 *
 *   apiUrl("/api/v1")
 *
 * Local Vite development:
 *
 *   /api/v1
 *
 * With:
 *
 *   VITE_API_BASE_URL=https://api.example.com
 *
 * the result becomes:
 *
 *   https://api.example.com/api/v1
 */
export function apiUrl(path: string): string {
  const normalizedPath =
    path.startsWith("/")
      ? path
      : `/${path}`;

  return `${appConfig.apiBaseUrl}${normalizedPath}`;
}
