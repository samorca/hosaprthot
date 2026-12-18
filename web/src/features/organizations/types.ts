import type {
  PageMeta,
} from "@/types/api";
import type {
  HotelConfiguration,
} from "@/types/hotel-configuration";

export type OrganizationRole =
  | "ORGANIZATION_OWNER"
  | "GROUP_ADMIN"
  | "REGIONAL_MANAGER"
  | "FINANCE_MANAGER"
  | "OPERATIONS_MANAGER"
  | "REPORTING_ANALYST"
  | "CEO";

export interface GroupOperationalProperty {
  property_id: string;
  property_name: string;
  currency: string;
  rooms: number;
  ready_rooms: number;
  occupied_rooms: number;
  out_of_order_rooms: number;
  occupancy_percent: number | null;
  housekeeping_completed: number;
  housekeeping_average_minutes: number | null;
  maintenance_resolved: number;
}

export interface GroupOperationalReport {
  as_of: string;
  properties: GroupOperationalProperty[];
}

export type PropertyRole =
  | "BRANCH_MANAGER"
  | "RECEPTION_SUPERVISOR"
  | "RECEPTIONIST"
  | "HOUSEKEEPING_SUPERVISOR"
  | "HOUSEKEEPER"
  | "MAINTENANCE_SUPERVISOR"
  | "MAINTENANCE_STAFF"
  | "PROPERTY_STAFF";

export interface Organization {
  id: string;
  name: string;
  slug: string;
  legal_name?: string;
  description?: string;
  contact_email?: string;
  contact_phone?: string;
  website_url?: string;
  logo_object_key?: string;
  default_timezone?: string;
  default_currency?: string;
  default_locale?: string;
  default_check_in_time?: string;
  default_check_out_time?: string;
  primary_color?: string;
  configuration: HotelConfiguration;
  status: string;
  property_count: number;
  active_property_count: number;
  member_count: number;
  created_at: string;
  updated_at: string;
}

export type OrganizationInput = Pick<
  Organization,
  | "name"
  | "slug"
  | "legal_name"
  | "description"
  | "contact_email"
  | "contact_phone"
  | "website_url"
  | "logo_object_key"
  | "default_timezone"
  | "default_currency"
  | "default_locale"
  | "default_check_in_time"
  | "default_check_out_time"
  | "primary_color"
  | "configuration"
>;

export interface OrganizationProperty {
  id: string;
  name: string;
  slug: string;
  status: string;
  city: string;
  country_code: string;
  brand_id?: string;
  brand_name?: string;
  timezone: string;
  currency: string;
  created_at: string;
}

export interface BranchCreateInput {
  name: string;
  slug: string;
  timezone: string;
  currency: string;
  city: string;
  country_code: string;
  check_in_time: string;
  check_out_time: string;
  brand_id: string;
}

export interface BrandStandard {
  code: string;
  name: string;
  description: string;
  required: boolean;
}

export interface BrandPolicies {
  check_in_time: string;
  check_out_time: string;
  check_in: string;
  check_out: string;
  cancellation: string;
  minimum_guest_age?: number | null;
}

export interface Brand {
  id: string;
  organization_id: string;
  name: string;
  slug: string;
  description: string;
  logo_object_key: string;
  primary_color: string;
  standards: BrandStandard[];
  policies: BrandPolicies;
  configuration: HotelConfiguration;
  status: string;
  property_count: number;
  created_at: string;
  updated_at: string;
}

export type BrandInput = Pick<
  Brand,
  | "name"
  | "slug"
  | "description"
  | "logo_object_key"
  | "primary_color"
  | "standards"
  | "policies"
  | "configuration"
  | "status"
>;

export interface BrandOperationalReport {
  brand_id: string;
  brand_name: string;
  period: { from: string; to: string };
  property_count: number;
  active_property_count: number;
  reservations: {
    total: number;
    pending: number;
    confirmed: number;
    cancelled: number;
  };
  stays: {
    total: number;
    checked_in: number;
    checked_out: number;
    in_house: number;
  };
  rooms: {
    total: number;
    available: number;
    occupied: number;
    dirty: number;
    out_of_order: number;
  };
}

export interface BrandFinancialReport {
  brand_id: string;
  brand_name: string;
  period: { from: string; to: string };
  invoices: Array<{
    currency: string;
    invoice_count: number;
    invoiced_minor: number;
    paid_minor: number;
    outstanding_minor: number;
  }>;
}

export interface OrganizationMember {
  user_id: string;
  email: string;
  first_name: string;
  last_name: string;
  role: OrganizationRole | PropertyRole;
  created_at: string;
}

export interface OrganizationPropertyPage {
  properties: OrganizationProperty[];
  meta: PageMeta;
}
