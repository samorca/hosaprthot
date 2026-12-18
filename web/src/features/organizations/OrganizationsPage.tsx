import {
  type FormEvent,
  useCallback,
  useEffect,
  useState,
} from "react";

import {
  EmptyState,
} from "@/components/common/EmptyState";

import {
  PageHeader,
} from "@/components/common/PageHeader";

import {
  Button,
} from "@/components/ui/Button";

import {
  Card,
  CardBody,
  CardHeader,
} from "@/components/ui/Card";

import {
  Input,
} from "@/components/ui/Input";

import {
  Select,
} from "@/components/ui/Select";

import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeaderCell,
  TableRow,
} from "@/components/ui/Table";

import {
  organizationsApi,
} from "@/features/organizations/api";

import {
  StaffProfilesPanel,
} from "@/features/staffprofiles/StaffProfilesPanel";

import {
  GroupOperationalReport,
} from "@/features/organizations/GroupOperationalReport";

import type {
  BranchCreateInput,
  Organization,
  OrganizationInput,
  OrganizationMember,
  OrganizationProperty,
  OrganizationRole,
  PropertyRole,
  Brand,
  BrandInput,
  BrandOperationalReport,
  BrandFinancialReport,
  BrandStandard,
} from "@/features/organizations/types";
import type {
  HotelConfiguration,
} from "@/types/hotel-configuration";

const PROPERTY_PAGE_SIZE = 25;

const organizationRoles: OrganizationRole[] = [
  "ORGANIZATION_OWNER",
  "GROUP_ADMIN",
  "REGIONAL_MANAGER",
  "FINANCE_MANAGER",
  "OPERATIONS_MANAGER",
  "REPORTING_ANALYST",
  "CEO",
];

const propertyRoles: PropertyRole[] = [
  "BRANCH_MANAGER",
  "RECEPTION_SUPERVISOR",
  "RECEPTIONIST",
  "HOUSEKEEPING_SUPERVISOR",
  "HOUSEKEEPER",
  "MAINTENANCE_SUPERVISOR",
  "MAINTENANCE_STAFF",
  "PROPERTY_STAFF",
];
const emptyInput: OrganizationInput = {
  name: "",
  slug: "",
  legal_name: "",
  description: "",
  contact_email: "",
  contact_phone: "",
  website_url: "",
  logo_object_key: "",
  default_timezone: "",
  default_currency: "",
  default_locale: "",
  default_check_in_time: "",
  default_check_out_time: "",
  primary_color: "",
  configuration: {},
};

const inputFields: Array<{
  key: Exclude<keyof OrganizationInput, "configuration">;
  label: string;
  type?: string;
}> = [
  { key: "name", label: "Group name" },
  { key: "slug", label: "URL slug" },
  { key: "legal_name", label: "Legal name" },
  { key: "contact_email", label: "Contact email", type: "email" },
  { key: "contact_phone", label: "Contact phone", type: "tel" },
  { key: "website_url", label: "Website", type: "url" },
  { key: "logo_object_key", label: "Logo object key" },
  { key: "default_timezone", label: "Default timezone" },
  { key: "default_currency", label: "Default currency" },
  { key: "default_locale", label: "Default locale" },
  { key: "default_check_in_time", label: "Default check-in", type: "time" },
  { key: "default_check_out_time", label: "Default check-out", type: "time" },
  { key: "primary_color", label: "Brand color", type: "color" },
];

