export interface StaffDirectoryEntry {
  user_id: string;
  first_name: string;
  last_name: string;
  email: string;
  phone?: string | null;
  job_title?: string;
  department?: string;
  photo_available: boolean;
}

export interface StaffProfile {
  organization_id: string;
  user_id: string;
  email: string;
  first_name: string;
  last_name: string;
  phone?: string | null;
  employee_number?: string;
  job_title?: string;
  department?: string;
  employment_type?: string;
  employment_status: "ACTIVE" | "ON_LEAVE" | "ENDED";
  hired_on?: string;
  photo?: {
    content_type: string;
    size_bytes: number;
    updated_at: string;
  };
  assignments: StaffAssignment[];
}

export interface StaffAssignment {
  scope: "ORGANIZATION" | "PROPERTY";
  property_id?: string;
  property_name: string;
  role: string;
}

export interface SensitiveStaffProfile {
  home_address: string;
  emergency_contact: {
    name: string;
    relationship: string;
    phone: string;
    email: string;
  };
  government_id: {
    document_type: string;
    number: string;
    country_code: string;
    expires_on?: string;
  };
}

export interface StaffDocument {
  id: string;
  organization_id: string;
  user_id: string;
  document_type: "IDENTITY" | "CONTRACT" | "CERTIFICATION" | "OTHER";
  file_name: string;
  content_type: string;
  size_bytes: number;
  uploaded_by: string;
  expires_on?: string;
  uploaded_at: string;
}

export interface StaffActivityEntry {
  id: string;
  property_id?: string;
  actor_id: string;
  action: string;
  resource_type: string;
  resource_id?: string;
  outcome: string;
  occurred_at: string;
}
