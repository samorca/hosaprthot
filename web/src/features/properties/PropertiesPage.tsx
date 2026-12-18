import {
  useCallback,
  useEffect,
  useMemo,
  useState,
  type FormEvent,
} from "react";

import {
  EmptyState,
} from "@/components/common/EmptyState";

import {
  ErrorState,
} from "@/components/common/ErrorState";

import {
  LoadingState,
} from "@/components/common/LoadingState";

import {
  PageHeader,
} from "@/components/common/PageHeader";

import {
  Badge,
  StatusBadge,
} from "@/components/ui/Badge";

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
  Modal,
} from "@/components/ui/Modal";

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
  propertiesApi,
} from "@/features/properties/api";

import {
  propertyDisplayName,
  type CreatePropertyInput,
  type Property,
  type PropertyConfiguration,
  type PropertyStatus,
} from "@/features/properties/types";
import type {
  HotelConfiguration,
} from "@/types/hotel-configuration";

import {
  useAsync,
} from "@/hooks/useAsync";

import {
  formatDate,
} from "@/lib/date";

import {
  getSelectedPropertyId,
  setSelectedPropertyId,
} from "@/lib/storage";

const PAGE_SIZE = 20;

type StatusFilter =
  | ""
  | "ACTIVE"
  | "INACTIVE"
  | "SUSPENDED";

