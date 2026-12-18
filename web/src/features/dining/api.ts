import { apiClient } from "@/api/client";
import { apiUrl } from "@/app/config";

export interface MenuItem {
  id: string;
  property_id: string;
  name: string;
  category: string;
  description: string;
  allergens: string;
  currency: string;
  price_minor: number;
  available: boolean;
  has_photo: boolean;
  updated_at: string;
}

export interface MenuInput {
  name: string;
  category: string;
  description: string;
  allergens: string;
  currency: string;
  price_minor: number;
  available: boolean;
}

interface MenuPage {
  items: MenuItem[];
  hasNext: boolean;
}

function staffPath(propertyId: string): string {
  return `/api/v1/properties/${encodeURIComponent(propertyId)}/menu`;
}

function publicPath(slug: string): string {
  return `/api/v1/public/properties/${encodeURIComponent(slug)}/menu`;
}

function itemPath(base: string, id: string): string {
  return `${base}/${encodeURIComponent(id)}`;
}

function isMenuItem(value: unknown): value is MenuItem {
  if (!isRecord(value)) return false;
  const item = value;
  return ["id", "property_id", "name", "category", "description", "allergens", "currency", "updated_at"]
    .every((field) => typeof item[field] === "string") &&
    typeof item.currency === "string" && /^[A-Z]{3}$/.test(item.currency) &&
    typeof item.price_minor === "number" && Number.isSafeInteger(item.price_minor) && item.price_minor >= 0 &&
    typeof item.available === "boolean" && typeof item.has_photo === "boolean";
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

function requireMenuItem(value: unknown): MenuItem {
  if (!isMenuItem(value)) throw new Error("The menu response was invalid. Please try again.");
  return value;
}

async function list(base: string, page: number, signal?: AbortSignal): Promise<MenuPage> {
  const result = await apiClient.getWithMeta<unknown, unknown>(base, {
    query: { page, page_size: 20 }, signal,
  });
  if (!Array.isArray(result.data) || !result.meta || typeof result.meta !== "object" ||
      !("has_next" in result.meta) || typeof result.meta.has_next !== "boolean") {
    throw new Error("The menu response was invalid. Please try again.");
  }
  return { items: result.data.map(requireMenuItem), hasNext: result.meta.has_next };
}

export const diningApi = {
  publicList: (slug: string, page: number, signal?: AbortSignal) => list(publicPath(slug), page, signal),
  list: (propertyId: string, page: number, signal?: AbortSignal) => list(staffPath(propertyId), page, signal),
  async create(propertyId: string, input: MenuInput): Promise<MenuItem> {
    return requireMenuItem(await apiClient.post<unknown, MenuInput>(staffPath(propertyId), input));
  },
  async update(propertyId: string, id: string, input: MenuInput): Promise<MenuItem> {
    return requireMenuItem(await apiClient.put<unknown, MenuInput>(itemPath(staffPath(propertyId), id), input));
  },
  async archive(propertyId: string, id: string): Promise<void> {
    await apiClient.post<void, Record<string, never>>(`${itemPath(staffPath(propertyId), id)}/archive`, {});
  },
  async uploadPhoto(propertyId: string, id: string, file: File): Promise<MenuItem> {
    const body = new FormData();
    body.append("image", file);
    return requireMenuItem(await apiClient.post<unknown, FormData>(`${itemPath(staffPath(propertyId), id)}/photo`, body));
  },
  publicPhoto: (slug: string, item: MenuItem) =>
    apiUrl(`${itemPath(publicPath(slug), item.id)}/photo?v=${encodeURIComponent(item.updated_at)}`),
  staffPhoto: (propertyId: string, item: MenuItem) =>
    apiUrl(`${itemPath(staffPath(propertyId), item.id)}/photo?v=${encodeURIComponent(item.updated_at)}`),
};
