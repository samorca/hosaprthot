import { apiClient } from "@/api/client";
import type { ID, PageMeta } from "@/types/api";

export interface AuditEvent {
  id: ID;
  property_id?: ID;
  actor: {
    type: string;
    label?: string;
  };
  action: string;
  resource: {
    type: string;
  };
  outcome: "SUCCEEDED" | "FAILED" | "DENIED" | string;
  message?: string;
  ip_address?: string;
  user_agent?: string;
  metadata?: Record<string, unknown>;
  occurred_at: string;
}

export interface AuditEventList {
  events: AuditEvent[];
  meta: PageMeta;
}

export async function listPropertyAuditEvents(
  propertyId: ID,
  page = 1,
  signal?: AbortSignal,
): Promise<AuditEventList> {
  const result = await apiClient.getWithMeta<AuditEvent[], PageMeta>(
    `/api/v1/properties/${encodeURIComponent(propertyId)}/audit/events`,
    {
      signal,
      query: {
        page,
        page_size: 25,
      },
    },
  );
  return {
    events: result.data,
    meta: result.meta,
  };
}

export const auditApi = {
  listPropertyEvents: listPropertyAuditEvents,
} as const;
