import {
  useEffect,
  useState,
  type FormEvent,
} from "react";

import {
  normalizeApiError,
  type ApiError,
} from "@/api/errors";

import {
  Button,
} from "@/components/ui/Button";

import {
  Modal,
} from "@/components/ui/Modal";

import {
  maintenanceApi,
} from "@/features/maintenance/api";

import {
  maintenanceRoomName,
  normalizeMaintenanceStatus,
  type MaintenanceIssue,
} from "@/features/maintenance/types";

import {
  useProperty,
} from "@/hooks/useProperty";
import {
  usePermission,
} from "@/hooks/useAuth";

export interface MaintenanceActionsProps {
  issue: MaintenanceIssue;

  onChanged?: (
    issue: MaintenanceIssue,
  ) => void;

  compact?: boolean;
}

type MaintenanceAction =
  | "start"
  | "hold"
  | "resume"
  | "resolve"
  | "close"
  | "cancel";

export function MaintenanceActions({
  issue,
  onChanged,
  compact = false,
}: MaintenanceActionsProps) {
  const {
    selectedPropertyId,
  } = useProperty();
  const canManageMaintenance =
    usePermission("maintenance.manage");

  const [
    activeAction,
    setActiveAction,
  ] =
    useState<MaintenanceAction | null>(
      null,
    );

  const [
    runningAction,
    setRunningAction,
  ] =
    useState<MaintenanceAction | null>(
      null,
    );

  const [
    error,
    setError,
  ] = useState<ApiError | null>(
    null,
  );

  const status =
    normalizeMaintenanceStatus(
      issue.status,
    );

  const actions =
    availableActions(
      status,
    );

  const executeSimpleAction =
    async (
      action:
        | "start"
        | "hold"
        | "resume"
        | "close"
        | "cancel",
    ) => {
      if (
        !selectedPropertyId ||
        runningAction
      ) {
        return;
      }

      setRunningAction(
        action,
      );

      setError(null);

      try {
        let updated:
          MaintenanceIssue;

        switch (action) {
          case "start":
            updated =
              await maintenanceApi.start(
                selectedPropertyId,
                issue.id,
              );

            break;

          case "hold":
            updated =
              await maintenanceApi.hold(
                selectedPropertyId,
                issue.id,
              );

            break;

          case "resume":
            updated =
              await maintenanceApi.resume(
                selectedPropertyId,
                issue.id,
              );

            break;

          case "close":
            updated =
              await maintenanceApi.close(
                selectedPropertyId,
                issue.id,
              );

            break;

          case "cancel":
            updated =
              await maintenanceApi.cancel(
                selectedPropertyId,
                issue.id,
              );

            break;
        }

        onChanged?.(
          updated,
        );

        setActiveAction(
          null,
        );
      } catch (caught) {
        setError(
          normalizeApiError(
            caught,
          ),
        );
      } finally {
        setRunningAction(
          null,
        );
      }
    };

  if (!canManageMaintenance || actions.length === 0) {
    return (
      <span className="maintenance-actions__none">
        —
      </span>
    );
  }

  return (
    <>
      <div
        className={[
          "maintenance-actions",

          compact
            ? "maintenance-actions--compact"
            : "",
        ]
          .filter(Boolean)
          .join(" ")}
      >
        {actions.includes(
          "start",
        ) ? (
          <Button
            size="sm"
            loading={
              runningAction ===
              "start"
            }
            loadingLabel="Starting…"
            disabled={
              Boolean(
                runningAction,
              )
            }
            onClick={() => {
              void executeSimpleAction(
                "start",
              );
            }}
          >
            Start
          </Button>
        ) : null}

        {actions.includes(
          "resume",
        ) ? (
          <Button
            size="sm"
            loading={
              runningAction ===
              "resume"
            }
            loadingLabel="Resuming…"
            disabled={
              Boolean(
                runningAction,
              )
            }
            onClick={() => {
              void executeSimpleAction(
                "resume",
              );
            }}
          >
            Resume
          </Button>
        ) : null}

        {actions.includes(
          "resolve",
        ) ? (
          <Button
            size="sm"
            disabled={
              Boolean(
                runningAction,
              )
            }
            onClick={() => {
              setError(null);

              setActiveAction(
                "resolve",
              );
            }}
          >
            Resolve
          </Button>
        ) : null}

        {actions.includes(
          "close",
        ) ? (
          <Button
            size="sm"
            loading={
              runningAction ===
              "close"
            }
            loadingLabel="Closing…"
            disabled={
              Boolean(
                runningAction,
              )
            }
            onClick={() => {
              void executeSimpleAction(
                "close",
              );
            }}
          >
            Close
          </Button>
        ) : null}

        {actions.includes(
          "hold",
        ) ? (
          <Button
            variant="secondary"
            size="sm"
            disabled={
              Boolean(
                runningAction,
              )
            }
            onClick={() => {
              setError(null);

              setActiveAction(
                "hold",
              );
            }}
          >
            Hold
          </Button>
        ) : null}

        {actions.includes(
          "cancel",
        ) ? (
          <Button
            variant="ghost"
            size="sm"
            disabled={
              Boolean(
                runningAction,
              )
            }
            onClick={() => {
              setError(null);

              setActiveAction(
                "cancel",
              );
            }}
          >
            Cancel
          </Button>
        ) : null}
      </div>

      <MaintenanceActionModal
        open={
          activeAction !==
          null
        }
        action={
          activeAction
        }
        issue={issue}
        error={error}
        submitting={
          Boolean(
            runningAction,
          )
        }
        onClose={() => {
          if (
            runningAction
          ) {
            return;
          }

          setActiveAction(
            null,
          );

          setError(null);
        }}
        onSubmit={async (
          action,
          notes,
        ) => {
          if (
            action ===
            "resolve"
          ) {
            if (
              !selectedPropertyId ||
              runningAction
            ) {
              return;
            }

            setRunningAction(
              "resolve",
            );

            setError(null);

            try {
              const updated =
                await maintenanceApi.resolve(
                  selectedPropertyId,
                  issue.id,
                  {
                    resolved_at:
                      new Date()
                        .toISOString(),

                    resolution_notes:
                      notes.trim() ||
                      undefined,
                  },
                );

              onChanged?.(
                updated,
              );

              setActiveAction(
                null,
              );
            } catch (caught) {
              setError(
                normalizeApiError(
                  caught,
                ),
              );
            } finally {
              setRunningAction(
                null,
              );
            }

            return;
          }

          if (
            action ===
            "hold" ||
            action ===
            "cancel"
          ) {
            await executeSimpleAction(
              action,
            );
          }
        }}
      />
    </>
  );
}

