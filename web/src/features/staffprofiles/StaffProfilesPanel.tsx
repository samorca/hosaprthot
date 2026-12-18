import { useEffect, useState, type ChangeEvent, type FormEvent } from "react";

import { apiClient } from "@/api/client";
import { Button } from "@/components/ui/Button";
import { Card, CardBody, CardHeader } from "@/components/ui/Card";
import { Input } from "@/components/ui/Input";
import { Select } from "@/components/ui/Select";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeaderCell,
  TableRow,
} from "@/components/ui/Table";
import { staffProfilesApi } from "@/features/staffprofiles/api";
import type {
  SensitiveStaffProfile,
  StaffActivityEntry,
  StaffDirectoryEntry,
  StaffDocument,
  StaffProfile,
} from "@/features/staffprofiles/types";

interface StaffProfilesPanelProps {
  organizationId: string;
}

const emptySensitiveProfile: SensitiveStaffProfile = {
  home_address: "",
  emergency_contact: {
    name: "",
    relationship: "",
    phone: "",
    email: "",
  },
  government_id: {
    document_type: "",
    number: "",
    country_code: "",
  },
};

export function StaffProfilesPanel({ organizationId }: StaffProfilesPanelProps) {
  const [directory, setDirectory] = useState<StaffDirectoryEntry[]>([]);
  const [directoryPage, setDirectoryPage] = useState(1);
  const [directoryTotalPages, setDirectoryTotalPages] = useState(1);
  const [selectedUserId, setSelectedUserId] = useState("");
  const [profile, setProfile] = useState<StaffProfile | null>(null);
  const [activity, setActivity] = useState<StaffActivityEntry[]>([]);
  const [activityPage, setActivityPage] = useState(1);
  const [activityTotalPages, setActivityTotalPages] = useState(1);
  const [sensitive, setSensitive] = useState(emptySensitiveProfile);
  const [sensitiveLoaded, setSensitiveLoaded] = useState(false);
  const [documents, setDocuments] = useState<StaffDocument[]>([]);
  const [photoUrl, setPhotoUrl] = useState("");
  const [documentType, setDocumentType] = useState<StaffDocument["document_type"]>("IDENTITY");
  const [documentExpiry, setDocumentExpiry] = useState("");
  const [loading, setLoading] = useState(false);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");

  useEffect(() => {
    let active = true;
    setDirectory([]);
    setSelectedUserId("");
    setDirectoryPage(1);
    setDirectoryTotalPages(1);
    setProfile(null);
    setActivity([]);
    setActivityPage(1);
    setActivityTotalPages(1);
    setSensitiveLoaded(false);
    setSensitive(emptySensitiveProfile);
    setDocuments([]);
    setError("");
    setLoading(true);
    return () => {
      active = false;
    };
  }, [organizationId]);

  useEffect(() => {
    let active = true;
    setLoading(true);
    void staffProfilesApi.list(organizationId, directoryPage)
      .then((result) => {
        if (!active) return;
        setDirectory(result.data);
        setDirectoryTotalPages(Math.max(1, result.meta.total_pages));
      })
      .catch((caught: unknown) => {
        if (active) setError(staffError(caught));
      })
      .finally(() => {
        if (active) setLoading(false);
      });
    return () => {
      active = false;
    };
  }, [directoryPage, organizationId]);

  useEffect(() => {
    if (!selectedUserId) {
      setProfile(null);
      setActivity([]);
      setPhotoUrl("");
      return;
    }
    setActivity([]);
    setActivityTotalPages(1);
    let active = true;
    setLoading(true);
    setError("");
    setSensitiveLoaded(false);
    setSensitive(emptySensitiveProfile);
    setDocuments([]);
    void staffProfilesApi.getProfile(organizationId, selectedUserId)
      .then((result) => {
        if (!active) return;
        setProfile(result);
      })
      .catch((caught: unknown) => {
        if (active) setError(staffError(caught));
      })
      .finally(() => {
        if (active) setLoading(false);
      });
    return () => {
      active = false;
    };
  }, [organizationId, selectedUserId]);

  useEffect(() => {
    if (!selectedUserId) {
      setActivity([]);
      return;
    }
    let active = true;
    void staffProfilesApi.listActivity(organizationId, selectedUserId, activityPage)
      .then((result) => {
        if (!active) return;
        setActivity(result.data);
        setActivityTotalPages(Math.max(1, result.meta.total_pages));
      })
      .catch((caught: unknown) => {
        if (active) setError(staffError(caught));
      });
    return () => {
      active = false;
    };
  }, [activityPage, organizationId, selectedUserId]);

  useEffect(() => {
    if (!selectedUserId || !profile?.photo) {
      setPhotoUrl("");
      return;
    }
    let active = true;
    let objectUrl = "";
    void staffProfilesApi.getPhoto(organizationId, selectedUserId)
      .then((photo) => {
        if (!active) return;
        objectUrl = URL.createObjectURL(photo);
        setPhotoUrl(objectUrl);
      })
      .catch((caught: unknown) => {
        if (active) setError(staffError(caught));
      });
    return () => {
      active = false;
      if (objectUrl) URL.revokeObjectURL(objectUrl);
    };
  }, [organizationId, profile?.photo, selectedUserId]);

  async function saveProfile(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!profile) return;
    setSaving(true);
    setError("");
    setNotice("");
    try {
      const saved = await staffProfilesApi.saveProfile(
        organizationId,
        profile.user_id,
        {
          employee_number: profile.employee_number ?? "",
          job_title: profile.job_title ?? "",
          department: profile.department ?? "",
          employment_type: profile.employment_type ?? "",
          employment_status: profile.employment_status,
          hired_on: profile.hired_on,
        },
      );
      setProfile(saved);
      setNotice("Staff profile saved.");
    } catch (caught) {
      setError(staffError(caught));
    } finally {
      setSaving(false);
    }
  }

  async function loadSensitive() {
    if (!selectedUserId) return;
    setSaving(true);
    setError("");
    try {
      const [result, docs] = await Promise.all([
        staffProfilesApi.getSensitive(organizationId, selectedUserId),
        staffProfilesApi.listDocuments(organizationId, selectedUserId),
      ]);
      setSensitive({
        ...emptySensitiveProfile,
        ...result,
        emergency_contact: {
          ...emptySensitiveProfile.emergency_contact,
          ...result.emergency_contact,
        },
        government_id: {
          ...emptySensitiveProfile.government_id,
          ...result.government_id,
          expires_on: result.government_id.expires_on?.slice(0, 10),
        },
      });
      setDocuments(docs);
      setSensitiveLoaded(true);
    } catch (caught) {
      setError(staffError(caught));
    } finally {
      setSaving(false);
    }
  }

  async function saveSensitive(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!selectedUserId) return;
    setSaving(true);
    setError("");
    setNotice("");
    try {
      await staffProfilesApi.saveSensitive(organizationId, selectedUserId, sensitive);
      setNotice("Restricted staff information saved.");
    } catch (caught) {
      setError(staffError(caught));
    } finally {
      setSaving(false);
    }
  }

  async function uploadPhoto(event: ChangeEvent<HTMLInputElement>) {
    const file = event.target.files?.[0];
    if (!file || !profile) return;
    setSaving(true);
    setError("");
    try {
      await staffProfilesApi.uploadPhoto(organizationId, profile.user_id, file);
      setProfile(await staffProfilesApi.getProfile(organizationId, profile.user_id));
      setNotice("Staff photo updated.");
    } catch (caught) {
      setError(staffError(caught));
    } finally {
      setSaving(false);
      event.target.value = "";
    }
  }

  async function deletePhoto() {
    if (!profile) return;
    setSaving(true);
    setError("");
    try {
      await staffProfilesApi.deletePhoto(organizationId, profile.user_id);
      setProfile(await staffProfilesApi.getProfile(organizationId, profile.user_id));
      setNotice("Staff photo removed.");
    } catch (caught) {
      setError(staffError(caught));
    } finally {
      setSaving(false);
    }
  }

  async function uploadDocument(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!selectedUserId) return;
    const form = event.currentTarget;
    const file = new FormData(form).get("staff-document");
    if (!(file instanceof File) || file.size === 0) {
      setError("Choose a document to upload.");
      return;
    }
    setSaving(true);
    setError("");
    try {
      await staffProfilesApi.uploadDocument(
        organizationId,
        selectedUserId,
        documentType,
        file,
        documentExpiry,
      );
      setDocuments(await staffProfilesApi.listDocuments(organizationId, selectedUserId));
      form.reset();
      setDocumentExpiry("");
      setNotice("Staff document uploaded.");
    } catch (caught) {
      setError(staffError(caught));
    } finally {
      setSaving(false);
    }
  }

  async function downloadDocument(document: StaffDocument) {
    if (!selectedUserId) return;
    setError("");
    try {
      const blob = await staffProfilesApi.downloadDocument(
        organizationId,
        selectedUserId,
        document.id,
      );
      const url = URL.createObjectURL(blob);
      const link = window.document.createElement("a");
      link.href = url;
      link.download = document.file_name;
      link.click();
      URL.revokeObjectURL(url);
    } catch (caught) {
      setError(staffError(caught));
    }
  }

  async function deleteDocument(document: StaffDocument) {
    if (!selectedUserId) return;
    setSaving(true);
    setError("");
    try {
      await staffProfilesApi.deleteDocument(
        organizationId,
        selectedUserId,
        document.id,
      );
      setDocuments((current) => current.filter((item) => item.id !== document.id));
      setNotice("Staff document deleted.");
    } catch (caught) {
      setError(staffError(caught));
    } finally {
      setSaving(false);
    }
  }

  function updateSensitive(
    section: "emergency_contact" | "government_id",
    key: string,
    value: string,
  ) {
    setSensitive((current) => ({
      ...current,
      [section]: { ...current[section], [key]: value },
    }));
  }

  return (
    <Card>
      <CardHeader
        title="Staff profiles"
        description="Organization staff directory, employment profiles, protected documents, and action history."
      />
      <CardBody>
        {error ? <p role="alert" className="form-error">{error}</p> : null}
        {notice ? <p role="status" className="form-success">{notice}</p> : null}
        {loading && !directory.length ? <p className="text-muted">Loading staff directory…</p> : null}
        {directory.length ? (
          <Table caption="Organization staff directory" hoverable>
            <TableHead>
              <TableRow>
                <TableHeaderCell>Staff member</TableHeaderCell>
                <TableHeaderCell>Position</TableHeaderCell>
                <TableHeaderCell align="right" actions>Profile</TableHeaderCell>
              </TableRow>
            </TableHead>
            <TableBody>
              {directory.map((entry) => (
                <TableRow key={entry.user_id}>
                  <TableCell>
                    <strong>{entry.first_name} {entry.last_name}</strong>
                    <div className="text-muted">{entry.email}</div>
                  </TableCell>
                  <TableCell>
                    {entry.job_title || "—"}
                    {entry.department ? <div className="text-muted">{entry.department}</div> : null}
                  </TableCell>
                  <TableCell align="right" actions>
                    <Button
                      type="button"
                      size="sm"
                      variant="secondary"
                      onClick={() => {
                        setSelectedUserId(entry.user_id);
                        setActivityPage(1);
                      }}
                    >
                      {selectedUserId === entry.user_id ? "Selected" : "View profile"}
                    </Button>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        ) : !loading ? (
          <p className="text-muted">No staff members are assigned to this organization yet.</p>
        ) : null}
        {directoryTotalPages > 1 ? (
          <div className="organization-pagination">
            <Button type="button" variant="secondary" size="sm" disabled={directoryPage <= 1} onClick={() => setDirectoryPage((page) => page - 1)}>
              Previous staff
            </Button>
            <span className="text-muted">Page {directoryPage} of {directoryTotalPages}</span>
            <Button type="button" variant="secondary" size="sm" disabled={directoryPage >= directoryTotalPages} onClick={() => setDirectoryPage((page) => page + 1)}>
              More staff
            </Button>
          </div>
        ) : null}

        {profile ? (
          <div className="staff-profile-detail">
            <CardHeader
              title={`${profile.first_name} ${profile.last_name}`}
              description={`${profile.email}${profile.phone ? ` · ${profile.phone}` : ""}`}
            />
            {profile.assignments.length ? (
              <Table caption="Organization and branch roles">
                <TableHead>
                  <TableRow>
                    <TableHeaderCell>Workspace</TableHeaderCell>
                    <TableHeaderCell>Scope</TableHeaderCell>
                    <TableHeaderCell>Role</TableHeaderCell>
                  </TableRow>
                </TableHead>
                <TableBody>
                  {profile.assignments.map((assignment) => (
                    <TableRow key={`${assignment.scope}-${assignment.property_id ?? "org"}-${assignment.role}`}>
                      <TableCell>{assignment.scope === "ORGANIZATION" ? "Organization" : assignment.property_name}</TableCell>
                      <TableCell>{assignment.scope}</TableCell>
                      <TableCell>{assignment.role}</TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            ) : null}
            <div className="staff-profile-photo">
              {photoUrl ? (
                <img src={photoUrl} alt={`${profile.first_name} ${profile.last_name}`} />
              ) : (
                <span aria-hidden="true">
                  {profile.first_name.slice(0, 1)}{profile.last_name.slice(0, 1)}
                </span>
              )}
              {profile.photo ? (
                <Button type="button" variant="secondary" size="sm" disabled={saving} onClick={() => void deletePhoto()}>
                  Remove photo
                </Button>
              ) : null}
              <label>
                Upload photo
                <input type="file" accept="image/jpeg,image/png,image/webp" disabled={saving} onChange={(event) => void uploadPhoto(event)} />
              </label>
            </div>

            <form onSubmit={(event) => void saveProfile(event)} className="organization-form">
              <Input
                label="Employee number"
                value={profile.employee_number ?? ""}
                onChange={(event) => setProfile({ ...profile, employee_number: event.target.value })}
              />
              <Input
                label="Job title"
                value={profile.job_title ?? ""}
                onChange={(event) => setProfile({ ...profile, job_title: event.target.value })}
              />
              <Input
                label="Department"
                value={profile.department ?? ""}
                onChange={(event) => setProfile({ ...profile, department: event.target.value })}
              />
              <Input
                label="Employment type"
                value={profile.employment_type ?? ""}
                onChange={(event) => setProfile({ ...profile, employment_type: event.target.value })}
              />
              <Select
                label="Employment status"
                value={profile.employment_status}
                onChange={(event) => setProfile({ ...profile, employment_status: event.target.value as StaffProfile["employment_status"] })}
              >
                <option value="ACTIVE">Active</option>
                <option value="ON_LEAVE">On leave</option>
                <option value="ENDED">Ended</option>
              </Select>
              <Input
                label="Hire date"
                type="date"
                value={profile.hired_on ?? ""}
                onChange={(event) => setProfile({ ...profile, hired_on: event.target.value })}
              />
              <Button type="submit" loading={saving} loadingLabel="Saving…">Save profile</Button>
            </form>

            <section>
              <CardHeader
                title="Restricted information"
                description="Home address, emergency contact, identity information, and documents are restricted to authorized roles."
              />
              {!sensitiveLoaded ? (
                <Button type="button" variant="secondary" disabled={saving} onClick={() => void loadSensitive()}>
                  Load restricted information
                </Button>
              ) : (
                <>
                  <form onSubmit={(event) => void saveSensitive(event)} className="organization-form">
                    <Input
                      label="Home address"
                      value={sensitive.home_address}
                      onChange={(event) => setSensitive({ ...sensitive, home_address: event.target.value })}
                    />
                    <Input label="Emergency contact name" value={sensitive.emergency_contact.name} onChange={(event) => updateSensitive("emergency_contact", "name", event.target.value)} />
                    <Input label="Relationship" value={sensitive.emergency_contact.relationship} onChange={(event) => updateSensitive("emergency_contact", "relationship", event.target.value)} />
                    <Input label="Emergency contact phone" type="tel" value={sensitive.emergency_contact.phone} onChange={(event) => updateSensitive("emergency_contact", "phone", event.target.value)} />
                    <Input label="Emergency contact email" type="email" value={sensitive.emergency_contact.email} onChange={(event) => updateSensitive("emergency_contact", "email", event.target.value)} />
                    <Input label="Identity document type" value={sensitive.government_id.document_type} onChange={(event) => updateSensitive("government_id", "document_type", event.target.value)} />
                    <Input label="Identity document number" value={sensitive.government_id.number} onChange={(event) => updateSensitive("government_id", "number", event.target.value)} />
                    <Input label="Issuing country code" maxLength={2} value={sensitive.government_id.country_code} onChange={(event) => updateSensitive("government_id", "country_code", event.target.value.toUpperCase())} />
                    <Input label="Identity expiry" type="date" value={sensitive.government_id.expires_on ?? ""} onChange={(event) => updateSensitive("government_id", "expires_on", event.target.value)} />
                    <Button type="submit" loading={saving} loadingLabel="Saving…">Save restricted information</Button>
                  </form>

                  <form onSubmit={(event) => void uploadDocument(event)} className="organization-form organization-form--compact">
                    <Select label="Document type" value={documentType} onChange={(event) => setDocumentType(event.target.value as StaffDocument["document_type"])}>
                      <option value="IDENTITY">Identity</option>
                      <option value="CONTRACT">Contract</option>
                      <option value="CERTIFICATION">Certification</option>
                      <option value="OTHER">Other</option>
                    </Select>
                    <Input label="Document expiry" type="date" value={documentExpiry} onChange={(event) => setDocumentExpiry(event.target.value)} />
                    <label>
                      File (PDF, JPEG, or PNG)
                      <input name="staff-document" type="file" accept="application/pdf,image/jpeg,image/png" required />
                    </label>
                    <Button type="submit" loading={saving} loadingLabel="Uploading…">Upload document</Button>
                  </form>

                  {documents.length ? (
                    <Table caption="Restricted staff documents">
                      <TableHead>
                        <TableRow>
                          <TableHeaderCell>Document</TableHeaderCell>
                          <TableHeaderCell>Type</TableHeaderCell>
                          <TableHeaderCell align="right" actions>Actions</TableHeaderCell>
                        </TableRow>
                      </TableHead>
                      <TableBody>
                        {documents.map((document) => (
                          <TableRow key={document.id}>
                            <TableCell>{document.file_name}</TableCell>
                            <TableCell>{document.document_type}</TableCell>
                            <TableCell align="right" actions>
                              <Button type="button" size="sm" variant="secondary" onClick={() => void downloadDocument(document)}>Download</Button>
                              <Button type="button" size="sm" variant="secondary" disabled={saving} onClick={() => void deleteDocument(document)}>Delete</Button>
                            </TableCell>
                          </TableRow>
                        ))}
                      </TableBody>
                    </Table>
                  ) : <p className="text-muted">No staff documents uploaded.</p>}
                </>
              )}
            </section>

            <section>
              <CardHeader
                title="Activity history"
                description="Recorded API actions performed by this staff member within the organization."
              />
              {activity.length ? (
                <Table caption="Staff activity history">
                  <TableHead>
                    <TableRow>
                      <TableHeaderCell>Time</TableHeaderCell>
                      <TableHeaderCell>Action</TableHeaderCell>
                      <TableHeaderCell>Result</TableHeaderCell>
                      <TableHeaderCell>Record</TableHeaderCell>
                    </TableRow>
                  </TableHead>
                  <TableBody>
                    {activity.map((event) => (
                      <TableRow key={event.id}>
                        <TableCell>{new Date(event.occurred_at).toLocaleString()}</TableCell>
                        <TableCell>{event.action}</TableCell>
                        <TableCell>{event.outcome}</TableCell>
                        <TableCell>{event.resource_type}{event.resource_id ? ` · ${event.resource_id}` : ""}</TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              ) : <p className="text-muted">No activity recorded for this staff member yet.</p>}
              {activityTotalPages > 1 ? (
                <div className="organization-pagination">
                  <Button type="button" variant="secondary" size="sm" disabled={activityPage <= 1} onClick={() => setActivityPage((page) => page - 1)}>
                    Previous activity
                  </Button>
                  <span className="text-muted">Page {activityPage} of {activityTotalPages}</span>
                  <Button type="button" variant="secondary" size="sm" disabled={activityPage >= activityTotalPages} onClick={() => setActivityPage((page) => page + 1)}>
                    More activity
                  </Button>
                </div>
              ) : null}
            </section>
          </div>
        ) : null}
      </CardBody>
    </Card>
  );
}

function staffError(error: unknown): string {
  return error instanceof Error
    ? error.message
    : "Unable to complete the staff profile request.";
}

