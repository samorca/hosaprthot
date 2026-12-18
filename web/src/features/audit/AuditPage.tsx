import { useEffect, useState } from "react";

import { EmptyState } from "@/components/common/EmptyState";
import { ErrorState } from "@/components/common/ErrorState";
import { LoadingState } from "@/components/common/LoadingState";
import { PageHeader } from "@/components/common/PageHeader";
import { Card, CardBody, CardHeader } from "@/components/ui/Card";
import { Button } from "@/components/ui/Button";
import { auditApi } from "@/features/audit/api";
import type { AuditEventList } from "@/features/audit/api";
import { useAsync } from "@/hooks/useAsync";
import { useProperty } from "@/hooks/useProperty";
import { formatDateTime } from "@/lib/date";

export function AuditPage() {
  const { selectedPropertyId, selectedProperty } = useProperty();
  const [page, setPage] = useState(1);
  const events = useAsync<AuditEventList, readonly [string, number]>(
    (signal, propertyId, page) =>
      auditApi.listPropertyEvents(propertyId, page, signal),
    { keepPreviousData: false },
  );

  useEffect(() => {
    if (!selectedPropertyId) {
      events.reset();
      return;
    }
    void events.execute(selectedPropertyId, page);
  }, [events.execute, events.reset, page, selectedPropertyId]);

  return (
    <div className="page">
      <PageHeader
        title="Activity history"
        description={`Review recorded staff actions for ${selectedProperty?.name ?? "this property"}.`}
      />

      {!selectedPropertyId ? (
        <EmptyState
          title="Select a property"
          description="Choose a property workspace to review its activity history."
        />
      ) : events.isError ? (
        <ErrorState
          error={events.error}
          title="Activity history could not be loaded"
          onRetry={() => events.execute(selectedPropertyId, 1)}
        />
      ) : events.isLoading || !events.data ? (
        <LoadingState message="Loading activity history…" />
      ) : events.data.events.length === 0 ? (
        <EmptyState
          title="No activity recorded yet"
          description="Recorded actions will appear here as staff work in this property."
        />
      ) : (
        <section aria-label="Recent staff activity">
          {events.data.events.map((event) => (
            <Card key={event.id} style={{ marginBottom: "0.75rem" }}>
              <CardHeader
                title={humanize(event.action)}
                description={`${event.actor.label ?? "Staff member"} · ${humanize(event.resource.type)} · ${formatDateTime(event.occurred_at)}`}
              />
              <CardBody>
                <div style={{ display: "flex", justifyContent: "space-between", gap: "1rem", flexWrap: "wrap" }}>
                  <span>{event.message ?? eventReason(event) ?? outcomeDescription(event.outcome)}</span>
                  <span aria-label={`Outcome: ${event.outcome}`}>
                    {humanize(event.outcome)}
                  </span>
                </div>
                {event.ip_address ? (
                  <p style={{ marginBottom: 0, color: "var(--text-muted)", fontSize: "0.72rem" }}>
                    Recorded from {event.ip_address}
                  </p>
                ) : null}
                {event.user_agent ? (
                  <p style={{ marginBottom: 0, color: "var(--text-muted)", fontSize: "0.72rem" }}>
                    Device: {event.user_agent}
                  </p>
                ) : null}
              </CardBody>
            </Card>
          ))}
          <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between", gap: "1rem" }}>
            <Button
              variant="secondary"
              disabled={page <= 1 || events.isLoading}
              onClick={() => setPage((current) => Math.max(1, current - 1))}
            >
              Previous
            </Button>
            <span style={{ color: "var(--text-muted)", fontSize: "0.75rem" }}>
              Page {events.data.meta.page ?? page} of {events.data.meta.total_pages ?? 1}
            </span>
            <Button
              variant="secondary"
              disabled={page >= (events.data.meta.total_pages ?? 1) || events.isLoading}
              onClick={() => setPage((current) => current + 1)}
            >
              Next
            </Button>
          </div>
        </section>
      )}
    </div>
  );
}

function eventReason(event: AuditEventList["events"][number]): string | undefined {
  const reason = event.metadata?.reason;
  return typeof reason === "string" && reason.trim()
    ? `Reason: ${reason.trim()}`
    : undefined;
}

function humanize(value: string): string {
  return value
    .replace(/[._-]+/g, " ")
    .replace(/\s+/g, " ")
    .trim()
    .replace(/\b\w/g, (letter) => letter.toUpperCase());
}

function outcomeDescription(outcome: string): string {
  switch (outcome) {
    case "SUCCEEDED":
      return "Action completed successfully.";
    case "DENIED":
      return "The action was denied.";
    case "FAILED":
      return "The action failed.";
    default:
      return "Action outcome recorded.";
  }
}
