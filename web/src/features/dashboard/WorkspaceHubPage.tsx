import { useEffect, useState } from "react";
import { Link, useParams } from "react-router-dom";

import { authUserDisplayName } from "@/features/auth/types";
import { formatHubClock } from "@/features/dashboard/hubClock";
import { financialHubMetrics, operationalHubMetrics } from "@/features/dashboard/hubMetrics";
import {
  canOpenWorkspace,
  demoWorkspacesEnabled,
  hasPermission,
  visibleWorkspaceItems,
  workspaces,
  workspaceItemPath,
  type Workspace,
  type WorkspaceItem,
} from "@/features/dashboard/workspaces";
import { reportingApi } from "@/features/reporting/api";
import { currentPropertyDayQuery } from "@/features/reporting/period";
import type { DashboardReport, FinancialReport } from "@/features/reporting/types";
import { useAuth } from "@/hooks/useAuth";
import { useAsync } from "@/hooks/useAsync";
import { useProperty } from "@/hooks/useProperty";

import "./workspaces.css";

export function WorkspaceHubPage() {
  const { user } = useAuth();
  const { selectedProperty } = useProperty();
  const visible = workspaces.filter((workspace) => canOpenWorkspace(user, selectedProperty, workspace));
  const operationalAllowed = hasPermission(user, selectedProperty, "dashboard.read") &&
    ((visible.some((workspace) => workspace.id === "front-desk") && hasPermission(user, selectedProperty, "reservation.read")) ||
      (visible.some((workspace) => workspace.id === "operations") &&
        (hasPermission(user, selectedProperty, "housekeeping.team.read") || hasPermission(user, selectedProperty, "maintenance.read"))));
  const financialAllowed = visible.some((workspace) => workspace.id === "finance") &&
    hasPermission(user, selectedProperty, "report.read") &&
    hasPermission(user, selectedProperty, "reporting.financial.read");
  const operational = useAsync<DashboardReport, readonly [string, string]>(
    (signal, propertyId, timezone) => reportingApi.dashboard(propertyId, currentPropertyDayQuery(timezone), signal),
  );
  const financial = useAsync<FinancialReport, readonly [string, string]>(
    (signal, propertyId, timezone) => reportingApi.financial(propertyId, currentPropertyDayQuery(timezone), signal),
  );

  useEffect(() => {
    if (!selectedProperty || !operationalAllowed) {
      operational.reset();
      return;
    }
    const refresh = () => void operational.execute(selectedProperty.id, selectedProperty.timezone);
    refresh();
    const timer = window.setInterval(refresh, 60_000);
    return () => window.clearInterval(timer);
  }, [selectedProperty?.id, selectedProperty?.timezone, operationalAllowed, operational.execute, operational.reset]);

  useEffect(() => {
    if (!selectedProperty || !financialAllowed) {
      financial.reset();
      return;
    }
    const refresh = () => void financial.execute(selectedProperty.id, selectedProperty.timezone);
    refresh();
    const timer = window.setInterval(refresh, 60_000);
    return () => window.clearInterval(timer);
  }, [selectedProperty?.id, selectedProperty?.timezone, financialAllowed, financial.execute, financial.reset]);

  const metrics = operationalAllowed && operational.data
    ? operationalHubMetrics(user, selectedProperty, operational.data)
    : {};
  if (financialAllowed && financial.data && selectedProperty && financial.data.property_id === selectedProperty.id) {
    metrics.finance = financialHubMetrics(financial.data);
  }

  return (
    <div className="workspace-page">
      <HubWelcome
        name={user ? user.first_name || authUserDisplayName(user) : ""}
        propertyName={selectedProperty?.name}
        timeZone={selectedProperty?.timezone}
      />
      <section aria-labelledby="workspace-heading">
        <div className="workspace-heading">
          <div>
            <p className="workspace-eyebrow">YOUR WORKSPACES</p>
            <h2 id="workspace-heading">Where would you like to go?</h2>
          </div>
          <p>Choose an area to see the tools available for your role.</p>
        </div>
        {visible.length ? (
          <div className="workspace-grid">
            {visible.map((workspace) => (
              <Link className="workspace-card" key={workspace.id} to={`/workspaces/${workspace.id}`}>
                <span className="workspace-card__icon" aria-hidden="true">{workspace.icon}</span>
                <span className="workspace-card__arrow" aria-hidden="true">↗</span>
                <strong>{workspace.title}</strong>
                <span>{workspace.description}</span>
                <span className="workspace-card__examples">
                  {visibleWorkspaceItems(user, selectedProperty, workspace).slice(0, 3).map((item) => `${item.title}${item.demo ? " (demo)" : ""}`).join(" · ") || "No tools currently assigned"}
                </span>
                {metrics[workspace.id]?.map((metric) => (
                  <span className="workspace-card__metric" key={metric}>{metric}</span>
                ))}
                {((workspace.id === "front-desk" || workspace.id === "operations") && operationalAllowed && operational.isError ||
                  workspace.id === "finance" && financialAllowed && financial.isError) && (
                  <span className="workspace-card__metric workspace-card__metric--error">Metrics unavailable. Open the workspace to continue.</span>
                )}
                <small>{workspace.audience}</small>
              </Link>
            ))}
          </div>
        ) : (
          <p className="workspace-empty">No workspaces are available for this property. Select another property or contact your administrator.</p>
        )}
      </section>
    </div>
  );
}

