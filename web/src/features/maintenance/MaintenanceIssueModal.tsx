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
  Select,
} from "@/components/ui/Select";

import {
  maintenanceApi,
} from "@/features/maintenance/api";

import type {
  MaintenanceCategory,
  MaintenanceIssue,
  MaintenancePriority,
} from "@/features/maintenance/types";

import {
  RoomSelector,
} from "@/features/rooms/RoomSelector";

import type {
  Room,
} from "@/features/rooms/types";

import {
  useProperty,
} from "@/hooks/useProperty";

export interface MaintenanceIssueModalProps {
  open: boolean;

  onClose: () => void;

  onCreated?: (
    issue: MaintenanceIssue,
  ) => void;

  initialRoom?: Room | null;
}

interface MaintenanceIssueFormState {
  roomId:
    string | null;

  title: string;

  description: string;

  category:
    MaintenanceCategory;

  priority:
    MaintenancePriority;

  scheduledFor: string;
}

interface MaintenanceIssueFormErrors {
  title?: string;

  description?: string;

  category?: string;

  priority?: string;

  scheduledFor?: string;
}

export function MaintenanceIssueModal({
  open,
  onClose,
  onCreated,
  initialRoom = null,
}: MaintenanceIssueModalProps) {
  const {
    selectedPropertyId,
  } = useProperty();

  const [form, setForm] =
    useState<MaintenanceIssueFormState>(
      () =>
        createInitialForm(
          initialRoom,
        ),
    );

  const [
    errors,
    setErrors,
  ] =
    useState<MaintenanceIssueFormErrors>(
      {},
    );

  const [
    submitError,
    setSubmitError,
  ] = useState<ApiError | null>(
    null,
  );

  const [
    submitting,
    setSubmitting,
  ] = useState(false);

  useEffect(() => {
    if (!open) {
      return;
    }

    setForm(
      createInitialForm(
        initialRoom,
      ),
    );

    setErrors({});
    setSubmitError(null);
  }, [
    initialRoom?.id,
    open,
  ]);

  /**
   * A room belongs to property context, so changing property clears room
   * selection rather than carrying a room ID across property boundaries.
   */
  useEffect(() => {
    if (!open) {
      return;
    }

    setForm(
      (current) => ({
        ...current,
        roomId: null,
      }),
    );

    setErrors({});
    setSubmitError(null);
  }, [
    open,
    selectedPropertyId,
  ]);

  const updateField = <
    K extends keyof MaintenanceIssueFormState,
  >(
    field: K,
    value:
      MaintenanceIssueFormState[K],
  ) => {
    setForm(
      (current) => ({
        ...current,
        [field]:
          value,
      }),
    );

    setSubmitError(null);

    if (
      field === "title" ||
      field === "description" ||
      field === "category" ||
      field === "priority" ||
      field === "scheduledFor"
    ) {
      setErrors(
        (current) => ({
          ...current,
          [field]:
            undefined,
        }),
      );
    }
  };

  const handleRoomChange = (
    room:
      Room | null,
  ) => {
    updateField(
      "roomId",
      room?.id ??
        null,
    );
  };

  const handleSubmit =
    async (
      event:
        FormEvent<HTMLFormElement>,
    ) => {
      event.preventDefault();

      if (
        submitting ||
        !selectedPropertyId
      ) {
        return;
      }

      const validation =
        validateForm(
          form,
        );

      setErrors(
        validation,
      );

      setSubmitError(null);

      if (
        Object.keys(
          validation,
        ).length > 0
      ) {
        return;
      }

      setSubmitting(true);

      try {
        const issue =
          await maintenanceApi.create(
            selectedPropertyId,
            {
              room_id:
                form.roomId ??
                undefined,

              title:
                form.title,

              description:
                emptyToUndefined(
                  form.description,
                ),

              category:
                form.category,

              priority:
                form.priority,

              scheduled_for:
                form.scheduledFor
                  ? localDateTimeToISOString(
                      form.scheduledFor,
                    )
                  : undefined,
            },
          );

        onCreated?.(
          issue,
        );

        onClose();
      } catch (error) {
        setSubmitError(
          normalizeApiError(
            error,
          ),
        );
      } finally {
        setSubmitting(false);
      }
    };

  const handleClose = () => {
    if (submitting) {
      return;
    }

    onClose();
  };

  return (
    <Modal
      open={open}
      title="Report maintenance-specific or property-wide maintenance work item."
      size="lg"
      closeDisabled={
        submitting
      }
      onClose={
        handleClose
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
              handleClose
            }
          >
            Cancel
          </Button>

          <Button
            type="submit"
            form="maintenance-issue-form"
            loading={
              submitting
            }
            loadingLabel="Reporting issue…"
            disabled={
              !selectedPropertyId
            }
          >
            Report issue
          </Button>
        </>
      }
    >
      <form
        id="maintenance-issue-form"
        className="maintenance-issue-form"
        onSubmit={
          handleSubmit
        }
        noValidate
      >
        {!selectedPropertyId ? (
          <div
            className="maintenance-issue-form__warning"
            role="status"
          >
            Select a property before reporting a maintenance issue.
          </div>
        ) : null}

        {submitError ? (
          <SubmissionError
            error={
              submitError
            }
          />
        ) : null}

        <section className="maintenance-issue-form__section">
          <div className="maintenance-issue-form__heading">
            <h3>
              Location
            </h3>

            <p>
              Select a room when the fault is room-specific. Leave the room
              empty for shared property infrastructure.
            </p>
          </div>

          <RoomSelector
            value={
              form.roomId
            }
            label="Room"
            description="Optional. Leave empty for property-wide issues such as lobby HVAC, lifts, generators, or network infrastructure."
            disabled={
              submitting
            }
            onChange={
              handleRoomChange
            }
          />
        </section>

        <section className="maintenance-issue-form__section">
          <div className="maintenance-issue-form__heading">
            <h3>
              Issue
            </h3>

            <p>
              Record enough information for maintenance staff to understand
              and triage the problem.
            </p>
          </div>

          <label className="maintenance-issue-form__field">
            <span className="field__label">
              Title

              <span
                className="field__required"
                aria-hidden="true"
              >
                *
              </span>
            </span>

            <input
              type="text"
              className={[
                "maintenance-issue-form__input",

                errors.title
                  ? "maintenance-issue-form__input--error"
                  : "",
              ]
                .filter(Boolean)
                .join(" ")}
              maxLength={200}
              required
              value={
                form.title
              }
              disabled={
                submitting
              }
              placeholder="Short issue summary"
              onChange={(
                event,
              ) => {
                updateField(
                  "title",
                  event.target
                    .value,
                );
              }}
            />

            {errors.title ? (
              <span
                className="field__error"
                role="alert"
              >
                {errors.title}
              </span>
            ) : null}
          </label>

          <label className="maintenance-issue-form__field">
            <span className="field__label">
              Description
            </span>

            <textarea
              className={[
                "maintenance-issue-form__textarea",

                errors.description
                  ? "maintenance-issue-form__input--error"
                  : "",
              ]
                .filter(Boolean)
                .join(" ")}
              rows={5}
              maxLength={4000}
              value={
                form.description
              }
              disabled={
                submitting
              }
              placeholder="Describe the fault, symptoms, location, or operational impact"
              onChange={(
                event,
              ) => {
                updateField(
                  "description",
                  event.target
                    .value,
                );
              }}
            />

            <span className="maintenance-issue-form__counter">
              {form.description.length}
              {" / "}
              4000
            </span>
          </label>
        </section>

        <section className="maintenance-issue-form__section">
          <div className="maintenance-issue-form__heading">
            <h3>
              Triage
            </h3>

            <p>
              Categorize and prioritize the issue for the maintenance queue.
            </p>
          </div>

          <div className="maintenance-issue-form__grid maintenance-issue-form__grid--2">
            <Select
              label="Category"
              required
              value={
                form.category
              }
              error={
                errors.category
              }
              disabled={
                submitting
              }
              onChange={(
                event,
              ) => {
                updateField(
                  "category",
                  event.target
                    .value as MaintenanceCategory,
                );
              }}
            >
              <option value="ELECTRICAL">
                Electrical
              </option>

              <option value="PLUMBING">
                Plumbing
              </option>

              <option value="HVAC">
                HVAC
              </option>

              <option value="FURNITURE">
                Furniture
              </option>

              <option value="APPLIANCE">
                Appliance
              </option>

              <option value="SAFETY">
                Safety
              </option>

              <option value="STRUCTURAL">
                Structural
              </option>

              <option value="IT">
                IT
              </option>

              <option value="GENERAL">
                General
              </option>

              <option value="OTHER">
                Other
              </option>
            </Select>

            <Select
              label="Priority"
              required
              value={
                form.priority
              }
              error={
                errors.priority
              }
              disabled={
                submitting
              }
              onChange={(
                event,
              ) => {
                updateField(
                  "priority",
                  event.target
                    .value as MaintenancePriority,
                );
              }}
            >
              <option value="LOW">
                Low
              </option>

              <option value="NORMAL">
                Normal
              </option>

              <option value="HIGH">
                High
              </option>

              <option value="URGENT">
                Urgent
              </option>
            </Select>
          </div>
        </section>

        <section className="maintenance-issue-form__section">
          <div className="maintenance-issue-form__heading">
            <h3>
              Schedule
            </h3>

            <p>
              Optionally specify when work is expected to be performed.
            </p>
          </div>

          <label className="maintenance-issue-form__field">
            <span className="field__label">
              Scheduled for
            </span>

            <input
              type="datetime-local"
              className={[
                "maintenance-issue-form__input",

                errors.scheduledFor
                  ? "maintenance-issue-form__input--error"
                  : "",
              ]
                .filter(Boolean)
                .join(" ")}
              value={
                form.scheduledFor
              }
              disabled={
                submitting
              }
              onChange={(
                event,
              ) => {
                updateField(
                  "scheduledFor",
                  event.target
                    .value,
                );
              }}
            />

            {errors.scheduledFor ? (
              <span
                className="field__error"
                role="alert"
              >
                {
                  errors.scheduledFor
                }
              </span>
            ) : null}
          </label>
        </section>

        <div className="maintenance-issue-form__notice">
          Reporting an issue does not independently remove a room from sale.
          The backend maintenance/room workflow remains responsible for
          deciding whether a fault requires an operational room-state change.
        </div>
      </form>
    </Modal>
  );
}

