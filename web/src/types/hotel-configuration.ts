export interface HotelConfiguration {
  reservation?: {
    confirmation_required?: boolean;
    cancellation_window_hours?: number;
    cancellation_policy?: string;
  };
  tax?: {
    enabled?: boolean;
    rate_basis_points?: number;
    prices_include_tax?: boolean;
  };
  guest_communication?: {
    confirmation_email_enabled?: boolean;
    pre_arrival_hours?: number;
    sender_name?: string;
    reply_to_email?: string;
  };
  housekeeping?: {
    checkout_clean_required?: boolean;
    stayover_clean_interval_days?: number;
    inspection_required?: boolean;
    standards?: string[];
  };
}

export interface PropertyConfiguration {
  property_id: string;
  organization_id?: string;
  brand_id?: string;
  overrides: HotelConfiguration;
  effective: HotelConfiguration;
  sources: Record<string, "organization" | "brand" | "property">;
}