function HubWelcome({ name, propertyName, timeZone }: { name: string; propertyName?: string; timeZone?: string }) {
  const now = useClock();
  const clock = timeZone ? formatHubClock(now, timeZone) : null;
  return (
    <header className="workspace-welcome">
      <div className="workspace-welcome__content">
        <div className="workspace-welcome__intro">
          <p className="workspace-eyebrow">GOLD CROWN INTERNATIONAL · CENTRAL HUB</p>
          <h1>{clock?.greeting ?? "Welcome"}{name ? `, ${name}` : ""}.</h1>
          <p className="workspace-welcome__property">{propertyName ?? "Select a property to see your workspaces."}</p>
          <div className="workspace-welcome__links">
            <Link to="/overview">View my operational dashboard <span aria-hidden="true">→</span></Link>
          </div>
        </div>
        <div className="workspace-clock" aria-label="Property local date and time">
          <div className="workspace-clock__label"><span aria-hidden="true" /> PROPERTY LOCAL TIME</div>
          {clock ? (
            <>
              <time className="workspace-clock__time" dateTime={now.toISOString()}>{clock.time}</time>
              <p className="workspace-clock__date">{clock.date}</p>
              <p className="workspace-clock__zone">{timeZone?.replaceAll("_", " ")}</p>
            </>
          ) : (
            <p className="workspace-clock__unavailable">{timeZone ? `Time unavailable for ${timeZone}.` : "Select a property to see its local time."}</p>
          )}
        </div>
      </div>
    </header>
  );
}

function useClock(): Date {
  const [now, setNow] = useState(() => new Date());
  useEffect(() => {
    const timer = window.setInterval(() => setNow(new Date()), 1000);
    return () => window.clearInterval(timer);
  }, []);
  return now;
}

export function WorkspacePage() {
  const { workspaceId } = useParams();
  const { user } = useAuth();
  const { selectedProperty } = useProperty();
  const workspace = workspaces.find((candidate) => candidate.id === workspaceId);

  if (!workspace || !canOpenWorkspace(user, selectedProperty, workspace)) {
    return <WorkspaceUnavailable />;
  }
  const items = visibleWorkspaceItems(user, selectedProperty, workspace);

  return (
    <div className="workspace-page">
      <WorkspaceHeader workspace={workspace} />
      {demoWorkspacesEnabled(selectedProperty) && items.some((item) => item.demo) && (
        <p className="workspace-demo-notice" role="note">Demo property: items marked “Demo” contain fictional examples. Demo actions are temporary and do not change hotel records.</p>
      )}
      {items.length ? (
        <div className="workspace-tool-grid">
          {items.map((item) => (
            <Link className="workspace-tool" key={item.id} to={workspaceItemPath(workspace, item)}>
              <span className="workspace-tool__heading">
                <strong>{item.title}</strong>
                {item.demo && <span className="workspace-demo-badge">Demo</span>}
              </span>
              <span>{item.description}</span>
              <span className="workspace-tool__action">{item.demo ? "Explore demo" : "Open"} →</span>
            </Link>
          ))}
        </div>
      ) : (
        <p className="workspace-empty">No tools in this workspace are assigned to your role for this property.</p>
      )}
    </div>
  );
}

export function WorkspaceDemoPage() {
  const { workspaceId, itemId } = useParams();
  const { user } = useAuth();
  const { selectedProperty } = useProperty();
  const workspace = workspaces.find((candidate) => candidate.id === workspaceId);
  const item = workspace && visibleWorkspaceItems(user, selectedProperty, workspace)
    .find((candidate) => candidate.id === itemId && candidate.demo);

  if (!workspace || !item) return <WorkspaceUnavailable />;
  return <DemoExperience key={`${workspace.id}-${item.id}-${selectedProperty?.id}`} workspace={workspace} item={item} />;
}

function DemoExperience({ workspace, item }: { workspace: Workspace; item: WorkspaceItem }) {
  const [reviewed, setReviewed] = useState<readonly number[]>([]);

  return (
    <div className="workspace-page">
      <Link className="workspace-back" to={`/workspaces/${workspace.id}`}>← Back to {workspace.title}</Link>
      <header className="workspace-detail-header">
        <p className="workspace-eyebrow">{workspace.title} · DEMO EXPERIENCE</p>
        <h1>{item.title}</h1>
        <p>{item.description}</p>
      </header>
      <p className="workspace-demo-notice" role="note">
        Fictional examples only. Marking an item reviewed is temporary, stays in this browser view and does not create records, send messages or perform real actions.
      </p>
      <div className="workspace-demo-list">
        {item.demo?.map((example, index) => {
          const isReviewed = reviewed.includes(index);
          return (
            <article className="workspace-demo-row" key={example}>
              <div><strong>{example}</strong><p>{isReviewed ? "Reviewed in this demo" : "Example awaiting review"}</p></div>
              <button type="button" aria-pressed={isReviewed} onClick={() => setReviewed((current) =>
                isReviewed ? current.filter((value) => value !== index) : [...current, index],
              )}>{isReviewed ? "Undo review" : "Mark reviewed"}</button>
            </article>
          );
        })}
      </div>
    </div>
  );
}

function WorkspaceHeader({ workspace }: { workspace: Workspace }) {
  return (
    <>
      <Link className="workspace-back" to="/dashboard">← All workspaces</Link>
      <header className="workspace-detail-header">
        <p className="workspace-eyebrow">{workspace.audience}</p>
        <h1>{workspace.title}</h1>
        <p>{workspace.description}</p>
      </header>
    </>
  );
}

function WorkspaceUnavailable() {
  return (
    <div className="workspace-page">
      <h1>Workspace unavailable</h1>
      <p>This workspace or demo is unavailable for your current role and property.</p>
      <Link to="/dashboard">Return to Central Hub</Link>
    </div>
  );
}
