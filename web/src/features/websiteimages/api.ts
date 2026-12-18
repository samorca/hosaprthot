import { apiClient } from "@/api/client";
import { apiUrl } from "@/app/config";

export type WebsiteImageSection = "hero" | "rooms" | "dining" | "events" | "spa";

export interface WebsiteImage {
  id: string;
  section: WebsiteImageSection;
  alt_text: string;
  created_at: string;
}

export interface ImageOrganization {
  id: string;
  name: string;
  slug: string;
}

interface ImagePage {
  page: number;
  page_size: number;
  has_next: boolean;
}

export const imageSections: { value: WebsiteImageSection; label: string }[] = [
  { value: "hero", label: "Homepage hero" },
  { value: "rooms", label: "Rooms and apartments (shared gallery)" },
  { value: "dining", label: "Dining and bars" },
  { value: "events", label: "Pool, events and entertainment (shared gallery)" },
  { value: "spa", label: "Spa and wellness" },
];

function publicBase(slug: string): string {
  return `/api/v1/public/organizations/${encodeURIComponent(slug)}/website-images`;
}

function manageBase(organizationId: string): string {
  return `/api/v1/organizations/${encodeURIComponent(organizationId)}/website-images`;
}

export function websiteImageUrl(slug: string, id: string): string {
  return apiUrl(`${publicBase(slug)}/${encodeURIComponent(id)}`);
}

export const websiteImagesApi = {
  organizations(): Promise<ImageOrganization[]> {
    return apiClient.get("/api/v1/website-images/organizations");
  },
  publicList(slug: string, section: WebsiteImageSection, page: number, signal?: AbortSignal) {
    return apiClient.getWithMeta<WebsiteImage[], ImagePage>(publicBase(slug), {
      query: { section, page, page_size: 20 }, signal,
    });
  },
  list(organizationId: string, section: WebsiteImageSection, page: number, signal?: AbortSignal) {
    return apiClient.getWithMeta<WebsiteImage[], ImagePage>(manageBase(organizationId), {
      query: { section, page, page_size: 12 }, signal,
    });
  },
  upload(organizationId: string, section: WebsiteImageSection, altText: string, file: File): Promise<WebsiteImage> {
    const body = new FormData();
    body.append("section", section);
    body.append("alt_text", altText);
    body.append("image", file);
    return apiClient.post(manageBase(organizationId), body);
  },
  delete(organizationId: string, imageId: string): Promise<void> {
    return apiClient.delete(`${manageBase(organizationId)}/${encodeURIComponent(imageId)}`);
  },
};
