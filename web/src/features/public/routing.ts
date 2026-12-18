const NON_PROPERTY_SUBDOMAINS = new Set([
  "api",
  "book",
  "www",
]);

export function getHostPropertySlug(
  hostname = window.location.hostname,
): string | undefined {
  const labels = hostname.toLowerCase().split(".");
  const subdomain = labels[0];
  if (
    labels.length < 3 ||
    !subdomain ||
    NON_PROPERTY_SUBDOMAINS.has(subdomain) ||
    subdomain === "localhost" ||
    /^\d+(?:\.\d+){3}$/.test(hostname)
  ) {
    return undefined;
  }
  return subdomain;
}

export function resolvePropertySlug(
  routeSlug?: string,
  searchParams?: URLSearchParams,
): string | undefined {
  if (searchParams?.get("scope") === "group") {
    return undefined;
  }
  return (
    routeSlug?.trim() ||
    searchParams?.get("property_slug")?.trim() ||
    getHostPropertySlug()
  );
}

export function publicBranchPath(
  path: string,
  propertySlug?: string,
): string {
  const normalizedPath = path.startsWith("/")
    ? path
    : `/${path}`;
  if (!propertySlug) {
    return normalizedPath;
  }
  return `/${encodeURIComponent(propertySlug)}${normalizedPath}`;
}
