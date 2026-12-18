import {
  apiClient,
} from "@/api/client";

import type {
  PageMeta,
} from "@/types/api";

import type {
  Organization,
  OrganizationInput,
  OrganizationMember,
  OrganizationProperty,
  OrganizationRole,
  PropertyRole,
  BranchCreateInput,
  Brand,
  BrandInput,
  BrandOperationalReport,
  BrandFinancialReport,
  GroupOperationalReport,
} from "@/features/organizations/types";

const basePath = "/api/v1/organizations";

export const organizationsApi = {
  list(signal?: AbortSignal): Promise<Organization[]> {
    return apiClient.get(basePath, { signal });
  },

  create(
    input: OrganizationInput,
    signal?: AbortSignal,
  ): Promise<Organization> {
    return apiClient.post(basePath, input, { signal });
  },

  get(
    organizationId: string,
    signal?: AbortSignal,
  ): Promise<Organization> {
    return apiClient.get(organizationPath(organizationId), { signal });
  },

  update(
    organizationId: string,
    input: OrganizationInput,
    signal?: AbortSignal,
  ): Promise<Organization> {
    return apiClient.put(organizationPath(organizationId), input, { signal });
  },

  async listProperties(
    organizationId: string,
    page: number,
    pageSize: number,
    signal?: AbortSignal,
  ): Promise<{
    properties: OrganizationProperty[];
    meta: PageMeta;
  }> {
    const result = await apiClient.getWithMeta<
      OrganizationProperty[],
      PageMeta
    >(`${organizationPath(organizationId)}/properties`, {
      signal,
      query: {
        page,
        page_size: pageSize,
      },
    });
    return { properties: result.data, meta: result.meta };
  },

  createBranch(
    organizationId: string,
    input: BranchCreateInput,
  ): Promise<OrganizationProperty> {
    return apiClient.post(
      `${organizationPath(organizationId)}/properties/create`,
      input,
    );
  },

  listBrands(
    organizationId: string,
    signal?: AbortSignal,
  ): Promise<Brand[]> {
    return apiClient.get(`${organizationPath(organizationId)}/brands`, { signal });
  },

  createBrand(
    organizationId: string,
    input: BrandInput,
  ): Promise<Brand> {
    return apiClient.post(`${organizationPath(organizationId)}/brands`, input);
  },

  updateBrand(
    organizationId: string,
    brandId: string,
    input: BrandInput,
  ): Promise<Brand> {
    return apiClient.put(brandPath(organizationId, brandId), input);
  },

  assignPropertyToBrand(
    organizationId: string,
    brandId: string,
    propertyId: string,
  ): Promise<void> {
    return apiClient.post(`${brandPath(organizationId, brandId)}/properties`, {
      property_id: propertyId,
    });
  },

  unassignPropertyFromBrand(
    organizationId: string,
    brandId: string,
    propertyId: string,
  ): Promise<void> {
    return apiClient.delete(
      `${brandPath(organizationId, brandId)}/properties/${encodeURIComponent(propertyId)}`,
    );
  },

  getBrandOperationalReport(
    organizationId: string,
    brandId: string,
    from: string,
    to: string,
    signal?: AbortSignal,
  ): Promise<BrandOperationalReport> {
    return apiClient.get(`${brandPath(organizationId, brandId)}/reports/operational`, {
      signal,
      query: { from, to },
    });
  },

  getGroupOperationalReport(
    organizationId: string,
    from: string,
    to: string,
    signal?: AbortSignal,
  ): Promise<GroupOperationalReport> {
    return apiClient.get(
      `${organizationPath(organizationId)}/reports/operational`,
      { signal, query: { from, to } },
    );
  },

  getBrandFinancialReport(
    organizationId: string,
    brandId: string,
    from: string,
    to: string,
    signal?: AbortSignal,
  ): Promise<BrandFinancialReport> {
    return apiClient.get(`${brandPath(organizationId, brandId)}/reports/financial`, {
      signal,
      query: { from, to },
    });
  },

  linkProperty(
    organizationId: string,
    propertyId: string,
  ): Promise<void> {
    return apiClient.post(
      `${organizationPath(organizationId)}/properties`,
      { property_id: propertyId },
    );
  },

  unlinkProperty(
    organizationId: string,
    propertyId: string,
  ): Promise<void> {
    return apiClient.delete(
      `${organizationPath(organizationId)}/properties/${encodeURIComponent(propertyId)}`,
    );
  },

  listPropertyMembers(
    organizationId: string,
    propertyId: string,
    signal?: AbortSignal,
  ): Promise<OrganizationMember[]> {
    return apiClient.get(
      `${organizationPath(organizationId)}/properties/${encodeURIComponent(propertyId)}/members`,
      { signal },
    );
  },

  addPropertyMember(
    organizationId: string,
    propertyId: string,
    userId: string,
    role: PropertyRole,
  ): Promise<void> {
    return apiClient.post(
      `${organizationPath(organizationId)}/properties/${encodeURIComponent(propertyId)}/members`,
      { user_id: userId, role },
    );
  },

  updatePropertyMemberRole(
    organizationId: string,
    propertyId: string,
    userId: string,
    role: PropertyRole,
  ): Promise<void> {
    return apiClient.put(
      `${organizationPath(organizationId)}/properties/${encodeURIComponent(propertyId)}/members/${encodeURIComponent(userId)}`,
      { role },
    );
  },

  removePropertyMember(
    organizationId: string,
    propertyId: string,
    userId: string,
  ): Promise<void> {
    return apiClient.delete(
      `${organizationPath(organizationId)}/properties/${encodeURIComponent(propertyId)}/members/${encodeURIComponent(userId)}`,
    );
  },

  listMembers(
    organizationId: string,
    signal?: AbortSignal,
  ): Promise<OrganizationMember[]> {
    return apiClient.get(
      `${organizationPath(organizationId)}/members`,
      { signal },
    );
  },

  addMember(
    organizationId: string,
    email: string,
    role: OrganizationRole,
  ): Promise<void> {
    return apiClient.post(
      `${organizationPath(organizationId)}/members`,
      { email, role },
    );
  },

  updateMember(
    organizationId: string,
    userId: string,
    role: OrganizationRole,
  ): Promise<void> {
    return apiClient.put(
      `${organizationPath(organizationId)}/members/${encodeURIComponent(userId)}`,
      { role },
    );
  },

  removeMember(
    organizationId: string,
    userId: string,
  ): Promise<void> {
    return apiClient.delete(
      `${organizationPath(organizationId)}/members/${encodeURIComponent(userId)}`,
    );
  },
} as const;

function organizationPath(organizationId: string): string {
  const normalized = organizationId.trim();
  if (!normalized) {
    throw new Error("Organization ID is required.");
  }
  return `${basePath}/${encodeURIComponent(normalized)}`;
}

function brandPath(organizationId: string, brandId: string): string {
  const normalized = brandId.trim();
  if (!normalized) {
    throw new Error("Brand ID is required.");
  }
  return `${organizationPath(organizationId)}/brands/${encodeURIComponent(normalized)}`;
}