export function OrganizationsPage() {
  const [organizations, setOrganizations] = useState<Organization[]>([]);
  const [selectedId, setSelectedId] = useState("");
  const [organization, setOrganization] = useState<Organization | null>(null);
  const [form, setForm] = useState<OrganizationInput>(emptyInput);
  const [organizationConfigurationJSON, setOrganizationConfigurationJSON] = useState("{}");
  const [properties, setProperties] = useState<OrganizationProperty[]>([]);
  const [members, setMembers] = useState<OrganizationMember[]>([]);
  const [accessPropertyId, setAccessPropertyId] = useState("");
  const [branchMembers, setBranchMembers] = useState<OrganizationMember[]>([]);
  const [branchMemberId, setBranchMemberId] = useState("");
  const [branchMemberRole, setBranchMemberRole] = useState<PropertyRole>("RECEPTIONIST");
  const [propertyPage, setPropertyPage] = useState(1);
  const [propertyTotalPages, setPropertyTotalPages] = useState(1);
  const [newName, setNewName] = useState("");
  const [newSlug, setNewSlug] = useState("");
  const [propertyId, setPropertyId] = useState("");
  const [branchForm, setBranchForm] = useState<BranchCreateInput>({
    name: "",
    slug: "",
    timezone: "Africa/Johannesburg",
    currency: "ZAR",
    city: "",
    country_code: "",
    check_in_time: "14:00",
    check_out_time: "11:00",
    brand_id: "",
  });
  const [brands, setBrands] = useState<Brand[]>([]);
  const [selectedBrandId, setSelectedBrandId] = useState("");
  const [brandForm, setBrandForm] = useState<BrandInput>(emptyBrandInput());
  const [brandConfigurationJSON, setBrandConfigurationJSON] = useState("{}");
  const [standardsJSON, setStandardsJSON] = useState("[]");
  const [newBrandName, setNewBrandName] = useState("");
  const [newBrandSlug, setNewBrandSlug] = useState("");
  const [brandPropertyId, setBrandPropertyId] = useState("");
  const [reportFrom, setReportFrom] = useState(currentMonthStart());
  const [reportTo, setReportTo] = useState(todayUTC());
  const [operationalReport, setOperationalReport] = useState<BrandOperationalReport | null>(null);
  const [financialReport, setFinancialReport] = useState<BrandFinancialReport | null>(null);
  const [reportError, setReportError] = useState("");
  const [memberEmail, setMemberEmail] = useState("");
  const [memberRole, setMemberRole] = useState<OrganizationRole>("REGIONAL_MANAGER");
  const [loading, setLoading] = useState(false);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");

  const loadOrganizations = useCallback(async () => {
    setLoading(true);
    setError("");
    try {
      const result = await organizationsApi.list();
      setOrganizations(result);
      setSelectedId((current) =>
        result.some((item) => item.id === current)
          ? current
          : result[0]?.id ?? "",
      );
    } catch (caught) {
      setError(errorMessage(caught));
    } finally {
      setLoading(false);
    }
  }, []);

  const loadDetails = useCallback(async (
    organizationId: string,
    page: number,
  ) => {
    setLoading(true);
    setError("");
    try {
      const [detail, propertyResult, memberResult, brandResult] = await Promise.all([
        organizationsApi.get(organizationId),
        organizationsApi.listProperties(
          organizationId,
          page,
          PROPERTY_PAGE_SIZE,
        ),
        organizationsApi.listMembers(organizationId),
        organizationsApi.listBrands(organizationId),
      ]);
      setOrganization(detail);
      setForm(toInput(detail));
      setOrganizationConfigurationJSON(
        JSON.stringify(detail.configuration ?? {}, null, 2),
      );
      setBranchForm((current) => ({
        ...current,
        timezone: detail.default_timezone || "Africa/Johannesburg",
        currency: detail.default_currency || "ZAR",
        check_in_time: timeInputValue(detail.default_check_in_time, "14:00"),
        check_out_time: timeInputValue(detail.default_check_out_time, "11:00"),
      }));
      setProperties(propertyResult.properties);
      setPropertyTotalPages(Math.max(1, propertyResult.meta.total_pages ?? 1));
      setMembers(memberResult);
      setBrands(brandResult);
      setSelectedBrandId((current) =>
        brandResult.some((item) => item.id === current)
          ? current
          : brandResult[0]?.id ?? "",
      );
      setAccessPropertyId((current) =>
        propertyResult.properties.some((item) => item.id === current)
          ? current
          : propertyResult.properties[0]?.id ?? "",
      );
    } catch (caught) {
      setError(errorMessage(caught));
      setOrganization(null);
      setProperties([]);
      setMembers([]);
      setBrands([]);
      setSelectedBrandId("");
      setBranchMembers([]);
      setAccessPropertyId("");
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    const selected = brands.find((item) => item.id === selectedBrandId);
    if (!selected) {
      setBrandForm(emptyBrandInput());
      setStandardsJSON("[]");
      setOperationalReport(null);
      setFinancialReport(null);
      return;
    }
    setBrandForm(toBrandInput(selected));
    setBrandConfigurationJSON(JSON.stringify(selected.configuration ?? {}, null, 2));
    setStandardsJSON(JSON.stringify(selected.standards, null, 2));
    setBrandPropertyId("");
    setOperationalReport(null);
    setFinancialReport(null);
    setReportError("");
  }, [brands, selectedBrandId]);

  useEffect(() => {
    void loadOrganizations();
  }, [loadOrganizations]);

  useEffect(() => {
    if (selectedId) {
      void loadDetails(selectedId, propertyPage);
    } else {
      setOrganization(null);
      setProperties([]);
      setMembers([]);
      setBrands([]);
      setSelectedBrandId("");
      setBranchMembers([]);
      setAccessPropertyId("");
    }
  }, [loadDetails, propertyPage, selectedId]);

  useEffect(() => {
    if (!selectedId || !accessPropertyId) {
      setBranchMembers([]);
      return;
    }
    let active = true;
    void organizationsApi.listPropertyMembers(selectedId, accessPropertyId)
      .then((result) => {
        if (active) setBranchMembers(result);
      })
      .catch((caught: unknown) => {
        if (active) setError(errorMessage(caught));
      });
    return () => {
      active = false;
    };
  }, [accessPropertyId, selectedId]);

  const refresh = useCallback(async () => {
    await loadOrganizations();
    if (selectedId) {
      await loadDetails(selectedId, propertyPage);
    }
  }, [loadDetails, loadOrganizations, propertyPage, selectedId]);

  async function createOrganization(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setSaving(true);
    setError("");
    setNotice("");
    try {
      const created = await organizationsApi.create({
        ...emptyInput,
        name: newName,
        slug: newSlug,
      });
      setOrganizations((current) => [...current, created]);
      setSelectedId(created.id);
      setPropertyPage(1);
      setNewName("");
      setNewSlug("");
      setNotice("Organization created.");
    } catch (caught) {
      setError(errorMessage(caught));
    } finally {
      setSaving(false);
    }
  }

  async function saveOrganization(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!selectedId) return;
    setSaving(true);
    setError("");
    setNotice("");
    try {
      const updated = await organizationsApi.update(selectedId, {
        ...form,
        configuration: parseConfiguration(organizationConfigurationJSON),
      });
      setOrganization(updated);
      setForm(toInput(updated));
      setOrganizationConfigurationJSON(JSON.stringify(updated.configuration ?? {}, null, 2));
      setOrganizations((current) =>
        current.map((item) => item.id === updated.id ? updated : item),
      );
      setNotice("Organization profile and settings saved.");
    } catch (caught) {
      setError(errorMessage(caught));
    } finally {
      setSaving(false);
    }
  }

  async function linkProperty(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!selectedId) return;
    setSaving(true);
    setError("");
    setNotice("");
    try {
      await organizationsApi.linkProperty(selectedId, propertyId);
      setPropertyId("");
      setNotice("Property added to this organization.");
      await loadDetails(selectedId, propertyPage);
      await loadOrganizations();
    } catch (caught) {
      setError(errorMessage(caught));
    } finally {
      setSaving(false);
    }
  }

  async function createBranch(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!selectedId) return;
    setSaving(true);
    setError("");
    setNotice("");
    try {
      await organizationsApi.createBranch(selectedId, branchForm);
      setBranchForm((current) => ({ ...current, name: "", slug: "", city: "", country_code: "" }));
      setPropertyPage(1);
      setNotice("Branch created and linked. It starts inactive until configured and activated.");
      await loadDetails(selectedId, 1);
      await loadOrganizations();
    } catch (caught) {
      setError(errorMessage(caught));
    } finally {
      setSaving(false);
    }
  }

  async function createBrand(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!selectedId) return;
    setSaving(true);
    setError("");
    setNotice("");
    try {
    const created = await organizationsApi.createBrand(selectedId, {
      ...emptyBrandInput(),
      name: newBrandName,
      slug: newBrandSlug,
    });
    setBrands((current) => [...current, created]);
    setSelectedBrandId(created.id);
    setNewBrandName("");
    setNewBrandSlug("");
    setNotice("Brand created.");
    } catch (caught) {
    setError(errorMessage(caught));
    } finally {
    setSaving(false);
    }
  }

  async function saveBrand(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!selectedId || !selectedBrandId) return;
    setSaving(true);
    setError("");
    setNotice("");
    try {
    const updated = await organizationsApi.updateBrand(
      selectedId,
      selectedBrandId,
      {
        ...brandForm,
        standards: parseStandards(standardsJSON),
        configuration: parseConfiguration(brandConfigurationJSON),
      },
    );
    setBrands((current) =>
      current.map((item) => item.id === updated.id ? updated : item),
    );
    setBrandConfigurationJSON(JSON.stringify(updated.configuration ?? {}, null, 2));
    setNotice("Brand settings saved. Policies apply as defaults to new branches; existing properties are not overwritten.");
    } catch (caught) {
    setError(errorMessage(caught));
    } finally {
    setSaving(false);
    }
  }

  async function assignPropertyToBrand() {
    if (!selectedId || !selectedBrandId || !brandPropertyId) return;
    setSaving(true);
    setError("");
    setNotice("");
    try {
    await organizationsApi.assignPropertyToBrand(
      selectedId,
      selectedBrandId,
      brandPropertyId,
    );
    setNotice("Property assigned to brand.");
    setBrandPropertyId("");
    await loadDetails(selectedId, propertyPage);
    } catch (caught) {
    setError(errorMessage(caught));
    } finally {
    setSaving(false);
    }
  }

  async function unassignPropertyFromBrand(property: OrganizationProperty) {
    if (!selectedId || !selectedBrandId) return;
    setSaving(true);
    setError("");
    setNotice("");
    try {
    await organizationsApi.unassignPropertyFromBrand(
      selectedId,
      selectedBrandId,
      property.id,
    );
    setNotice("Property removed from brand.");
    await loadDetails(selectedId, propertyPage);
    } catch (caught) {
    setError(errorMessage(caught));
    } finally {
    setSaving(false);
    }
  }

  async function loadBrandOperationalReport() {
    if (!selectedId || !selectedBrandId) return;
    setSaving(true);
    setReportError("");
    try {
    const result = await organizationsApi.getBrandOperationalReport(
      selectedId,
      selectedBrandId,
      reportTimestamp(reportFrom),
      reportTimestamp(reportTo, true),
    );
    setOperationalReport(result);
    } catch (caught) {
    setReportError(errorMessage(caught));
    } finally {
    setSaving(false);
    }
  }

  async function loadBrandFinancialReport() {
    if (!selectedId || !selectedBrandId) return;
    setSaving(true);
    setReportError("");
    try {
    const result = await organizationsApi.getBrandFinancialReport(
      selectedId,
      selectedBrandId,
      reportTimestamp(reportFrom),
      reportTimestamp(reportTo, true),
    );
    setFinancialReport(result);
    } catch (caught) {
    setReportError(errorMessage(caught));
    } finally {
    setSaving(false);
    }
  }

  async function addMember(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!selectedId) return;
    setSaving(true);
    setError("");
    setNotice("");
    try {
      await organizationsApi.addMember(selectedId, memberEmail, memberRole);
      setMemberEmail("");
      setNotice("Organization member added.");
      await loadDetails(selectedId, propertyPage);
      await loadOrganizations();
    } catch (caught) {
      setError(errorMessage(caught));
    } finally {
      setSaving(false);
    }
  }

  async function changeMemberRole(
    member: OrganizationMember,
    role: OrganizationRole,
  ) {
    if (!selectedId || role === member.role) return;
    setSaving(true);
    setError("");
    setNotice("");
    try {
      await organizationsApi.updateMember(selectedId, member.user_id, role);
      setNotice("Member role updated.");
      await loadDetails(selectedId, propertyPage);
    } catch (caught) {
      setError(errorMessage(caught));
    } finally {
      setSaving(false);
    }
  }

  async function removeMember(member: OrganizationMember) {
    if (!selectedId) return;
    setSaving(true);
    setError("");
    setNotice("");
    try {
      await organizationsApi.removeMember(selectedId, member.user_id);
      setNotice("Member removed.");
      await loadDetails(selectedId, propertyPage);
      await loadOrganizations();
    } catch (caught) {
      setError(errorMessage(caught));
    } finally {
      setSaving(false);
    }
  }

  async function unlinkProperty(property: OrganizationProperty) {
    if (!selectedId) return;
    setSaving(true);
    setError("");
    setNotice("");
    try {
      await organizationsApi.unlinkProperty(selectedId, property.id);
      setNotice("Property removed from this organization.");
      await loadDetails(selectedId, propertyPage);
      await loadOrganizations();
    } catch (caught) {
      setError(errorMessage(caught));
    } finally {
      setSaving(false);
    }
  }

  async function grantBranchAccess(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!selectedId || !accessPropertyId || !branchMemberId) return;
    setSaving(true);
    setError("");
    setNotice("");
    try {
      await organizationsApi.addPropertyMember(
        selectedId,
        accessPropertyId,
        branchMemberId,
        branchMemberRole,
      );
      setBranchMemberId("");
      setNotice("Property access granted.");
      const result = await organizationsApi.listPropertyMembers(
        selectedId,
        accessPropertyId,
      );
      setBranchMembers(result);
    } catch (caught) {
      setError(errorMessage(caught));
    } finally {
      setSaving(false);
    }
  }

  async function changePropertyMemberRole(
    member: OrganizationMember,
    role: PropertyRole,
  ) {
    if (!selectedId || !accessPropertyId || role === member.role) return;
    setSaving(true);
    setError("");
    setNotice("");
    try {
      await organizationsApi.updatePropertyMemberRole(
        selectedId,
        accessPropertyId,
        member.user_id,
        role,
      );
      setNotice("Branch role updated.");
      const result = await organizationsApi.listPropertyMembers(
        selectedId,
        accessPropertyId,
      );
      setBranchMembers(result);
    } catch (caught) {
      setError(errorMessage(caught));
    } finally {
      setSaving(false);
    }
  }

  async function revokeBranchAccess(member: OrganizationMember) {
    if (!selectedId || !accessPropertyId) return;
    setSaving(true);
    setError("");
    setNotice("");
    try {
      await organizationsApi.removePropertyMember(
        selectedId,
        accessPropertyId,
        member.user_id,
      );
      setBranchMembers((current) =>
        current.filter((item) => item.user_id !== member.user_id),
      );
      setNotice("Property access removed.");
    } catch (caught) {
      setError(errorMessage(caught));
    } finally {
      setSaving(false);
    }
  }

  function updateForm(
    key: keyof OrganizationInput,
    value: string,
  ) {
    setForm((current) => ({ ...current, [key]: value }));
  }

  return (
    <div className="page organizations-page">
      <PageHeader
        title="Organizations"
        description="Manage hotel groups, organization-wide defaults, staff access, and branch oversight."
        actions={
          <Button
            type="button"
            variant="secondary"
            onClick={() => void refresh()}
            loading={loading}
            loadingLabel="Refreshing…"
          >
            Refresh
          </Button>
        }
      />

      {error ? <p role="alert" className="form-error">{error}</p> : null}
      {notice ? <p role="status" className="form-success">{notice}</p> : null}

      <Card>
        <CardHeader
          title="Hotel groups"
          description="Organizations you can access. Each group can oversee multiple properties."
        />
        <CardBody>
          {organizations.length > 0 ? (
            <Select
              label="Selected organization"
              value={selectedId}
              onChange={(event) => {
                setSelectedId(event.target.value);
                setPropertyPage(1);
                setNotice("");
              }}
            >
              {organizations.map((item) => (
                <option key={item.id} value={item.id}>
                  {item.name} ({item.property_count} properties)
                </option>
              ))}
            </Select>
          ) : (
            <EmptyState
              title={loading ? "Loading organizations" : "No organizations available"}
              description="Create an organization or ask an administrator to grant access."
            />
          )}
        </CardBody>
      </Card>

      {organization ? (
        <Card>
          <CardHeader
            title="Branch staff access"
            description="Organization membership does not automatically grant operational access. Assign staff to each branch explicitly."
          />
          <CardBody>
            {properties.length ? (
              <>
              <Select
                label="Branch"
                value={accessPropertyId}
                onChange={(event) => {
                  setAccessPropertyId(event.target.value);
                  setBranchMemberId("");
                }}
              >
                {properties.map((property) => (
                  <option key={property.id} value={property.id}>
                    {property.name}
                  </option>
                ))}
              </Select>

              <form
                onSubmit={(event) => void grantBranchAccess(event)}
                className="organization-form organization-form--compact"
                style={{ marginTop: "1rem" }}
              >
                <Select
                  label="Organization member"
                  value={branchMemberId}
                  onChange={(event) => setBranchMemberId(event.target.value)}
                  required
                >
                  <option value="">Select a member</option>
                  {members
                    .filter((member) =>
                      !branchMembers.some((assigned) => assigned.user_id === member.user_id),
                    )
                    .map((member) => (
                      <option key={member.user_id} value={member.user_id}>
                        {member.first_name} {member.last_name} — {member.email}
                      </option>
                    ))}
                </Select>
                <Select
                    label="Branch role"
                    value={branchMemberRole}
                    onChange={(event) => setBranchMemberRole(event.target.value as PropertyRole)}
                >
                    {propertyRoles.map((role) => (
                      <option key={role} value={role}>{role}</option>
                    ))}
                </Select>
                <Button
                  type="submit"
                  disabled={!branchMemberId}
                  loading={saving}
                  loadingLabel="Granting…"
                >
                  Grant branch access
                </Button>
              </form>

              {branchMembers.length ? (
                <Table caption="Staff with branch access" hoverable>
                  <TableHead>
                    <TableRow>
                      <TableHeaderCell>Staff member</TableHeaderCell>
                      <TableHeaderCell>Branch role</TableHeaderCell>
                      <TableHeaderCell align="right" actions>Action</TableHeaderCell>
                    </TableRow>
                  </TableHead>
                  <TableBody>
                    {branchMembers.map((member) => (
                      <TableRow key={member.user_id}>
                        <TableCell>
                          {member.first_name} {member.last_name}
                          <div className="text-muted">{member.email}</div>
                        </TableCell>
                        <TableCell>
                          <Select
                            aria-label={`Branch role for ${member.email}`}
                            value={member.role}
                            disabled={saving}
                            onChange={(event) => {
                              void changePropertyMemberRole(
                                member,
                                event.target.value as PropertyRole,
                              );
                            }}
                          >
                            {propertyRoles.map((role) => (
                              <option key={role} value={role}>{role}</option>
                            ))}
                          </Select>
                        </TableCell>
                        <TableCell align="right" actions>
                          <Button
                            type="button"
                            variant="secondary"
                            size="sm"
                            disabled={saving}
                            onClick={() => void revokeBranchAccess(member)}
                          >
                            Revoke
                          </Button>
                        </TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              ) : (
                <EmptyState
                  title="No staff assigned to this branch"
                  description="Choose an organization member above to grant access to this property's operations."
                />
              )}
              </>
            ) : (
              <EmptyState
                title="No branches available"
                description="Link a property before assigning staff access."
              />
            )}
          </CardBody>
        </Card>
      ) : null}

      <Card>
        <CardHeader
          title="Create organization"
          description="Platform administrators can create a new hotel group. The creator becomes its owner."
        />
        <CardBody>
          <form
            onSubmit={(event) => void createOrganization(event)}
            className="organization-form organization-form--compact"
          >
            <Input
              label="Organization name"
              value={newName}
              onChange={(event) => setNewName(event.target.value)}
              required
              maxLength={200}
            />
            <Input
              label="URL slug"
              value={newSlug}
              onChange={(event) => setNewSlug(event.target.value.toLowerCase())}
              required
              maxLength={200}
              pattern="[a-z0-9]+(-[a-z0-9]+)*"
              placeholder="hotel-group-name"
            />
            <Button type="submit" loading={saving} loadingLabel="Creating…">
              Create organization
            </Button>
          </form>
        </CardBody>
      </Card>

      {organization ? (
        <>
          <section className="page-grid page-grid--3" aria-label="Organization overview">
            <MetricCard label="Properties" value={organization.property_count} />
            <MetricCard label="Active properties" value={organization.active_property_count} />
            <MetricCard label="Organization members" value={organization.member_count} />
          </section>

          <Card>
            <CardHeader
              title="Group profile and settings"
              description="These settings establish organization defaults; property-level configuration remains independently managed."
            />
            <CardBody>
              <form
                onSubmit={(event) => void saveOrganization(event)}
                className="organization-form"
              >
                {inputFields.map((field) => (
                  <Input
                    key={field.key}
                    label={field.label}
                    type={field.type === "color" ? "text" : field.type ?? "text"}
                    value={form[field.key]}
                    onChange={(event) => updateForm(field.key, event.target.value)}
                    required={field.key === "name" || field.key === "slug"}
                    maxLength={field.key === "name" ? 200 : undefined}
                  />
                ))}
                <label className="organization-form__wide">
                  Description
                  <textarea
                    value={form.description}
                    onChange={(event) => updateForm("description", event.target.value)}
                    rows={3}
                    maxLength={4000}
                  />
                </label>
                <label className="organization-form__wide">
                  Inherited configuration (reservation, tax, communications, housekeeping)
                  <textarea
                    value={organizationConfigurationJSON}
                    onChange={(event) => setOrganizationConfigurationJSON(event.target.value)}
                    rows={8}
                    spellCheck={false}
                  />
                </label>
                <p className="organization-form__wide text-muted">
                  Organization settings are inherited by brands and branches. A brand or branch can override individual fields.
                </p>
                <div className="organization-form__actions">
                  <Button type="submit" loading={saving} loadingLabel="Saving…">
                    Save profile and settings
                  </Button>
                </div>
              </form>
            </CardBody>
          </Card>

          <Card>
            <CardHeader
              title="Properties and branches"
              description="Create a branch directly in this group or link an existing property. A property can belong to only one organization."
            />
            <CardBody>
              <form
                onSubmit={(event) => void createBranch(event)}
                className="organization-form"
              >
                <Input
                  label="Branch name"
                  value={branchForm.name}
                  onChange={(event) => setBranchForm((current) => ({
                    ...current,
                    name: event.target.value,
                  }))}
                  required
                  maxLength={200}
                />
                <Input
                  label="Branch slug"
                  value={branchForm.slug}
                  onChange={(event) => setBranchForm((current) => ({
                    ...current,
                    slug: event.target.value.toLowerCase(),
                  }))}
                  required
                  maxLength={200}
                  pattern="[a-z0-9]+(-[a-z0-9]+)*"
                />
                <Input
                  label="Timezone"
                  value={branchForm.timezone}
                  onChange={(event) => setBranchForm((current) => ({
                    ...current,
                    timezone: event.target.value,
                  }))}
                  required
                />
                <Input
                  label="Currency"
                  value={branchForm.currency}
                  onChange={(event) => setBranchForm((current) => ({
                    ...current,
                    currency: event.target.value.toUpperCase(),
                  }))}
                  required
                  maxLength={3}
                />
                <Input
                  label="City"
                  value={branchForm.city}
                  onChange={(event) => setBranchForm((current) => ({
                    ...current,
                    city: event.target.value,
                  }))}
                />
                <Input
                  label="Country code"
                  value={branchForm.country_code}
                  onChange={(event) => setBranchForm((current) => ({
                    ...current,
                    country_code: event.target.value.toUpperCase(),
                  }))}
                  maxLength={2}
                  pattern="[A-Z]{2}"
                  placeholder="ZA"
                />
                <Input
                  label="Check-in time"
                  type="time"
                  value={branchForm.check_in_time}
                  onChange={(event) => setBranchForm((current) => ({
                    ...current,
                    check_in_time: event.target.value,
                  }))}
                  required
                />
                <Input
                  label="Check-out time"
                  type="time"
                  value={branchForm.check_out_time}
                  onChange={(event) => setBranchForm((current) => ({
                    ...current,
                    check_out_time: event.target.value,
                  }))}
                  required
                />
                <Select
                  label="Brand"
                  value={branchForm.brand_id}
                  onChange={(event) => {
                    const selectedBrand = brands.find((item) => item.id === event.target.value);
                    setBranchForm((current) => ({
                      ...current,
                      brand_id: event.target.value,
                      check_in_time: selectedBrand?.policies?.check_in_time ||
                        timeInputValue(organization.default_check_in_time) ||
                        current.check_in_time,
                      check_out_time: selectedBrand?.policies?.check_out_time ||
                        timeInputValue(organization.default_check_out_time) ||
                        current.check_out_time,
                    }));
                  }}
                >
                  <option value="">No brand</option>
                  {brands.filter((brand) => brand.status === "ACTIVE").map((brand) => (
                    <option key={brand.id} value={brand.id}>{brand.name}</option>
                  ))}
                </Select>
                <div className="organization-form__actions">
                  <Button type="submit" loading={saving} loadingLabel="Creating branch…">
                    Create branch
                  </Button>
                </div>
              </form>

              <form
                onSubmit={(event) => void linkProperty(event)}
                className="organization-form organization-form--compact"
              >
                <Input
                  label="Property ID"
                  value={propertyId}
                  onChange={(event) => setPropertyId(event.target.value)}
                  required
                  minLength={32}
                  maxLength={32}
                  pattern="[a-fA-F0-9]{32}"
                />
                <Button type="submit" loading={saving} loadingLabel="Adding…">
                  Add branch
                </Button>
              </form>

              {properties.length ? (
                <>
                  <Table caption="Organization properties" hoverable>
                    <TableHead>
                      <TableRow>
                        <TableHeaderCell>Property</TableHeaderCell>
                        <TableHeaderCell>Status</TableHeaderCell>
                        <TableHeaderCell>Location</TableHeaderCell>
                        <TableHeaderCell>Timezone / currency</TableHeaderCell>
                        <TableHeaderCell>Brand</TableHeaderCell>
                        <TableHeaderCell align="right" actions>Action</TableHeaderCell>
                      </TableRow>
                    </TableHead>
                    <TableBody>
                      {properties.map((property) => (
                        <TableRow key={property.id}>
                          <TableCell>
                            <strong>{property.name}</strong>
                            <div className="text-muted">{property.slug}</div>
                          </TableCell>
                          <TableCell>{property.status}</TableCell>
                          <TableCell>
                            {[property.city, property.country_code].filter(Boolean).join(", ") || "—"}
                          </TableCell>
                          <TableCell>{property.timezone} · {property.currency}</TableCell>
                          <TableCell>{property.brand_name || "—"}</TableCell>
                          <TableCell align="right" actions>
                            <Button
                              type="button"
                              variant="secondary"
                              size="sm"
                              disabled={saving}
                              onClick={() => void unlinkProperty(property)}
                            >
                              Remove
                            </Button>
                          </TableCell>
                        </TableRow>
                      ))}
                    </TableBody>
                  </Table>
                  <div className="organization-pagination">
                    <Button
                      type="button"
                      variant="secondary"
                      size="sm"
                      disabled={propertyPage <= 1 || loading}
                      onClick={() => setPropertyPage((page) => page - 1)}
                    >
                      Previous
                    </Button>
                    <span>Page {propertyPage} of {propertyTotalPages}</span>
                    <Button
                      type="button"
                      variant="secondary"
                      size="sm"
                      disabled={propertyPage >= propertyTotalPages || loading}
                      onClick={() => setPropertyPage((page) => page + 1)}
                    >
                      Next
                    </Button>
                  </div>
                </>
              ) : (
                <EmptyState
                  title="No properties linked"
                  description="Link an existing property to begin multi-property oversight."
                />
              )}
            </CardBody>
          </Card>

          <Card>
            <CardHeader
              title="Brand management"
              description="Configure brand identity, shared standards, policy defaults, property assignment, and consolidated reports."
            />
            <CardBody>
              <form
                onSubmit={(event) => void createBrand(event)}
                className="organization-form organization-form--compact"
              >
                <Input
                  label="New brand name"
                  value={newBrandName}
                  onChange={(event) => setNewBrandName(event.target.value)}
                  required
                  maxLength={200}
                />
                <Input
                  label="New brand slug"
                  value={newBrandSlug}
                  onChange={(event) => setNewBrandSlug(event.target.value.toLowerCase())}
                  required
                  maxLength={200}
                  pattern="[a-z0-9]+(-[a-z0-9]+)*"
                  placeholder="brand-name"
                />
                <Button type="submit" loading={saving} loadingLabel="Creating…">
                  Create brand
                </Button>
              </form>

              {brands.length ? (
                <>
                  <Select
                    label="Selected brand"
                    value={selectedBrandId}
                    onChange={(event) => setSelectedBrandId(event.target.value)}
                  >
                    {brands.map((brand) => (
                      <option key={brand.id} value={brand.id}>
                        {brand.name} ({brand.property_count} properties · {brand.status.toLowerCase()})
                      </option>
                    ))}
                  </Select>

                  <form
                    onSubmit={(event) => void saveBrand(event)}
                    className="organization-form"
                    style={{ marginTop: "1rem" }}
                  >
                    <Input
                      label="Brand name"
                      value={brandForm.name}
                      onChange={(event) => setBrandForm((current) => ({
                        ...current,
                        name: event.target.value,
                      }))}
                      required
                      maxLength={200}
                    />
                    <Input
                      label="Brand slug"
                      value={brandForm.slug}
                      onChange={(event) => setBrandForm((current) => ({
                        ...current,
                        slug: event.target.value.toLowerCase(),
                      }))}
                      required
                      maxLength={200}
                      pattern="[a-z0-9]+(-[a-z0-9]+)*"
                    />
                    <Input
                      label="Logo object key"
                      value={brandForm.logo_object_key}
                      onChange={(event) => setBrandForm((current) => ({
                        ...current,
                        logo_object_key: event.target.value,
                      }))}
                      maxLength={512}
                    />
                    <Input
                      label="Primary color"
                      value={brandForm.primary_color}
                      onChange={(event) => setBrandForm((current) => ({
                        ...current,
                        primary_color: event.target.value,
                      }))}
                      placeholder="#123456"
                    />
                    <Select
                      label="Brand status"
                      value={brandForm.status}
                      onChange={(event) => setBrandForm((current) => ({
                        ...current,
                        status: event.target.value,
                      }))}
                    >
                      <option value="ACTIVE">Active</option>
                      <option value="INACTIVE">Inactive</option>
                    </Select>
                    <label className="organization-form__wide">
                      Description
                      <textarea
                        value={brandForm.description}
                        onChange={(event) => setBrandForm((current) => ({
                          ...current,
                          description: event.target.value,
                        }))}
                        rows={3}
                        maxLength={4000}
                      />
                    </label>
                    <Input
                      label="Default check-in time"
                      type="time"
                      value={brandForm.policies.check_in_time}
                      onChange={(event) => setBrandForm((current) => ({
                        ...current,
                        policies: { ...current.policies, check_in_time: event.target.value },
                      }))}
                    />
                    <Input
                      label="Default check-out time"
                      type="time"
                      value={brandForm.policies.check_out_time}
                      onChange={(event) => setBrandForm((current) => ({
                        ...current,
                        policies: { ...current.policies, check_out_time: event.target.value },
                      }))}
                    />
                    <Input
                      label="Minimum guest age"
                      type="number"
                      min={0}
                      max={120}
                      value={brandForm.policies.minimum_guest_age ?? ""}
                      onChange={(event) => setBrandForm((current) => ({
                        ...current,
                        policies: {
                          ...current.policies,
                          minimum_guest_age: event.target.value === ""
                            ? null
                            : Number(event.target.value),
                        },
                      }))}
                    />
                    {([
                      ["check_in", "Check-in policy"],
                      ["check_out", "Check-out policy"],
                      ["cancellation", "Cancellation policy"],
                    ] as const).map(([key, label]) => (
                      <label key={key} className="organization-form__wide">
                        {label}
                        <textarea
                          value={brandForm.policies[key]}
                          onChange={(event) => setBrandForm((current) => ({
                            ...current,
                            policies: { ...current.policies, [key]: event.target.value },
                          }))}
                          rows={3}
                          maxLength={4000}
                        />
                      </label>
                    ))}
                    <label className="organization-form__wide">
                      Brand standards (JSON array: code, name, description, required)
                      <textarea
                        value={standardsJSON}
                        onChange={(event) => setStandardsJSON(event.target.value)}
                        rows={8}
                        spellCheck={false}
                      />
                    </label>
                    <label className="organization-form__wide">
                      Inherited configuration (partial JSON; overrides organization values)
                      <textarea
                        value={brandConfigurationJSON}
                        onChange={(event) => setBrandConfigurationJSON(event.target.value)}
                        rows={8}
                        spellCheck={false}
                      />
                    </label>
                    <p className="organization-form__wide text-muted">
                      Shared policies are defaults for new branches; changing them does not overwrite existing property settings.
                      Configuration values inherit field by field from the organization, with branch overrides taking precedence.
                      Standards are centrally maintained guidance and are not an automated compliance audit.
                    </p>
                    <div className="organization-form__actions">
                      <Button type="submit" loading={saving} loadingLabel="Saving…">
                        Save brand settings
                      </Button>
                    </div>
                  </form>

                  <div className="organization-form organization-form--compact" style={{ marginTop: "1.5rem" }}>
                    <Select
                      label="Assign property to this brand"
                      value={brandPropertyId}
                      onChange={(event) => setBrandPropertyId(event.target.value)}
                    >
                      <option value="">Select an unassigned property</option>
                      {properties
                        .filter((property) => !property.brand_id)
                        .map((property) => (
                          <option key={property.id} value={property.id}>
                            {property.name}
                          </option>
                        ))}
                    </Select>
                    <Button
                      type="button"
                      disabled={!brandPropertyId || saving}
                      loading={saving}
                      loadingLabel="Assigning…"
                      onClick={() => void assignPropertyToBrand()}
                    >
                      Assign property
                    </Button>
                  </div>
                  <Table caption={`Properties assigned to ${brandForm.name}`} hoverable>
                    <TableHead>
                      <TableRow>
                        <TableHeaderCell>Property</TableHeaderCell>
                        <TableHeaderCell>Status</TableHeaderCell>
                        <TableHeaderCell align="right" actions>Action</TableHeaderCell>
                      </TableRow>
                    </TableHead>
                    <TableBody>
                      {properties.filter((property) => property.brand_id === selectedBrandId).map((property) => (
                        <TableRow key={property.id}>
                          <TableCell>{property.name}</TableCell>
                          <TableCell>{property.status}</TableCell>
                          <TableCell align="right" actions>
                            <Button
                              type="button"
                              variant="secondary"
                              size="sm"
                              disabled={saving}
                              onClick={() => void unassignPropertyFromBrand(property)}
                            >
                              Remove brand
                            </Button>
                          </TableCell>
                        </TableRow>
                      ))}
                    </TableBody>
                  </Table>

                  <div className="organization-form organization-form--compact" style={{ marginTop: "1.5rem" }}>
                    <Input
                      label="Report from"
                      type="date"
                      value={reportFrom}
                      onChange={(event) => setReportFrom(event.target.value)}
                      required
                    />
                    <Input
                      label="Report to"
                      type="date"
                      value={reportTo}
                      onChange={(event) => setReportTo(event.target.value)}
                      required
                    />
                    <Button
                      type="button"
                      variant="secondary"
                      disabled={saving}
                      onClick={() => void loadBrandOperationalReport()}
                    >
                      Load operational report
                    </Button>
                    <Button
                      type="button"
                      variant="secondary"
                      disabled={saving}
                      onClick={() => void loadBrandFinancialReport()}
                    >
                      Load financial report
                    </Button>
                  </div>
                  {reportError ? <p role="alert" className="form-error">{reportError}</p> : null}
                  {operationalReport ? (
                    <>
                      <h3>Operational report</h3>
                      <section className="page-grid page-grid--3" aria-label="Brand operational report">
                        <MetricCard label="Properties" value={operationalReport.property_count} />
                        <MetricCard label="Active properties" value={operationalReport.active_property_count} />
                        <MetricCard label="Reservations" value={operationalReport.reservations.total} />
                        <MetricCard label="Pending reservations" value={operationalReport.reservations.pending} />
                        <MetricCard label="Confirmed reservations" value={operationalReport.reservations.confirmed} />
                        <MetricCard label="Cancelled reservations" value={operationalReport.reservations.cancelled} />
                        <MetricCard label="Stays in period" value={operationalReport.stays.total} />
                        <MetricCard label="Checked out" value={operationalReport.stays.checked_out} />
                        <MetricCard label="In-house stays" value={operationalReport.stays.in_house} />
                        <MetricCard label="Active rooms" value={operationalReport.rooms.total} />
                        <MetricCard label="Available rooms" value={operationalReport.rooms.available} />
                        <MetricCard label="Occupied rooms" value={operationalReport.rooms.occupied} />
                        <MetricCard label="Dirty rooms" value={operationalReport.rooms.dirty} />
                        <MetricCard label="Out-of-order rooms" value={operationalReport.rooms.out_of_order} />
                      </section>
                    </>
                  ) : null}
                  {financialReport ? (
                    <>
                      <h3>Financial report</h3>
                      {financialReport.invoices.length ? (
                        <Table caption="Brand invoices by currency">
                          <TableHead>
                            <TableRow>
                              <TableHeaderCell>Currency</TableHeaderCell>
                              <TableHeaderCell>Invoices</TableHeaderCell>
                              <TableHeaderCell>Invoiced (minor units)</TableHeaderCell>
                              <TableHeaderCell>Paid (minor units)</TableHeaderCell>
                              <TableHeaderCell>Outstanding (minor units)</TableHeaderCell>
                            </TableRow>
                          </TableHead>
                          <TableBody>
                            {financialReport.invoices.map((item) => (
                              <TableRow key={item.currency}>
                                <TableCell>{item.currency}</TableCell>
                                <TableCell>{item.invoice_count}</TableCell>
                                <TableCell>{item.invoiced_minor}</TableCell>
                                <TableCell>{item.paid_minor}</TableCell>
                                <TableCell>{item.outstanding_minor}</TableCell>
                              </TableRow>
                            ))}
                          </TableBody>
                        </Table>
                      ) : <p className="text-muted">No invoices in this reporting period.</p>}
                    </>
                  ) : null}
                </>
              ) : (
                <EmptyState
                  title="No brands configured"
                  description="Create a brand to configure shared standards and policies, assign branches, and run cross-property reports."
                />
              )}
            </CardBody>
          </Card>

          <Card>
            <CardHeader
              title="Organization access"
              description="Add an existing staff account by email and assign its organization-level role."
            />
            <CardBody>
              <form
                onSubmit={(event) => void addMember(event)}
                className="organization-form organization-form--compact"
              >
                <Input
                  label="Staff email"
                  type="email"
                  value={memberEmail}
                  onChange={(event) => setMemberEmail(event.target.value)}
                  required
                />
                <Select
                  label="Organization role"
                  value={memberRole}
                  onChange={(event) => setMemberRole(event.target.value as OrganizationRole)}
                >
                  {organizationRoles.map((role) => (
                    <option key={role} value={role}>{role}</option>
                  ))}
                </Select>
                <Button type="submit" loading={saving} loadingLabel="Adding…">
                  Add member
                </Button>
              </form>

              {members.length ? (
                <Table caption="Organization members" hoverable>
                  <TableHead>
                    <TableRow>
                      <TableHeaderCell>Staff member</TableHeaderCell>
                      <TableHeaderCell>Role</TableHeaderCell>
                      <TableHeaderCell align="right" actions>Action</TableHeaderCell>
                    </TableRow>
                  </TableHead>
                  <TableBody>
                    {members.map((member) => (
                      <TableRow key={member.user_id}>
                        <TableCell>
                          <strong>{member.first_name} {member.last_name}</strong>
                          <div className="text-muted">{member.email}</div>
                        </TableCell>
                        <TableCell>
                          <Select
                            aria-label={`Role for ${member.email}`}
                            value={member.role}
                            disabled={saving}
                            onChange={(event) => {
                              void changeMemberRole(
                                member,
                                event.target.value as OrganizationRole,
                              );
                            }}
                          >
                            {organizationRoles.map((role) => (
                              <option key={role} value={role}>{role}</option>
                            ))}
                          </Select>
                        </TableCell>
                        <TableCell align="right" actions>
                          <Button
                            type="button"
                            variant="secondary"
                            size="sm"
                            disabled={
                              saving ||
                              (member.role === "ORGANIZATION_OWNER" &&
                                members.filter((item) => item.role === "ORGANIZATION_OWNER").length === 1)
                            }
                            onClick={() => void removeMember(member)}
                          >
                            Remove
                          </Button>
                        </TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              ) : (
                <EmptyState
                  title="No organization members"
                  description="At least one owner is automatically assigned when the organization is created."
                />
              )}
            </CardBody>
          </Card>

          <GroupOperationalReport key={organization.id} organizationId={organization.id} />
          <StaffProfilesPanel organizationId={organization.id} />
        </>
      ) : null}
    </div>
  );
}

function MetricCard({ label, value }: { label: string; value: number }) {
  return (
    <Card>
      <CardHeader title={label} />
      <CardBody>
        <strong className="organization-metric">{value}</strong>
      </CardBody>
    </Card>
  );
}

function toInput(organization: Organization): OrganizationInput {
  return {
    name: organization.name,
    slug: organization.slug,
    legal_name: organization.legal_name ?? "",
    description: organization.description ?? "",
    contact_email: organization.contact_email ?? "",
    contact_phone: organization.contact_phone ?? "",
    website_url: organization.website_url ?? "",
    logo_object_key: organization.logo_object_key ?? "",
    default_timezone: organization.default_timezone ?? "",
    default_currency: organization.default_currency ?? "",
    default_locale: organization.default_locale ?? "",
    default_check_in_time: timeInputValue(organization.default_check_in_time),
    default_check_out_time: timeInputValue(organization.default_check_out_time),
    primary_color: organization.primary_color ?? "",
    configuration: organization.configuration ?? {},
  };
}

function timeInputValue(value: string | null | undefined, fallback = ""): string {
  const normalized = value?.trim() ?? "";
  return normalized ? normalized.slice(0, 5) : fallback;
}

function emptyBrandInput(): BrandInput {
  return {
    name: "",
    slug: "",
    description: "",
    logo_object_key: "",
    primary_color: "",
    standards: [],
    policies: {
      check_in_time: "",
      check_out_time: "",
      check_in: "",
      check_out: "",
      cancellation: "",
      minimum_guest_age: null,
    },
    configuration: {},
    status: "ACTIVE",
  };
}

function toBrandInput(brand: Brand): BrandInput {
  return {
    name: brand.name,
    slug: brand.slug,
    description: brand.description,
    logo_object_key: brand.logo_object_key,
    primary_color: brand.primary_color,
    standards: brand.standards,
    policies: {
      check_in_time: brand.policies.check_in_time ?? "",
      check_out_time: brand.policies.check_out_time ?? "",
      check_in: brand.policies.check_in ?? "",
      check_out: brand.policies.check_out ?? "",
      cancellation: brand.policies.cancellation ?? "",
      minimum_guest_age: brand.policies.minimum_guest_age ?? null,
    },
    configuration: brand.configuration ?? {},
    status: brand.status,
  };
}

function parseConfiguration(value: string): HotelConfiguration {
  let parsed: unknown;
  try {
    parsed = JSON.parse(value);
  } catch {
    throw new Error("Configuration must be valid JSON.");
  }
  if (typeof parsed !== "object" || parsed === null || Array.isArray(parsed)) {
    throw new Error("Configuration must be a JSON object.");
  }
  return parsed as HotelConfiguration;
}

function parseStandards(value: string): BrandStandard[] {
  let parsed: unknown;
  try {
    parsed = JSON.parse(value);
  } catch {
    throw new Error("Brand standards must be valid JSON.");
  }
  if (!Array.isArray(parsed)) {
    throw new Error("Brand standards must be a JSON array.");
  }
  return parsed.map((item, index) => {
    if (
      typeof item !== "object" ||
      item === null ||
      typeof item.code !== "string" ||
      typeof item.name !== "string" ||
      typeof item.description !== "string" ||
      typeof item.required !== "boolean"
    ) {
      throw new Error(`Brand standard ${index + 1} needs code, name, description, and required fields.`);
    }
    return {
      code: item.code,
      name: item.name,
      description: item.description,
      required: item.required,
    };
  });
}

function currentMonthStart(): string {
  const now = new Date();
  return new Date(Date.UTC(now.getUTCFullYear(), now.getUTCMonth(), 1))
    .toISOString()
    .slice(0, 10);
}

function todayUTC(): string {
  return new Date().toISOString().slice(0, 10);
}

function reportTimestamp(value: string, endOfDay = false): string {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(value) || Number.isNaN(Date.parse(`${value}T00:00:00Z`))) {
    throw new Error("Choose a valid reporting date range.");
  }
  return `${value}T${endOfDay ? "23:59:59" : "00:00:00"}Z`;
}

function errorMessage(error: unknown): string {
  if (error instanceof Error) return error.message;
  return "The organization or brand request failed.";
}