function MaintenanceActionModal({
  open,
  action,
  issue,
  error,
  submitting,
  onClose,
  onSubmit,
}: {
  open: boolean;

  action:
    MaintenanceAction | null;

  issue:
    MaintenanceIssue;

  error:
    ApiError | null;

  submitting:
    boolean;

  onClose: () => void;

  onSubmit: (
    action:
      MaintenanceAction,
    notes: string,
  ) => Promise<void>;
}) {
  const [
    notes,
    setNotes,
  ] = useState("");

  useEffect(() => {
    if (!open) {
      return;
    }

    setNotes("");
  }, [
    action,
    issue.id,
    open,
  ]);

  if (!action) {
    return null;
  }

  const config =
    actionConfiguration(
      action,
    );

  const handleSubmit = (
    event:
      FormEvent<HTMLFormElement>,
  ) => {
    event.preventDefault();

    void onSubmit(
      action,
      notes,
    );
  };

  return (
    <Modal
      open={open}
      title={config.title}
      description={
        config.description
      }
      size="md"
      closeDisabled={
        submitting
      }
      onClose={
        onClose
      }
      footer={
        <>
          <Button
            type="button"
            variant="secondary"
            disabled={
              submitting
            }
            onClick={
              onClose
            }
          >
            Back
          </Button>

          <Button
            type="submit"
            form="maintenance-action-form"
            variant={
              action === "cancel"
                ? "danger"
                : action ===
                    "hold"
                  ? "secondary"
                  : "primary"
            }
            loading={
              submitting
            }
            loadingLabel={
              config.loadingLabel
            }
          >
            {
              config.submitLabel
            }
          </Button>
        </>
      }
    >
      <form
        id="maintenance-action-form"
        className="maintenance-action-modal"
        onSubmit={
          handleSubmit
        }
      >
        <div className="maintenance-action-modal__summary">
          <SummaryRow
            label="Issue"
            value={
              issue.title
            }
          />

          <SummaryRow
            label="Location"
            value={
              maintenanceRoomName(
                issue,
              )
            }
          />

          <SummaryRow
            label="Category"
            value={
              displayEnum(
                issue.category,
              )
            }
          />

          <SummaryRow
            label="Current status"
            value={
              displayEnum(
                issue.status,
              )
            }
          />
        </div>

        {action === "resolve" ? (
          <label className="maintenance-action-modal__field">
            <span className="field__label">
              Resolution notes
            </span>

            <span className="field__description">
              Record what was done to resolve the fault.
            </span>

            <textarea
              className="maintenance-action-modal__textarea"
              rows={5}
              maxLength={3000}
              value={notes}
              disabled={
                submitting
              }
              placeholder="Repair or resolution details"
              onChange={(
                event,
              ) => {
                setNotes(
                  event.target
                    .value,
                );
              }}
            />

            <span className="maintenance-action-modal__counter">
              {notes.length}
              {" / "}
              3000
            </span>
          </label>
        ) : (
          <div className="maintenance-action-modal__warning">
            {
              config.warning
            }
          </div>
        )}

        {error ? (
          <div
            className="maintenance-action-modal__error"
            role="alert"
          >
            <strong>
              Maintenance action failed
            </strong>

            <div>
              {actionErrorMessage(
                error,
              )}
            </div>

            {error.requestId ? (
              <div className="maintenance-action-modal__reference">
                Reference:{" "}

                <code>
                  {
                    error.requestId
                  }
                </code>
              </div>
            ) : null}
          </div>
        ) : null}
      </form>
    </Modal>
  );
}