export function PropertiesPage() {
  const [createOpen, setCreateOpen] = useState(false);
  const [createDraft, setCreateDraft] = useState<CreatePropertyInput>(
    newPropertyDraft(),
  );
  const [slugEdited, setSlugEdited] = useState(false);
  const [createSaving, setCreateSaving] = useState(false);
  const [createError, setCreateError] = useState("");
  const [createNotice, setCreateNotice] = useState("");

  const [page, setPage] =
    useState(1);

  const [search, setSearch] =
    useState("");

  const [
    statusFilter,
    setStatusFilter,
  ] = useState<StatusFilter>("");

  const [
    selectedPropertyId,
    setSelectedPropertyIdState,
  ] = useState<string | null>(
    getSelectedPropertyId,
  );
  const [propertyConfiguration, setPropertyConfiguration] =
    useState<PropertyConfiguration | null>(null);
  const [propertyOverridesJSON, setPropertyOverridesJSON] =
    useState("{}");
  const [configurationLoading, setConfigurationLoading] =
    useState(false);
  const [configurationSaving, setConfigurationSaving] =
    useState(false);
  const [configurationError, setConfigurationError] =
    useState("");
  const [configurationNotice, setConfigurationNotice] =
    useState("");

  const loadProperties =
    useAsync<
      Awaited<
        ReturnType<
          typeof propertiesApi.list
        >
      >,
      readonly [
        number,
        string,
        StatusFilter,
      ]
    >(
      (
        signal,
        requestedPage,
        requestedSearch,
        requestedStatus,
      ) =>
        propertiesApi.list(
          {
            page:
              requestedPage,

            pageSize:
              PAGE_SIZE,

            search:
              requestedSearch ||
              undefined,

            status:
              requestedStatus ||
              undefined,
          },
          signal,
        ),
      {
        keepPreviousData: true,
      },
    );

  const refresh =
    useCallback(() => {
      void loadProperties.execute(
        page,
        search,
        statusFilter,
      );
    }, [
      loadProperties.execute,
      page,
      search,
      statusFilter,
    ]);

  useEffect(() => {
    const timeout =
      window.setTimeout(
        () => {
          void loadProperties.execute(
            page,
            search,
            statusFilter,
          );
        },
        search ? 250 : 0,
      );

    return () => {
      window.clearTimeout(
        timeout,
      );
    };
  }, [
    loadProperties.execute,
    page,
    search,
    statusFilter,
  ]);

  const properties =
    loadProperties.data
      ?.properties ??
    [];
  const selectedProperty = properties.find(
    (property) => property.id === selectedPropertyId,
  );

  const meta =
    loadProperties.data
      ?.meta;

  const totalItems =
    meta?.total_items ??
    properties.length;

  const totalPages =
    Math.max(
      1,
      meta?.total_pages ??
        1,
    );

  const activeCount =
    useMemo(
      () =>
        properties.filter(
          (property) =>
            property.status
              ?.trim()
              .toUpperCase() ===
            "ACTIVE",
        ).length,
      [properties],
    );

  const selectProperty =
    useCallback(
      (
        property: Property,
      ) => {
        setSelectedPropertyId(
          property.id,
        );

        setSelectedPropertyIdState(
          property.id,
        );
      },
      [],
    );

  useEffect(() => {
    if (!selectedPropertyId) {
      setPropertyConfiguration(null);
      setPropertyOverridesJSON("{}");
      return;
    }
    let active = true;
    setConfigurationLoading(true);
    setConfigurationError("");
    void propertiesApi.getConfiguration(selectedPropertyId)
      .then((result) => {
        if (!active) return;
        setPropertyConfiguration(result);
        setPropertyOverridesJSON(JSON.stringify(result.overrides ?? {}, null, 2));
      })
      .catch((caught: unknown) => {
        if (!active) return;
        setConfigurationError(
          caught instanceof Error ? caught.message : "Could not load property configuration.",
        );
        setPropertyConfiguration(null);
      })
      .finally(() => {
        if (active) setConfigurationLoading(false);
      });
    return () => {
      active = false;
    };
  }, [selectedPropertyId]);

  async function savePropertyOverrides(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!selectedPropertyId) return;
    setConfigurationSaving(true);
    setConfigurationError("");
    setConfigurationNotice("");
    try {
      const overrides = parseHotelConfiguration(propertyOverridesJSON);
      const result = await propertiesApi.updateConfiguration(
        selectedPropertyId,
        overrides,
      );
      setPropertyConfiguration(result);
      setPropertyOverridesJSON(JSON.stringify(result.overrides ?? {}, null, 2));
      setConfigurationNotice("Branch overrides saved.");
    } catch (caught) {
      setConfigurationError(
        caught instanceof Error ? caught.message : "Could not save property configuration.",
      );
    } finally {
      setConfigurationSaving(false);
    }
  }

  async function createProperty(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setCreateSaving(true);
    setCreateError("");
    setCreateNotice("");
    try {
      const property = await propertiesApi.create(createDraft);
      setCreateOpen(false);
      setCreateDraft(newPropertyDraft());
      setSlugEdited(false);
      setPage(1);
      setSearch("");
      setStatusFilter("");
      selectProperty(property);
      setCreateNotice(
        `${property.name} was added as ${property.status.toLowerCase()}. Complete its setup, then link it to an organization if it is a branch.`,
      );
    } catch (caught) {
      setCreateError(
        caught instanceof Error
          ? caught.message
          : "Could not add the property.",
      );
    } finally {
      setCreateSaving(false);
    }
  }

  const changeSearch =
    useCallback(
      (
        value: string,
      ) => {
        setPage(1);
        setSearch(value);
      },
      [],
    );

  const changeStatus =
    useCallback(
      (
        value: string,
      ) => {
        setPage(1);

        setStatusFilter(
          value as StatusFilter,
        );
      },
      [],
    );

  const hasFilters =
    search.trim() !== "" ||
    statusFilter !== "";

  return (
    <div className="page properties-page">
      <PageHeader
        title="Properties"
        description="Manage properties for Gold Crown Intl."
        context={
          <Badge variant="neutral">
            {totalItems}{" "}
            {totalItems === 1
              ? "property"
              : "properties"}
          </Badge>
        }
        actions={
          <Button
            type="button"
            onClick={() => {
              setCreateDraft(newPropertyDraft());
              setSlugEdited(false);
              setCreateError("");
              setCreateNotice("");
              setCreateOpen(true);
            }}
          >
            Add property
          </Button>
        }
      />

      {createNotice ? (
        <p role="status" className="form-success">{createNotice}</p>
      ) : null}

      <section
        className="page-grid page-grid--2"
        aria-label="Property overview"
        style={{
          marginBottom: "1rem",
        }}
      >
        <Card>
          <CardHeader
            title="Visible properties"
            description="Properties available to the current account."
          />

          <CardBody>
            <div
              className="properties-page__metric"
              style={{
                fontSize: "1.75rem",
                fontWeight: 800,
                letterSpacing:
                  "-0.025em",
              }}
            >
              {totalItems}
            </div>
          </CardBody>
        </Card>

        <Card>
          <CardHeader
            title="Active on this page"
            description="Operational properties in the current result set."
          />

          <CardBody>
            <div
              className="properties-page__metric"
              style={{
                fontSize: "1.75rem",
                fontWeight: 800,
                letterSpacing:
                  "-0.025em",
              }}
            >
              {activeCount}
            </div>
          </CardBody>
        </Card>
      </section>

      <Card>
        <CardHeader
          title="Property directory"
          description="Select a property to use it as your current workspace context."
          action={
            <Button
              variant="secondary"
              size="sm"
              onClick={refresh}
              loading={
                loadProperties.isLoading &&
                properties.length > 0
              }
              loadingLabel="Refreshing…"
            >
              Refresh
            </Button>
          }
        />

        <CardBody>
          <div
            className="properties-page__filters"
            style={{
              display: "grid",
              gridTemplateColumns:
                "minmax(14rem, 1fr) minmax(12rem, 16rem)",
              gap: "0.75rem",
              marginBottom:
                "1rem",
            }}
          >
            <Input
              type="search"
              label="Search"
              placeholder="Search properties"
              value={search}
              onChange={(
                event,
              ) => {
                changeSearch(
                  event.target.value,
                );
              }}
            />

            <Select
              label="Status"
              value={statusFilter}
              onChange={(
                event,
              ) => {
                changeStatus(
                  event.target.value,
                );
              }}
            >
              <option value="">
                All statuses
              </option>

              <option value="ACTIVE">
                Active
              </option>

              <option value="INACTIVE">
                Inactive
              </option>

              <option value="SUSPENDED">
                Suspended
              </option>
            </Select>
          </div>

          {loadProperties.isLoading &&
          properties.length === 0 ? (
            <LoadingState
              message="Loading properties…"
              description="Retrieving the properties available to your account."
            />
          ) : null}

          {loadProperties.isError ? (
            <ErrorState
              error={
                loadProperties.error
              }
              onRetry={
                loadProperties.retry
              }
            />
          ) : null}

          {loadProperties.isSuccess &&
          properties.length === 0 ? (
            <EmptyState
              title={
                hasFilters
                  ? "No matching properties"
                  : "No properties available"
              }
              description={
                hasFilters
                  ? "No properties match the current search and status filters."
                  : "There are no properties available to this account."
              }
              action={
                hasFilters ? (
                  <Button
                    variant="secondary"
                    onClick={() => {
                      setSearch("");
                      setStatusFilter("");
                      setPage(1);
                    }}
                  >
                    Clear filters
                  </Button>
                ) : undefined
              }
            />
          ) : null}

          {properties.length > 0 ? (
            <>
              <Table
                caption="Gold Crown Intl properties"
                hoverable
              >
                <TableHead>
                  <TableRow>
                    <TableHeaderCell>
                      Property
                    </TableHeaderCell>

                    <TableHeaderCell>
                      Status
                    </TableHeaderCell>

                    <TableHeaderCell>
                      Timezone
                    </TableHeaderCell>

                    <TableHeaderCell>
                      Currency
                    </TableHeaderCell>

                    <TableHeaderCell>
                      Created
                    </TableHeaderCell>

                    <TableHeaderCell
                      align="right"
                      actions
                    >
                      Workspace
                    </TableHeaderCell>
                  </TableRow>
                </TableHead>

                <TableBody>
                  {properties.map(
                    (
                      property,
                    ) => {
                      const selected =
                        property.id ===
                        selectedPropertyId;

                      return (
                        <TableRow
                          key={
                            property.id
                          }
                          selected={
                            selected
                          }
                        >
                          <TableCell>
                            <div
                              style={{
                                color:
                                  "var(--color-gray-900)",
                                fontWeight:
                                  750,
                              }}
                            >
                              {propertyDisplayName(
                                property,
                              )}
                            </div>

                            {property.slug ? (
                              <div
                                style={{
                                  marginTop:
                                    "0.15rem",
                                  color:
                                    "var(--text-muted)",
                                  fontSize:
                                    "0.68rem",
                                }}
                              >
                                {
                                  property.slug
                                }
                              </div>
                            ) : null}
                          </TableCell>

                          <TableCell>
                            <StatusBadge
                              status={
                                property.status
                              }
                            />
                          </TableCell>

                          <TableCell
                            noWrap
                          >
                            {property.timezone ||
                              "—"}
                          </TableCell>

                          <TableCell
                            noWrap
                          >
                            {property.currency ||
                              "—"}
                          </TableCell>

                          <TableCell
                            noWrap
                          >
                            {formatDate(
                              property.created_at,
                            )}
                          </TableCell>

                          <TableCell
                            align="right"
                            actions
                          >
                            {selected ? (
                              <Badge
                                variant="success"
                                dot
                              >
                                Selected
                              </Badge>
                            ) : (
                              <Button
                                variant="secondary"
                                size="sm"
                                onClick={() => {
                                  selectProperty(
                                    property,
                                  );
                                }}
                              >
                                Select
                              </Button>
                            )}
                          </TableCell>
                        </TableRow>
                      );
                    },
                  )}
                </TableBody>
              </Table>

              <PropertyPagination
                page={page}
                totalPages={
                  totalPages
                }
                totalItems={
                  totalItems
                }
                loading={
                  loadProperties.isLoading
                }
                onPrevious={() => {
                  setPage(
                    (current) =>
                      Math.max(
                        1,
                        current - 1,
                      ),
                  );
                }}
                onNext={() => {
                  setPage(
                    (current) =>
                      Math.min(
                        totalPages,
                        current + 1,
                      ),
                  );
                }}
              />
            </>
          ) : null}
        </CardBody>
      </Card>
      {selectedPropertyId ? (
        <Card>
          <CardHeader
            title={`Configuration inheritance${selectedProperty ? ` · ${propertyDisplayName(selectedProperty)}` : ""}`}
            description="Effective settings merge organization defaults, brand settings, then branch overrides. Omit a setting from the override JSON to inherit it again."
          />
          <CardBody>
            {configurationError ? (
              <p role="alert" className="form-error">{configurationError}</p>
            ) : null}
            {configurationNotice ? (
              <p role="status" className="form-success">{configurationNotice}</p>
            ) : null}
            {configurationLoading ? <p>Loading inherited configuration…</p> : null}
            {propertyConfiguration ? (
              <>
                <p className="text-muted">
                  Organization: {propertyConfiguration.organization_id || "not linked"}
                  {" · "}
                  Brand: {propertyConfiguration.brand_id || "not assigned"}
                </p>
                <h3>Effective configuration</h3>
                <pre className="property-configuration-preview">
                  {JSON.stringify(propertyConfiguration.effective, null, 2)}
                </pre>
                <h3>Field sources</h3>
                <ul>
                  {Object.entries(propertyConfiguration.sources).map(([field, source]) => (
                    <li key={field}>{field}: {source}</li>
                  ))}
                </ul>
                <form onSubmit={(event) => void savePropertyOverrides(event)}>
                  <label className="organization-form__wide">
                    Branch overrides (JSON)
                    <textarea
                      value={propertyOverridesJSON}
                      onChange={(event) => setPropertyOverridesJSON(event.target.value)}
                      rows={12}
                      spellCheck={false}
                      aria-describedby="property-override-help"
                    />
                  </label>
                  <p id="property-override-help" className="text-muted">
                    Example: {`{"tax":{"rate_basis_points":1500}}`}. Use an empty object to remove all branch overrides.
                  </p>
                  <Button
                    type="submit"
                    loading={configurationSaving}
                    loadingLabel="Saving…"
                  >
                    Save branch overrides
                  </Button>
                </form>
              </>
            ) : null}
          </CardBody>
        </Card>
      ) : null}

      <Modal
        open={createOpen}
        title="Add property"
        description="New properties start inactive and unpublished so you can finish setup before opening them to staff or guests."
        size="lg"
        onClose={() => {
          if (!createSaving) setCreateOpen(false);
        }}
        closeDisabled={createSaving}
        footer={
          <>
            <Button
              type="button"
              variant="secondary"
              disabled={createSaving}
              onClick={() => setCreateOpen(false)}
            >
              Cancel
            </Button>
            <Button
              type="submit"
              form="create-property-form"
              loading={createSaving}
              loadingLabel="Adding property…"
            >
              Add property
            </Button>
          </>
        }
      >
        {createError ? (
          <p role="alert" className="form-error">{createError}</p>
        ) : null}
        <form
          id="create-property-form"
          className="organization-form"
          onSubmit={(event) => void createProperty(event)}
        >
          <Input
            label="Property name"
            value={createDraft.name}
            onChange={(event) => {
              const name = event.target.value;
              setCreateDraft((current) => ({
                ...current,
                name,
                slug: slugEdited ? current.slug : propertySlug(name),
              }));
            }}
            required
            maxLength={200}
          />
          <Input
            label="URL slug"
            value={createDraft.slug}
            onChange={(event) => {
              setSlugEdited(true);
              setCreateDraft((current) => ({
                ...current,
                slug: event.target.value.toLowerCase(),
              }));
            }}
            required
            maxLength={200}
            pattern="[a-z0-9]+(-[a-z0-9]+)*"
            placeholder="hotel-branch-name"
          />
          <Input
            label="Timezone"
            value={createDraft.timezone}
            onChange={(event) => setCreateDraft((current) => ({
              ...current,
              timezone: event.target.value,
            }))}
            required
          />
          <Input
            label="Currency"
            value={createDraft.currency}
            onChange={(event) => setCreateDraft((current) => ({
              ...current,
              currency: event.target.value.toUpperCase(),
            }))}
            required
            maxLength={3}
            pattern="[A-Z]{3}"
            placeholder="ZAR"
          />
          <Select
            label="Initial status"
            description="Active properties are operational but remain unpublished to guests."
            value={createDraft.status ?? "INACTIVE"}
            onChange={(event) => setCreateDraft((current) => ({
              ...current,
              status: event.target.value as PropertyStatus,
            }))}
          >
            <option value="INACTIVE">Inactive (recommended)</option>
            <option value="ACTIVE">Active</option>
          </Select>
          <Input
            label="Check-in time"
            type="time"
            value={createDraft.check_in_time}
            onChange={(event) => setCreateDraft((current) => ({
              ...current,
              check_in_time: event.target.value,
            }))}
            required
          />
          <Input
            label="Check-out time"
            type="time"
            value={createDraft.check_out_time}
            onChange={(event) => setCreateDraft((current) => ({
              ...current,
              check_out_time: event.target.value,
            }))}
            required
          />
          <Input
            label="City"
            value={createDraft.address?.city ?? ""}
            onChange={(event) => setCreateDraft((current) => ({
              ...current,
              address: {
                ...current.address,
                city: event.target.value,
              },
            }))}
          />
          <Input
            label="Country code"
            value={createDraft.address?.country_code ?? ""}
            onChange={(event) => setCreateDraft((current) => ({
              ...current,
              address: {
                ...current.address,
                country_code: event.target.value.toUpperCase(),
              },
            }))}
            maxLength={2}
            pattern="[A-Z]{2}"
            placeholder="ZA"
          />
          <Input
            label="Contact email"
            type="email"
            value={createDraft.contact?.email ?? ""}
            onChange={(event) => setCreateDraft((current) => ({
              ...current,
              contact: {
                ...current.contact,
                email: event.target.value,
              },
            }))}
          />
          <Input
            label="Contact phone"
            type="tel"
            value={createDraft.contact?.phone ?? ""}
            onChange={(event) => setCreateDraft((current) => ({
              ...current,
              contact: {
                ...current.contact,
                phone: event.target.value,
              },
            }))}
          />
        </form>
      </Modal>
    </div>
  );
}

