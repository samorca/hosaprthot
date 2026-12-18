import {
  useEffect,
  useMemo,
} from "react";

import {
  Link,
} from "react-router-dom";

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
  Card,
  CardBody,
  CardHeader,
} from "@/components/ui/Card";

import {
  StatusBadge,
} from "@/components/ui/Badge";

import {
  organizationsApi,
} from "@/features/organizations/api";

import type {
  GroupOperationalReport,
  Organization,
} from "@/features/organizations/types";

import {
  housekeepingApi,
  type HousekeepingTaskListResult,
} from "@/features/housekeeping/api";

import {
  housekeepingRoomName,
} from "@/features/housekeeping/types";

import {
  reportingApi,
} from "@/features/reporting/api";

import {
  currentPropertyDayQuery,
} from "@/features/reporting/period";

import type {
  DashboardReport,
} from "@/features/reporting/types";

import type {
  AuthProperty,
} from "@/features/auth/types";

import {
  useAuth,
} from "@/hooks/useAuth";

import {
  useAsync,
} from "@/hooks/useAsync";

import {
  useProperty,
} from "@/hooks/useProperty";

/**
 * Central dashboard selected from the user's effective scope and role.
 */
export function DashboardPage() {
  const { user } = useAuth();
  const { selectedProperty } = useProperty();
  const properties = user?.properties ?? [];
  const isPlatformAdministrator = properties.some((property) =>
    property.permissions?.includes("organization.create"),
  );
  const role = selectedProperty?.role?.toUpperCase();

  if (isPlatformAdministrator) {
    return <PlatformCentralHub properties={properties} />;
  }

  if (
    role === "ORGANIZATION_OWNER" ||
    role === "CEO" ||
    role === "GROUP_ADMIN"
  ) {
    return (
      <OrganizationCentralHub
        role={role}
      />
    );
  }

  if (role === "HOUSEKEEPER") {
    return <CleanerCentralHub />;
  }

  return <PropertyOperationsDashboard />;
}

function PlatformCentralHub({
  properties,
}: {
  properties: readonly AuthProperty[];
}) {
  const { selectProperty } = useProperty();
  const accessibleProperties = useMemo(
    () => properties.filter((property) =>
      property.permissions?.includes("dashboard.read"),
    ),
    [properties],
  );
  const reports = useAsync<
    Array<{
      property: AuthProperty;
      report: DashboardReport & Required<Pick<DashboardReport, "occupancy" | "reservations" | "housekeeping">>;
    }>,
    readonly [readonly AuthProperty[]]
  >(
    async (signal, availableProperties) =>
      Promise.all(
        availableProperties.map(async (property) => {
          const report = await reportingApi.dashboard(
            property.id,
            currentPropertyDayQuery(property.timezone),
            signal,
          );
          if (!report.occupancy || !report.reservations || !report.housekeeping) {
            throw new Error("The platform dashboard is missing required report sections.");
          }
          return { property, report: {
            ...report,
            occupancy: report.occupancy,
            reservations: report.reservations,
            housekeeping: report.housekeeping,
          } };
        }),
      ),
    { keepPreviousData: false },
  );

  useEffect(() => {
    if (accessibleProperties.length === 0) {
      reports.reset();
      return;
    }
    void reports.execute(accessibleProperties);
  }, [
    accessibleProperties,
    reports.execute,
    reports.reset,
  ]);

  const totalRooms = reports.data?.reduce(
    (total, item) => total + item.report.occupancy.total_rooms,
    0,
  ) ?? 0;
  const arrivals = reports.data?.reduce(
    (total, item) => total + item.report.reservations.total,
    0,
  ) ?? 0;
  const openCleaning = reports.data?.reduce(
    (total, item) =>
      total +
      item.report.housekeeping.pending +
      item.report.housekeeping.in_progress,
    0,
  ) ?? 0;

  return (
    <div className="page dashboard-page">
      <PageHeader
        title="Super Admin Central Hub"
        description="Platform-wide operations across every property available to your administrator account."
      />

      {reports.isError ? (
        <ErrorState
          error={reports.error}
          title="Platform dashboard data could not be loaded"
          onRetry={() => reports.execute(accessibleProperties)}
        />
      ) : accessibleProperties.length === 0 ? (
        <EmptyState
          title="No properties are available"
          description="This administrator account does not currently have active properties to display."
        />
      ) : reports.isLoading || reports.isIdle ? (
        <LoadingState message="Loading platform dashboard…" />
      ) : (
        <>
          <section className="page-grid page-grid--3" aria-label="Platform overview">
            <SummaryCard label="Properties" value={accessibleProperties.length} />
            <SummaryCard label="Rooms" value={totalRooms} />
            <SummaryCard label="Reservations created today" value={arrivals} />
            <SummaryCard label="Today's new cleaning tasks still open" value={openCleaning} />
          </section>

          <Card>
            <CardHeader
              title="Properties"
              description="Open a property's operational reports or use the property selector to manage it."
            />
            <CardBody>
              <div className="dashboard-page__quick-links">
                {reports.data?.map(({ property, report }) => (
                  <Link
                    key={property.id}
                    to="/reporting"
                    className="dashboard-link"
                    onClick={() => selectProperty(property.id)}
                  >
                    <div className="dashboard-link__title">
                      {property.name}
                    </div>
                    <div className="dashboard-link__description">
                      {report.occupancy.total_rooms} rooms ·{" "}
                      {report.reservations.total} reservations created today ·{" "}
                      {formatRole(property.role ?? "Property")}
                    </div>
                  </Link>
                ))}
              </div>
            </CardBody>
          </Card>
        </>
      )}
    </div>
  );
}

