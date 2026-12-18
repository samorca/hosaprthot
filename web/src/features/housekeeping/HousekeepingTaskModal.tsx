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
  Input,
} from "@/components/ui/Input";

import {
  Modal,
} from "@/components/ui/Modal";

import {
  Select,
} from "@/components/ui/Select";

import {
  housekeepingApi,
} from "@/features/housekeeping/api";

import type {
  HousekeepingTask,
  HousekeepingPriority,
  HousekeepingTaskType,
} from "@/features/housekeeping/types";

import {
  RoomSelector,
} from "@/features/rooms/RoomSelector";

import type {
  Room,
} from "@/features/rooms/types";

import {
  useProperty,
} from "@/hooks/useProperty";

export interface HousekeepingTaskModalProps {
  open: boolean;

  onClose: () => void;

  onCreated?: (
    task: HousekeepingTask,
  ) => void;

  initialRoom?: Room | null;

  initialStayId?: string;
}

interface TaskFormState {
  roomId:
    string | null;

  stayId: string;

  type:
    HousekeepingTaskType;

  priority:
    HousekeepingPriority;

  scheduledFor: string;

  notes: string;
}

interface TaskFormErrors {
  roomId?: string;

  stayId?: string;

  type?: string;

  priority?: string;

  scheduledFor?: string;
}