function newPropertyDraft(): CreatePropertyInput {
  return {
    name: "",
    slug: "",
    status: "INACTIVE",
    timezone: "Africa/Johannesburg",
    currency: "ZAR",
    check_in_time: "14:00",
    check_out_time: "11:00",
  };
}

function propertySlug(name: string): string {
  return name
    .trim()
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-+|-+$/g, "");
}

function parseHotelConfiguration(value: string): HotelConfiguration {
  let parsed: unknown;
  try {
    parsed = JSON.parse(value);
  } catch {
    throw new Error("Branch overrides must be valid JSON.");
  }
  if (typeof parsed !== "object" || parsed === null || Array.isArray(parsed)) {
    throw new Error("Branch overrides must be a JSON object.");
  }
  return parsed as HotelConfiguration;
}

interface PropertyPaginationProps {
  page: number;

  totalPages: number;

  totalItems: number;

  loading: boolean;

  onPrevious: () => void;

  onNext: () => void;
}

function PropertyPagination({
  page,
  totalPages,
  totalItems,
  loading,
  onPrevious,
  onNext,
}: PropertyPaginationProps) {
  return (
    <div
      className="properties-page__pagination"
      style={{
        display: "flex",
        alignItems: "center",
        justifyContent:
          "space-between",
        flexWrap: "wrap",
        gap: "1rem",
        marginTop: "1rem",
      }}
    >
      <div
        style={{
          color:
            "var(--text-muted)",
          fontSize: "0.72rem",
        }}
      >
        Page {page} of{" "}
        {totalPages}
        {" · "}
        {totalItems} total
      </div>

      <div
        style={{
          display: "flex",
          gap: "0.5rem",
        }}
      >
        <Button
          variant="secondary"
          size="sm"
          disabled={
            loading ||
            page <= 1
          }
          onClick={
            onPrevious
          }
        >
          Previous
        </Button>

        <Button
          variant="secondary"
          size="sm"
          disabled={
            loading ||
            page >= totalPages
          }
          onClick={
            onNext
          }
        >
          Next
        </Button>
      </div>
    </div>
  );
}