function SubmissionError({
  error,
}: {
  error: ApiError;
}) {
  return (
    <div
      className="maintenance-issue-form__error"
      role="alert"
      aria-live="assertive"
    >
      <strong>
        Unable to report maintenance issue
      </strong>

      <div>
        {error.message}
      </div>

      {error.requestId ? (
        <div className="maintenance-issue-form__reference">
          Reference:{" "}

          <code>
            {
              error.requestId
            }
          </code>
        </div>
      ) : null}
    </div>
  );
}

function createInitialForm(
  room:
    | Room
    | null
    | undefined,
): MaintenanceIssueFormState {
  return {
    roomId:
      room?.id ??
      null,

    title: "",

    description: "",

    category:
      "GENERAL",

    priority:
      "NORMAL",

    scheduledFor: "",
  };
}

function validateForm(
  form:
    MaintenanceIssueFormState,
): MaintenanceIssueFormErrors {
  const errors:
    MaintenanceIssueFormErrors = {};

  const title =
    form.title.trim();

  if (!title) {
    errors.title =
      "Issue title is required.";
  } else if (
    title.length < 3
  ) {
    errors.title =
      "Issue title must contain at least 3 characters.";
  }

  if (
    !form.category.trim()
  ) {
    errors.category =
      "Select a maintenance category.";
  }

  if (
    !form.priority.trim()
  ) {
    errors.priority =
      "Select a maintenance priority.";
  }

  if (
    form.scheduledFor &&
    !parseLocalDateTime(
      form.scheduledFor,
    )
  ) {
    errors.scheduledFor =
      "Enter a valid scheduled time.";
  }

  return errors;
}

function localDateTimeToISOString(
  value: string,
): string {
  const date =
    parseLocalDateTime(
      value,
    );

  if (!date) {
    throw new Error(
      "A valid scheduled time is required.",
    );
  }

  return date.toISOString();
}

function parseLocalDateTime(
  value: string,
): Date | null {
  const match =
    /^(\d{4})-(\d{2})-(\d{2})T(\d{2}):(\d{2})$/.exec(
      value,
    );

  if (!match) {
    return null;
  }

  const year =
    Number(match[1]);

  const month =
    Number(match[2]);

  const day =
    Number(match[3]);

  const hour =
    Number(match[4]);

  const minute =
    Number(match[5]);

  const date =
    new Date(
      year,
      month - 1,
      day,
      hour,
      minute,
      0,
      0,
    );

  if (
    date.getFullYear() !==
      year ||
    date.getMonth() !==
      month - 1 ||
    date.getDate() !==
      day ||
    date.getHours() !==
      hour ||
    date.getMinutes() !==
      minute
  ) {
    return null;
  }

  return date;
}

function emptyToUndefined(
  value: string,
): string | undefined {
  const normalized =
    value.trim();

  return normalized ||
    undefined;
}
