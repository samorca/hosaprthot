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
  housekeepingApi,
} from "@/features/housekeeping/api";

import {
  housekeepingRoomName,
  normalizeHousekeepingStatus,
  type HousekeepingTask,
} from "@/features/housekeeping/types";

import {
  useProperty,
} from "@/hooks/useProperty";
import {
  usePermission,
} from "@/hooks/useAuth";

export interface HousekeepingActionsProps {
  task: HousekeepingTask;

  onChanged?: (
    task: HousekeepingTask,
  ) => void;

  compact?: boolean;
}

type HousekeepingAction =
  | "start"
  | "complete"
  | "inspect"
  | "cancel";

export function HousekeepingActions({
  task,
  onChanged,
  compact = false,
}: HousekeepingActionsProps) {
  const {
    selectedPropertyId,
  } = useProperty();
  const canManageHousekeeping =
    usePermission("housekeeping.update");

  const [
    activeAction,
    setActiveAction,
  ] =
    useState<HousekeepingAction | null>(
      null,
    );

  const [
    runningAction,
    setRunningAction,
  ] =
    useState<HousekeepingAction | null>(
      null,
    );

  const [
    error,
    setError,
  ] = useState<ApiError | null>(
    null,
  );

  const status =
    normalizeHousekeepingStatus(
      task.status,
    );

  const actions =
    availableActions(
      status,
    );

  const runSimpleAction =
    async (
      action:
        | "start"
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
          HousekeepingTask;

        if (action === "start") {
          updated =
            await housekeepingApi.start(
              selectedPropertyId,
              task.id,
            );
        } else {
          updated =
            await housekeepingApi.cancel(
              selectedPropertyId,
              task.id,
            );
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

  if (!canManageHousekeeping || actions.length === 0) {
    return (
      <span className="housekeeping-actions__none">
        —
      </span>
    );
  }

  return (
    <>
      <div
        className={[
          "housekeeping-actions",

          compact
            ? "housekeeping-actions--compact"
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
              void runSimpleAction(
                "start",
              );
            }}
          >
            Start
          </Button>
        ) : null}

        {actions.includes(
          "complete",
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
                "complete",
              );
            }}
          >
            Complete
          </Button>
        ) : null}

        {actions.includes(
          "inspect",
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
                "inspect",
              );
            }}
          >
            Inspect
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

      <HousekeepingActionModal
        open={
          activeAction !==
          null
        }
        action={
          activeAction
        }
        task={task}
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
            "cancel"
          ) {
            await runSimpleAction(
              "cancel",
            );

            return;
          }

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
              HousekeepingTask;

            if (
              action ===
              "complete"
            ) {
              updated =
                await housekeepingApi.complete(
                  selectedPropertyId,
                  task.id,
                  {
                    completed_at:
                      new Date()
                        .toISOString(),

                    notes:
                      notes.trim() ||
                      undefined,
                  },
                );
            } else {
              updated =
                await housekeepingApi.inspect(
                  selectedPropertyId,
                  task.id,
                  {
                    inspected_at:
                      new Date()
                        .toISOString(),

                    notes:
                      notes.trim() ||
                      undefined,
                  },
                );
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
        }}
      />
    </>
  );
}

function HousekeepingActionModal({
  open,
  action,
  task,
  error,
  submitting,
  onClose,
  onSubmit,
}: {
  open: boolean;

  action:
    HousekeepingAction | null;

  task:
    HousekeepingTask;

  error:
    ApiError | null;

  submitting:
    boolean;

  onClose: () => void;

  onSubmit: (
    action:
      HousekeepingAction,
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
    open,
    action,
    task.id,
  ]);

  if (!action) {
    return null;
  }

  const config =
    actionConfiguration(
      action,
    );

  const handleSubmit =
    (event:
      FormEvent<HTMLFormElement>) => {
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
            form="housekeeping-action-form"
            variant={
              action === "cancel"
                ? "danger"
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
        id="housekeeping-action-form"
        className="housekeeping-action-modal"
        onSubmit={
          handleSubmit
        }
      >
        <div className="housekeeping-action-modal__summary">
          <SummaryRow
            label="Room"
            value={
              housekeepingRoomName(
                task,
              )
            }
          />

          <SummaryRow
            label="Task"
            value={
              displayEnum(
                task.type,
              )
            }
          />

          <SummaryRow
            label="Current status"
            value={
              displayEnum(
                task.status,
              )
            }
          />
        </div>

        {action !== "cancel" ? (
          <label className="housekeeping-action-modal__field">
            <span className="field__label">
              Notes
            </span>

            <span className="field__description">
              Optional operational notes for this lifecycle action.
            </span>

            <textarea
              className="housekeeping-action-modal__textarea"
              rows={4}
              maxLength={2000}
              value={notes}
              disabled={
                submitting
              }
              onChange={(
                event,
              ) => {
                setNotes(
                  event.target.value,
                );
              }}
            />

            <span className="housekeeping-action-modal__counter">
              {notes.length}
              {" / "}
              2000
            </span>
          </label>
        ) : (
          <div className="housekeeping-action-modal__warning">
            Cancel this housekeeping task only when the work is no longer
            required. The backend remains responsible for determining whether
            cancellation is valid in the current task state.
          </div>
        )}

        {error ? (
          <div
            className="housekeeping-action-modal__error"
            role="alert"
          >
            <strong>
              Action failed
            </strong>

            <div>
              {actionErrorMessage(
                error,
              )}
            </div>

            {error.requestId ? (
              <div className="housekeeping-action-modal__reference">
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
    <div className="housekeeping-action-modal__summary-row">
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
): HousekeepingAction[] {
  switch (status) {
    case "PENDING":
    case "ASSIGNED":
      return [
        "start",
        "cancel",
      ];

    case "IN_PROGRESS":
      return [
        "complete",
        "cancel",
      ];

    case "INSPECTION_REQUIRED":
      return [
        "inspect",
        "cancel",
      ];

    default:
      return [];
  }
}

function actionConfiguration(
  action:
    HousekeepingAction,
) {
  switch (action) {
    case "complete":
      return {
        title:
          "Complete housekeeping task?",
        description:
          "Record completion of the housekeeping work.",
        submitLabel:
          "Complete task",
        loadingLabel:
          "Completing…",
      };

    case "inspect":
      return {
        title:
          "Complete inspection?",
        description:
          "Record inspection of the housekeeping work.",
        submitLabel:
          "Complete inspection",
        loadingLabel:
          "Inspecting…",
      };

    case "cancel":
      return {
        title:
          "Cancel housekeeping task?",
        description:
          "Cancel work that is no longer required.",
        submitLabel:
          "Cancel task",
        loadingLabel:
          "Cancelling…",
      };

    default:
      return {
        title:
          "Start housekeeping task?",
        description:
          "Start the housekeeping work.",
        submitLabel:
          "Start task",
        loadingLabel:
          "Starting…",
      };
  }
}

function actionErrorMessage(
  error:
    ApiError,
): string {
  if (
    error.status === 409
  ) {
    return "The housekeeping task changed and this lifecycle action is no longer valid. Refresh the task and try again.";
  }

  if (
    error.status === 403
  ) {
    return "You are not authorized to perform this housekeeping action.";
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