function SummaryRow({
  label,
  value,
}: {
  label: string;

  value: string;
}) {
  return (
    <div className="maintenance-action-modal__summary-row">
      <span>
        {label}
      </span>

      <strong>
        {value || "—"}
      </strong>
    </div>
  );
}

function availableActions(
  status: string,
): MaintenanceAction[] {
  switch (status) {
    case "OPEN":
    case "ASSIGNED":
      return [
        "start",
        "cancel",
      ];

    case "IN_PROGRESS":
      return [
        "resolve",
        "hold",
        "cancel",
      ];

    case "ON_HOLD":
      return [
        "resume",
        "cancel",
      ];

    case "RESOLVED":
      return [
        "close",
      ];

    default:
      return [];
  }
}

function actionConfiguration(
  action:
    MaintenanceAction,
) {
  switch (action) {
    case "resolve":
      return {
        title:
          "Resolve maintenance issue?",
        description:
          "Record that the reported fault has been resolved.",
        submitLabel:
          "Resolve issue",
        loadingLabel:
          "Resolving…",
        warning: "",
      };

    case "hold":
      return {
        title:
          "Put maintenance issue on hold?",
        description:
          "Temporarily pause active maintenance work.",
        submitLabel:
          "Put on hold",
        loadingLabel:
          "Updating…",
        warning:
          "Use On hold when work cannot currently proceed but the issue still requires attention.",
      };

    case "cancel":
      return {
        title:
          "Cancel maintenance issue?",
        description:
          "Cancel maintenance work that is no longer required.",
        submitLabel:
          "Cancel issue",
        loadingLabel:
          "Cancelling…",
        warning:
          "Cancellation closes the operational work request without recording it as successfully resolved. The backend determines whether cancellation is allowed.",
      };

    default:
      return {
        title:
          "Maintenance action",
        description:
          "Update the maintenance issue lifecycle.",
        submitLabel:
          "Continue",
        loadingLabel:
          "Updating…",
        warning:
          "The backend remains authoritative for this lifecycle transition.",
      };
  }
}

function actionErrorMessage(
  error: ApiError,
): string {
  if (
    error.status === 409
  ) {
    return "The maintenance issue changed and this action is no longer valid. Refresh the issue and try again.";
  }

  if (
    error.status === 403
  ) {
    return "You are not authorized to perform this maintenance action.";
  }

  return error.message;
}

function displayEnum(
  value:
    | string
    | null
    | undefined,
): string {
  if (!value?.trim()) {
    return "—";
  }

  return value
    .trim()
    .replace(
      /[\s_-]+/g,
      " ",
    )
    .toLowerCase()
    .replace(
      /^./,
      (character) =>
        character.toUpperCase(),
    );
}