function OrganizationCentralHub({
  role,
}: {
  role: string;
}) {
  const { selectProperty } = useProperty();
  const reports = useAsync<
    Array<{
      organization: Organization;
      report: GroupOperationalReport;
    }>
  >(
    async (signal) => {
      const organizations = await organizationsApi.list(signal);
      const { from, to } = currentMonthToDatePeriod();
      return Promise.all(
        organizations.map(async (organization) => ({
          organization,
          report: await organizationsApi.getGroupOperationalReport(
            organization.id,
            from,
            to,
            signal,
          ),
        })),
      );
    },
    { keepPreviousData: false },
  );

  useEffect(() => {
    void reports.execute();
  }, [reports.execute]);

  const properties = reports.data?.flatMap(({ organization, report }) =>
    report.properties.map((property) => ({
      ...property,
      organizationName: organization.name,
    })),
  ) ?? [];
  const roomCount = properties.reduce((total, property) => total + property.rooms, 0);
  const readyRoomCount = properties.reduce((total, property) => total + property.ready_rooms, 0);
  const housekeepingCompleted = properties.reduce(
    (total, property) => total + property.housekeeping_completed,
    0,
  );
  const maintenanceResolved = properties.reduce(
    (total, property) => total + property.maintenance_resolved,
    0,
  );

  return (
    <div className="page dashboard-page">
      <PageHeader
        title={role === "CEO" ? "CEO Central Hub" : "Owner Central Hub"}
        description="Organization-wide operations for the hotel groups where you are a member."
      />

      {reports.isError ? (
        <ErrorState
          error={reports.error}
          title="Organization dashboard data could not be loaded"
          onRetry={() => reports.execute()}
        />
      ) : reports.isLoading || reports.isIdle ? (
        <LoadingState message="Loading organization dashboard…" />
      ) : reports.data?.length === 0 ? (
        <EmptyState
          title="No organization access"
          description="No organization reporting is available for this account."
        />
      ) : (
        <>
          <section className="page-grid page-grid--3" aria-label="Organization overview">
            <SummaryCard label="Organizations" value={reports.data?.length ?? 0} />
            <SummaryCard label="Properties" value={properties.length} />
            <SummaryCard label="Rooms" value={roomCount} />
            <SummaryCard label="Ready rooms" value={readyRoomCount} />
            <SummaryCard label="Cleaning completed this month (UTC)" value={housekeepingCompleted} />
            <SummaryCard label="Repairs resolved this month (UTC)" value={maintenanceResolved} />
          </section>

          <Card>
            <CardHeader
              title="Property overview"
              description="Operational comparison across your organization's branches. Occupancy is shown per property."
            />
            <CardBody>
              {properties.length ? (
                <div className="dashboard-page__quick-links">
                  {properties.map((property) => (
                    <Link
                      key={property.property_id}
                      to="/reporting"
                      className="dashboard-link"
                      onClick={() => selectProperty(property.property_id)}
                    >
                      <div className="dashboard-link__title">
                        {property.property_name}
                      </div>
                      <div className="dashboard-link__description">
                        {property.organizationName} · {property.rooms} rooms ·{" "}
                        {property.occupancy_percent == null
                          ? "Occupancy unavailable"
                          : `${property.occupancy_percent.toFixed(1)}% occupied`}
                      </div>
                    </Link>
                  ))}
                </div>
              ) : (
                <p className="dashboard-page__empty">
                  No properties are currently associated with your organization.
                </p>
              )}
            </CardBody>
          </Card>
        </>
      )}
    </div>
  );
}

