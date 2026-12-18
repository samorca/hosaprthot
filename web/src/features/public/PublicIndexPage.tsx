import {
  HomePage,
} from "@/features/public/HomePage";

import {
  PublicPropertyPage,
} from "@/features/public/PublicPropertyPage";

import {
  getHostPropertySlug,
} from "@/features/public/routing";

export function PublicIndexPage() {
  const propertySlug = getHostPropertySlug();
  return propertySlug
    ? <PublicPropertyPage propertySlug={propertySlug} />
    : <HomePage />;
}