export function HousekeepingTaskModal({
  open,
  onClose,
  onCreated,
  initialRoom = null,
  initialStayId,
}: HousekeepingTaskModalProps) {
  const {
    selectedPropertyId,
  } = useProperty();

  const [form, setForm] =
    useState<TaskFormState>(
      () =>
        createInitialForm(
          initialRoom,
          initialStayId,
        ),
    );

  const [
    errors,
    setErrors,
  ] = useState<TaskFormErrors>(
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
        initialStayId,
      ),
    );

    setErrors({});
    setSubmitError(null);
  }, [
    open,
    initialRoom?.id,
    initialStayId,
  ]);

  /**
   * Property context is an ownership boundary for the selected room.
   */
  useEffect(() => {
    if (!open) {
      return;
    }

    setForm(
      (current) => ({
        ...current,
        roomId: null,
        stayId: "",
      }),
    );

    setErrors({});
    setSubmitError(null);
  }, [
    open,
    selectedPropertyId,
  ]);

  const updateField = <
    K extends keyof TaskFormState,
  >(
    field: K,
    value:
      TaskFormState[K],
  ) => {
    setForm(
      (current) => ({
        ...current,
        [field]: value,
      }),
    );

    setSubmitError(null);

    setErrors(
      (current) => ({
        ...current,
        [field]:
          undefined,
      }),
    );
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

      if (!form.roomId) {
        return;
      }

      setSubmitting(true);

      try {
        const task =
          await housekeepingApi.create(
            selectedPropertyId,
            {
              room_id:
                form.roomId,

              stay_id:
                emptyToUndefined(
                  form.stayId,
                ),

              type:
                form.type,

              priority:
                form.priority,

              scheduled_for:
                form.scheduledFor
                  ? localDateTimeToISOString(
                      form.scheduledFor,
                    )
                  : undefined,

              notes:
                emptyToUndefined(
                  form.notes,
                ),
            },
          );

        onCreated?.(
          task,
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
      title="New housekeeping task"
      description="Create room cleaning, preparation, linen, or inspection work."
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
            form="housekeeping-task-form"
            loading={
              submitting
            }
            loadingLabel="Creating task…"
            disabled={
              !selectedPropertyId
            }
          >
            Create task
          </Button>
        </>
      }
    >
      <form
        id="housekeeping-task-form"
        className="housekeeping-task-form"
        onSubmit={
          handleSubmit
        }
        noValidate
      >
        {!selectedPropertyId ? (
          <div
            className="housekeeping-task-form__warning"
            role="status"
          >
            Select a property before creating housekeeping work.
          </div>
        ) : null}

        {submitError ? (
          <TaskError
            error={
              submitError
            }
          />
        ) : null}

        <section className="housekeeping-task-form__section">
          <div className="housekeeping-task-form__heading">
            <h3>
              Room and work
            </h3>

            <p>
              Choose the physical room and the housekeeping work required.
            </p>
          </div>

          <div className="housekeeping-task-form__grid housekeeping-task-form__grid--2">
            <RoomSelector
              value={
                form.roomId
              }
              required
              disabled={
                submitting
              }
              error={
                errors.roomId
              }
              onChange={
                handleRoomChange
              }
            />

            <Select
              label="Task type"
              required
              value={form.type}
              error={
                errors.type
              }
              disabled={
                submitting
              }
              onChange={(
                event,
              ) => {
                updateField(
                  "type",
                  event.target
                    .value as HousekeepingTaskType,
                );
              }}
            >
              <option value="CHECKOUT_CLEAN">
                Checkout clean
              </option>

              <option value="STAYOVER_CLEAN">
                Stayover clean
              </option>

              <option value="DEEP_CLEAN">
                Deep clean
              </option>

              <option value="TURNDOWN">
                Turndown
              </option>

              <option value="INSPECTION">
                Inspection
              </option>

              <option value="LINEN_CHANGE">
                Linen change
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
                    .value as HousekeepingPriority,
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

            <label className="housekeeping-task-form__field">
              <span className="field__label">
                Scheduled for
              </span>

              <input
                type="datetime-local"
                className={[
                  "housekeeping-task-form__input",

                  errors.scheduledFor
                    ? "housekeeping-task-form__input--error"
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
          </div>
        </section>

        <section className="housekeeping-task-form__section">
          <div className="housekeeping-task-form__heading">
            <h3>
              Related stay
            </h3>

            <p>
              Optional. Associate the housekeeping work with the originating
              stay when that relationship is known.
            </p>
          </div>

          <Input
            label="Stay ID"
            value={
              form.stayId
            }
            error={
              errors.stayId
            }
            disabled={
              submitting
            }
            placeholder="Optional stay ID"
            onChange={(
              event,
            ) => {
              updateField(
                "stayId",
                event.target
                  .value,
              );
            }}
          />
        </section>

        <section className="housekeeping-task-form__section">
          <div className="housekeeping-task-form__heading">
            <h3>
              Instructions
            </h3>

            <p>
              Add concise operational information the housekeeping team needs
              to complete this task.
            </p>
          </div>

          <label className="housekeeping-task-form__field">
            <span className="field__label">
              Notes
            </span>

            <textarea
              className="housekeeping-task-form__textarea"
              rows={4}
              maxLength={2000}
              value={
                form.notes
              }
              disabled={
                submitting
              }
              placeholder="Optional housekeeping instructions"
              onChange={(
                event,
              ) => {
                updateField(
                  "notes",
                  event.target
                    .value,
                );
              }}
            />

            <span className="housekeeping-task-form__counter">
              {form.notes.length}
              {" / "}
              2000
            </span>
          </label>
        </section>

        <div className="housekeeping-task-form__notice">
          Creating a task does not independently change room availability.
          Room-state transitions remain part of the backend housekeeping and
          room-domain workflow.
        </div>
      </form>
    </Modal>
  );
}

function TaskError({
  error,
}: {
  error: ApiError;
}) {
  return (
    <div
      className="housekeeping-task-form__error"
      role="alert"
      aria-live="assertive"
    >
      <strong>
        Unable to create housekeeping task
      </strong>

      <div>
        {error.message}
      </div>

      {error.requestId ? (
        <div className="housekeeping-task-form__reference">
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
  stayId:
    | string
    | undefined,
): TaskFormState {
  return {
    roomId:
      room?.id ??
      null,

    stayId:
      stayId ??
      "",

    type:
      "CHECKOUT_CLEAN",

    priority:
      "NORMAL",

    scheduledFor:
      toLocalDateTimeInput(
        new Date(),
      ),

    notes: "",
  };
}

function validateForm(
  form: TaskFormState,
): TaskFormErrors {
  const errors:
    TaskFormErrors = {};

  if (!form.roomId) {
    errors.roomId =
      "Select a room.";
  }

  if (
    !form.type.trim()
  ) {
    errors.type =
      "Select a task type.";
  }

  if (
    !form.priority.trim()
  ) {
    errors.priority =
      "Select a priority.";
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

function toLocalDateTimeInput(
  date: Date,
): string {
  const year =
    date.getFullYear();

  const month =
    String(
      date.getMonth() + 1,
    ).padStart(
      2,
      "0",
    );

  const day =
    String(
      date.getDate(),
    ).padStart(
      2,
      "0",
    );

  const hour =
    String(
      date.getHours(),
    ).padStart(
      2,
      "0",
    );

  const minute =
    String(
      date.getMinutes(),
    ).padStart(
      2,
      "0",
    );

  return `${year}-${month}-${day}T${hour}:${minute}`;
}

function emptyToUndefined(
  value: string,
): string | undefined {
  const normalized =
    value.trim();

  return normalized ||
    undefined;
}