function CleanerCentralHub() {
  const { selectedProperty, selectedPropertyId } = useProperty();
  const tasks = useAsync<
    HousekeepingTaskListResult,
    readonly [string]
  >(
    (signal, propertyId) =>
      housekeepingApi.listMine(
        propertyId,
        { page: 1, pageSize: 25 },
        signal,
      ),
    { keepPreviousData: false },
  );

  useEffect(() => {
    if (!selectedPropertyId || !selectedProperty) {
      tasks.reset();
      return;
    }
    void tasks.execute(selectedPropertyId);
  }, [
    selectedProperty,
    selectedPropertyId,
    tasks.execute,
    tasks.reset,
  ]);

  return (
    <div className="page dashboard-page">
      <PageHeader
        title="Cleaner Central Hub"
        description={`Your housekeeping work at ${selectedProperty?.name ?? "your selected property"}.`}
        actions={(
          <Link to="/housekeeping" className="dashboard-link">
            Open housekeeping
          </Link>
        )}
      />

      {!selectedPropertyId ? (
        <EmptyState
          title="No property selected"
          description="Select your assigned property to view cleaning tasks."
        />
      ) : tasks.isError ? (
        <ErrorState
          error={tasks.error}
          title="Your assigned tasks could not be loaded"
          onRetry={() => tasks.execute(selectedPropertyId)}
        />
      ) : tasks.isLoading ? (
        <LoadingState message="Loading your assigned tasks…" />
      ) : (
        <Card>
          <CardHeader
            title="Your assigned cleaning tasks"
            description="Only work assigned to your staff account is shown here."
          />
          <CardBody>
            {tasks.data?.tasks.length ? (
              <div className="dashboard-page__quick-links">
                {tasks.data.tasks.map((task) => (
                  <Link
                    key={task.id}
                    to="/housekeeping"
                    className="dashboard-link"
                  >
                    <div className="dashboard-link__title">
                      {housekeepingRoomName(task)}
                    </div>
                    <div className="dashboard-link__description">
                      {task.type.replaceAll("_", " ")} ·{" "}
                      {task.status.replaceAll("_", " ")}
                      {task.scheduled_for
                        ? ` · ${new Date(task.scheduled_for).toLocaleString()}`
                        : ""}
                    </div>
                  </Link>
                ))}
              </div>
            ) : (
              <p className="dashboard-page__empty">
                No cleaning tasks are currently assigned to you.
              </p>
            )}
          </CardBody>
        </Card>
      )}
    </div>
  );
}

function SummaryCard({
  label,
  value,
}: {
  label: string;
  value: number;
}) {
  return (
    <Card>
      <CardHeader title={label} />
      <CardBody>
        <strong className="workflow-item__value">{value}</strong>
      </CardBody>
    </Card>
  );
}

function currentMonthToDatePeriod(): {
  from: string;
  to: string;
} {
  const today = new Date().toISOString().slice(0, 10);
  return {
    from: `${today.slice(0, 7)}-01T00:00:00Z`,
    to: `${today}T23:59:59.999999Z`,
  };
}

/**
 * Gold Crown International Hotel property operations dashboard.
 */
