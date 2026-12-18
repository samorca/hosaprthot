import { apiClient } from "@/api/client";

import type {
  SensitiveStaffProfile,
  StaffActivityEntry,
  StaffDirectoryEntry,
  StaffDocument,
  StaffProfile,
} from "@/features/staffprofiles/types";

export interface StaffPageMeta {
  page: number;
  page_size: number;
  total_items: number;
  total_pages: number;
  has_next: boolean;
  has_previous: boolean;
}

function staffPath(organizationId: string, userId = ""): string {
  const base = `/api/v1/organizations/${encodeURIComponent(organizationId)}/staff`;
  return userId ? `${base}/${encodeURIComponent(userId)}` : base;
}

export const staffProfilesApi = {
  list(
    organizationId: string,
    page: number,
  ): Promise<{ data: StaffDirectoryEntry[]; meta: StaffPageMeta }> {
    return apiClient.getWithMeta<StaffDirectoryEntry[], StaffPageMeta>(
      staffPath(organizationId),
      { query: { page, page_size: 25 } },
    );
  },

  getProfile(organizationId: string, userId: string): Promise<StaffProfile> {
    return apiClient.get(`${staffPath(organizationId, userId)}/profile`);
  },

  saveProfile(
    organizationId: string,
    userId: string,
    input: Pick<
      StaffProfile,
      | "employee_number"
      | "job_title"
      | "department"
      | "employment_type"
      | "employment_status"
      | "hired_on"
    >,
  ): Promise<StaffProfile> {
    return apiClient.put(`${staffPath(organizationId, userId)}/profile`, {
      ...input,
      hired_on: input.hired_on ? `${input.hired_on}T00:00:00Z` : undefined,
    });
  },

  getSensitive(organizationId: string, userId: string): Promise<SensitiveStaffProfile> {
    return apiClient.get(`${staffPath(organizationId, userId)}/sensitive-profile`);
  },

  saveSensitive(
    organizationId: string,
    userId: string,
    input: SensitiveStaffProfile,
  ): Promise<void> {
    return apiClient.put(`${staffPath(organizationId, userId)}/sensitive-profile`, {
      ...input,
      government_id: {
        ...input.government_id,
        expires_on: input.government_id.expires_on
          ? `${input.government_id.expires_on}T00:00:00Z`
          : undefined,
      },
    });
  },

  getPhoto(organizationId: string, userId: string): Promise<Blob> {
    return apiClient.getBlob(`${staffPath(organizationId, userId)}/photo`)
      .then((result) => result.data);
  },

  uploadPhoto(organizationId: string, userId: string, file: File): Promise<void> {
    const form = new FormData();
    form.append("photo", file);
    return apiClient.put(`${staffPath(organizationId, userId)}/photo`, form);
  },

  deletePhoto(organizationId: string, userId: string): Promise<void> {
    return apiClient.delete(`${staffPath(organizationId, userId)}/photo`);
  },

  listDocuments(organizationId: string, userId: string): Promise<StaffDocument[]> {
    return apiClient.get(`${staffPath(organizationId, userId)}/documents`);
  },

  uploadDocument(
    organizationId: string,
    userId: string,
    documentType: StaffDocument["document_type"],
    file: File,
    expiresOn: string,
  ): Promise<StaffDocument> {
    const form = new FormData();
    form.append("document_type", documentType);
    if (expiresOn) form.append("expires_on", expiresOn);
    form.append("document", file);
    return apiClient.post(`${staffPath(organizationId, userId)}/documents`, form);
  },

  downloadDocument(
    organizationId: string,
    userId: string,
    documentId: string,
  ): Promise<Blob> {
    return apiClient.getBlob(
      `${staffPath(organizationId, userId)}/documents/${encodeURIComponent(documentId)}`,
    ).then((result) => result.data);
  },

  deleteDocument(
    organizationId: string,
    userId: string,
    documentId: string,
  ): Promise<void> {
    return apiClient.delete(
      `${staffPath(organizationId, userId)}/documents/${encodeURIComponent(documentId)}`,
    );
  },

  listActivity(
    organizationId: string,
    userId: string,
    page: number,
  ): Promise<{ data: StaffActivityEntry[]; meta: StaffPageMeta }> {
    return apiClient.getWithMeta<StaffActivityEntry[], StaffPageMeta>(
      `${staffPath(organizationId, userId)}/activity`,
      { query: { page, page_size: 25 } },
    );
  },
};
