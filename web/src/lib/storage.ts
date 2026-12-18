const STORAGE_NAMESPACE =
  "goldcrownintl";

const LEGACY_STORAGE_NAMESPACE =
  "goldcrownroyal";

export type StorageScope =
  | "local"
  | "session";

export interface StorageOptions {
  scope?: StorageScope;
}

/**
 * Keys intentionally approved for browser persistence.
 *
 * Keep this list limited to non-sensitive UI state.
 */
export type StorageKey =
  | "selected-property-id"
  | "sidebar-collapsed"
  | "theme"
  | "reporting-period";

/**
 * Provides safe, namespaced browser storage.
 *
 * Do not use this helper for:
 *
 *   - passwords
 *   - access tokens
 *   - refresh tokens
 *   - session secrets
 *   - payment credentials
 *   - provider credentials
 */
export class BrowserStorage {
  private readonly scope:
    StorageScope;

  constructor(
    options: StorageOptions = {},
  ) {
    this.scope =
      options.scope ?? "local";
  }

  /**
   * Reads and parses a stored JSON value.
   *
   * Missing, malformed, or inaccessible values return null.
   */
  get<T>(
    key: StorageKey,
  ): T | null {
    const storage =
      this.getStorage();

    if (!storage) {
      return null;
    }

    try {
      const currentKey =
        namespacedKey(key);

      const value =
        storage.getItem(
          currentKey,
        ) ??
        storage.getItem(
          `${LEGACY_STORAGE_NAMESPACE}:${key}`,
        );

      if (value === null) {
        return null;
      }

      const parsed =
        JSON.parse(value) as T;

      if (
        storage.getItem(currentKey) === null
      ) {
        try {
          storage.setItem(
            currentKey,
            value,
          );
          storage.removeItem(
            `${LEGACY_STORAGE_NAMESPACE}:${key}`,
          );
        } catch {
          // The existing value is still usable if migration is blocked.
        }
      }

      return parsed;
    } catch {
      // Storage can fail because of browser privacy policies, quota/security
      // restrictions, or malformed values from an older application version.
      return null;
    }
  }

  /**
   * Stores a JSON-serializable non-sensitive value.
   */
  set<T>(
    key: StorageKey,
    value: T,
  ): boolean {
    const storage =
      this.getStorage();

    if (!storage) {
      return false;
    }

    try {
      storage.setItem(
        namespacedKey(key),
        JSON.stringify(value),
      );
      storage.removeItem(
        `${LEGACY_STORAGE_NAMESPACE}:${key}`,
      );

      return true;
    } catch {
      return false;
    }
  }

  /**
   * Removes one Gold Crown International Hotel value.
   */
  remove(
    key: StorageKey,
  ): boolean {
    const storage =
      this.getStorage();

    if (!storage) {
      return false;
    }

    try {
      storage.removeItem(
        namespacedKey(key),
      );
      storage.removeItem(
        `${LEGACY_STORAGE_NAMESPACE}:${key}`,
      );

      return true;
    } catch {
      return false;
    }
  }

  /**
   * Reports whether a key currently exists.
   */
  has(
    key: StorageKey,
  ): boolean {
    const storage =
      this.getStorage();

    if (!storage) {
      return false;
    }

    try {
      return (
        storage.getItem(
          namespacedKey(key),
        ) !== null ||
        storage.getItem(
          `${LEGACY_STORAGE_NAMESPACE}:${key}`,
        ) !== null
      );
    } catch {
      return false;
    }
  }

  /**
   * Removes all keys belonging to Gold Crown International Hotel while preserving storage
   * belonging to unrelated applications on the same origin.
   */
  clearApplicationData(): void {
    const storage =
      this.getStorage();

    if (!storage) {
      return;
    }

    try {
      const keysToRemove:
        string[] = [];

      for (
        let index = 0;
        index < storage.length;
        index += 1
      ) {
        const key =
          storage.key(index);

        if (
          key?.startsWith(`${STORAGE_NAMESPACE}:`) ||
          key?.startsWith(`${LEGACY_STORAGE_NAMESPACE}:`)
        ) {
          keysToRemove.push(
            key,
          );
        }
      }

      for (
        const key
        of keysToRemove
      ) {
        storage.removeItem(key);
      }
    } catch {
      // Storage cleanup is best effort. Application startup must not fail
      // solely because browser storage is unavailable.
    }
  }

  private getStorage():
    Storage | null {
    if (
      typeof window ===
      "undefined"
    ) {
      return null;
    }

    try {
      return this.scope ===
        "session"
        ? window.sessionStorage
        : window.localStorage;
    } catch {
      return null;
    }
  }
}

/**
 * Long-lived non-sensitive browser preferences.
 */
export const localStorage =
  new BrowserStorage({
    scope: "local",
  });

/**
 * Browser-tab-scoped non-sensitive state.
 */
export const sessionStorage =
  new BrowserStorage({
    scope: "session",
  });

export function namespacedKey(
  key: StorageKey,
): string {
  return `${STORAGE_NAMESPACE}:${key}`;
}

/**
 * Stores the currently selected property.
 *
 * Property selection is UI state, not authorization state. The backend must
 * independently authorize every property request.
 */
export function setSelectedPropertyId(
  propertyId: string | null,
): void {
  const normalized =
    propertyId?.trim();

  if (!normalized) {
    localStorage.remove(
      "selected-property-id",
    );

    return;
  }

  localStorage.set(
    "selected-property-id",
    normalized,
  );
}

export function getSelectedPropertyId():
  string | null {
  const value =
    localStorage.get<unknown>(
      "selected-property-id",
    );

  if (
    typeof value !== "string"
  ) {
    return null;
  }

  const normalized =
    value.trim();

  return normalized || null;
}

export function setSidebarCollapsed(
  collapsed: boolean,
): void {
  localStorage.set(
    "sidebar-collapsed",
    collapsed,
  );
}

export function getSidebarCollapsed():
  boolean {
  return (
    localStorage.get<boolean>(
      "sidebar-collapsed",
    ) ?? false
  );
}

export type ThemePreference =
  | "light"
  | "dark"
  | "system";

export function setThemePreference(
  theme: ThemePreference,
): void {
  localStorage.set(
    "theme",
    theme,
  );
}

export function getThemePreference():
  ThemePreference {
  const value =
    localStorage.get<unknown>(
      "theme",
    );

  switch (value) {
    case "light":
    case "dark":
    case "system":
      return value;

    default:
      return "system";
  }
}