function PropertyOperationsDashboard() {
  const {
    selectedPropertyId,
    selectedProperty,
  } = useProperty();
  const dashboardPermission =
    selectedProperty?.permissions?.includes("dashboard.read") ?? false;
  const showReservations =
    selectedProperty?.permissions?.includes("reservation.read") ?? false;
  const showHousekeeping =
    selectedProperty?.permissions?.includes("housekeeping.team.read") ?? false;
  const showMaintenance =
    selectedProperty?.permissions?.includes("maintenance.read") ?? false;
  const showManagement = ["report.read", "invoice.read", "payment.read", "audit.read", "notifications.read"]
    .some((permission) => selectedProperty?.permissions?.includes(permission));

  const dashboard =
    useAsync<
      DashboardReport,
      readonly [string, string]
    >(
      (
        signal,
        propertyId,
        timezone,
      ) =>
        reportingApi.dashboard(
          propertyId,
          currentPropertyDayQuery(timezone),
          signal,
        ),
      {
        keepPreviousData: false,
      },
    );

  useEffect(() => {
    if (!selectedPropertyId || !selectedProperty || !dashboardPermission) {
      dashboard.reset();
      return;
    }

    void dashboard.execute(
      selectedPropertyId,
      selectedProperty.timezone,
    );
  }, [
    dashboard.execute,
    dashboard.reset,
    selectedPropertyId,
    dashboardPermission,
    selectedProperty?.timezone,
  ]);

  return (
    <div className="page dashboard-page">
      <PageHeader
        title="Today's operations"
        description="See what needs attention, what is underway, and what your team has completed."
        context={
          <StatusBadge
            status="ACTIVE"
            label={selectedProperty?.role
              ? formatRole(selectedProperty.role)
              : "Property workspace"}
          />
        }
      />

      {!selectedPropertyId || !selectedProperty ? (
        <EmptyState
          title="No property selected"
          description="Select a property to load its operational dashboard."
        />
      ) : !dashboardPermission ? (
        <EmptyState
          title="Operational dashboard access is not assigned"
          description="Ask your property or group administrator to assign a staff role for this workspace."
        />
      ) : dashboard.isError ? (
        <ErrorState
          error={dashboard.error}
          title="Dashboard data could not be loaded"
          onRetry={() => {
            if (selectedPropertyId && selectedProperty) {
              return dashboard.execute(
                selectedPropertyId,
                selectedProperty.timezone,
              );
            }
          }}
        />
      ) : dashboard.isLoading ||
        !dashboard.data ? (
        <LoadingState
          message="Loading property dashboard…"
        />
      ) : (
        <section
          className="page-grid page-grid--3"
          aria-label="Today's operational workflow"
        >
          <WorkflowColumn
            tone="attention"
            title="Needs attention"
            description="Items created today and waiting for the next action."
            items={[
              ...(showReservations && dashboard.data.reservations ? [{
                label: "New reservations pending",
                value: dashboard.data.reservations.pending,
                next: "Review pending reservations",
                to: "/reservations",
              }] : []),
              ...(showHousekeeping && dashboard.data.housekeeping ? [{
                label: "New cleaning tasks waiting",
                value: dashboard.data.housekeeping?.pending,
                next: "Assign or start cleaning",
                to: "/housekeeping",
              }] : []),
              ...(showMaintenance && dashboard.data.maintenance ? [{
                label: "New maintenance issues open",
                value: dashboard.data.maintenance?.open,
                next: "Review and assign repairs",
                to: "/maintenance",
              }] : []),
            ]}
          />
          <WorkflowColumn
            tone="progress"
            title="In progress"
            description="Status of work created today."
            items={[
              ...(showReservations && dashboard.data.reservations ? [{
                label: "New reservations confirmed",
                value: dashboard.data.reservations.confirmed,
                next: "Review confirmed reservations",
                to: "/reservations",
              }] : []),
              ...(showHousekeeping && dashboard.data.housekeeping ? [{
                label: "Cleaning underway",
                value: dashboard.data.housekeeping.in_progress,
                next: "Track room readiness",
                to: "/housekeeping",
              }] : []),
              ...(showMaintenance && dashboard.data.maintenance ? [{
                label: "Repairs underway",
                value: dashboard.data.maintenance.in_progress,
                next: "Follow active work orders",
                to: "/maintenance",
              }] : []),
            ]}
          />
          <WorkflowColumn
            tone="completed"
            title="Completed today"
            description="Work created today and now finished."
            items={[
              ...(showHousekeeping && dashboard.data.housekeeping ? [{
                label: "Cleaning tasks completed",
                value: dashboard.data.housekeeping?.completed,
                next: "Review completed cleaning",
                to: "/housekeeping",
              }] : []),
              ...(showMaintenance && dashboard.data.maintenance ? [{
                label: "Repairs resolved",
                value: dashboard.data.maintenance?.resolved,
                next: "Review resolved issues",
                to: "/maintenance",
              }] : []),
            ]}
          />
        </section>
      )}

      <div className="dashboard-page__sections">
        <Card>
          <CardHeader
            title="Your work areas"
            description="Open the operational process that needs your attention."
          />

          <CardBody>
            <div className="dashboard-page__quick-links">
              {showReservations ? <DashboardLink
                to="/reservations"
                title="Reservations"
                description="Prepare arrivals and follow reservation requests."
              /> : null}

              {showReservations ? <DashboardLink
                to="/stays"
                title="Stays"
                description="Check guests in, support active stays, and complete departures."
              /> : null}

              {showHousekeeping ? <DashboardLink
                to="/housekeeping"
                title="Housekeeping"
                description="Assign, complete, and inspect room cleaning."
              /> : null}

              {showMaintenance ? <DashboardLink
                to="/maintenance"
                title="Maintenance"
                description="Review repairs, responsibilities, and resolution."
              /> : null}
              {!showReservations && !showHousekeeping && !showMaintenance ? (
                <p className="dashboard-page__empty">No work areas are assigned to your role.</p>
              ) : null}
            </div>
          </CardBody>
        </Card>

        {showManagement ? <Card>
          <CardHeader
            title="Management and finance"
            description="Additional reporting and controls available to your role."
          />

          <CardBody>
            <div className="dashboard-page__management-links">
              {selectedProperty?.permissions?.includes("report.read") ? <DashboardLink
                to="/reporting"
                title="Reporting"
                description="Operational trends and financial summaries."
              /> : null}

              {selectedProperty?.permissions?.includes("invoice.read") ? <DashboardLink
                to="/billing"
                title="Billing"
                description="Invoices and outstanding balances."
              /> : null}

              {selectedProperty?.permissions?.includes("payment.read") ? <DashboardLink
                to="/payments"
                title="Payments"
                description="Collections and refund activity."
              /> : null}

              {selectedProperty?.permissions?.includes("audit.read") ? <DashboardLink
                to="/audit"
                title="Activity history"
                description="Review staff actions and recorded operational changes."
              /> : null}

              {selectedProperty?.permissions?.includes("notifications.read") ? <DashboardLink
                to="/notifications"
                title="Notifications"
                description="Guest and operational communication delivery."
              /> : null}
            </div>
          </CardBody>
        </Card> : null}
      </div>
    </div>
  );
}

interface WorkflowItem {
  label: string;
  value: number | undefined;
  next: string;
  to: string;
}

function WorkflowColumn({
  tone,
  title,
  description,
  items,
}: {
  tone: "attention" | "progress" | "completed";
  title: string;
  description: string;
  items: WorkflowItem[];
}) {
  return (
    <Card className={`workflow-column workflow-column--${tone}`}>
      <CardHeader title={title} description={description} />
      <CardBody>
        {items.length ? items.map((item) => (
          <Link
            key={item.label}
            to={item.to}
            className="workflow-item"
          >
            <div className="workflow-item__heading">
              <span>{item.label}</span>
              <strong className="workflow-item__value">{item.value ?? "—"}</strong>
            </div>
            <div className="workflow-item__next">
              Next: {item.next}
            </div>
          </Link>
        )) : (
          <p className="dashboard-page__empty">
            No metrics are available here for your assigned work areas.
          </p>
        )}
      </CardBody>
    </Card>
  );
}

function formatRole(role: string): string {
  return role
    .toLowerCase()
    .split(/[_\s]+/)
    .map((word) => word.charAt(0).toUpperCase() + word.slice(1))
    .join(" ");
}

interface DashboardLinkProps {
  to: string;

  title: string;

  description: string;
}

function DashboardLink({
  to,
  title,
  description,
}: DashboardLinkProps) {
  return (
    <Link
      to={to}
      className="dashboard-link"
    >
      <div className="dashboard-link__title">
        {title}
      </div>

      <div className="dashboard-link__description">
        {description}
      </div>
    </Link>
  );
}
