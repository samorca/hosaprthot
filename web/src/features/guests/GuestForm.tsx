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
  Select,
} from "@/components/ui/Select";

import {
  guestsApi,
} from "@/features/guests/api";

import type {
  CreateGuestInput,
  Guest,
  UpdateGuestInput,
} from "@/features/guests/types";

import {
  useProperty,
} from "@/hooks/useProperty";

export interface GuestFormProps {
  /**
   * When supplied, the form edits an existing guest.
   *
   * When omitted, the form creates a new guest.
   */
  guest?: Guest | null;

  onSaved?: (
    guest: Guest,
  ) => void;

  onCancel?: () => void;

  submitLabel?: string;

  compact?: boolean;
}

interface GuestFormState {
  firstName: string;

  lastName: string;

  email: string;

  phone: string;

  dateOfBirth: string;

  nationality: string;

  preferredLanguage: string;

  status: string;

  notes: string;
}

interface GuestFormErrors {
  firstName?: string;

  lastName?: string;

  email?: string;

  phone?: string;

  dateOfBirth?: string;
}

export function GuestForm({
  guest,
  onSaved,
  onCancel,
  submitLabel,
  compact = false,
}: GuestFormProps) {
  const {
    selectedPropertyId,
  } = useProperty();

  const isEditing =
    Boolean(guest);

  const [form, setForm] =
    useState<GuestFormState>(
      () =>
        formFromGuest(
          guest,
        ),
    );

  const [
    errors,
    setErrors,
  ] = useState<GuestFormErrors>(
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

  /**
   * Refresh form state when the owning dialog switches to a different guest.
   */
  useEffect(() => {
    setForm(
      formFromGuest(
        guest,
      ),
    );

    setErrors({});
    setSubmitError(null);
  }, [guest]);

  const updateField = <
    K extends keyof GuestFormState,
  >(
    field: K,
    value: GuestFormState[K],
  ) => {
    setForm(
      (current) => ({
        ...current,
        value,
      }),
    );

    setSubmitError(null);

    if (
      field ===
        "firstName" ||
      field ===
        "lastName" ||
      field ===
        "email" ||
      field ===
        "phone" ||
      field ===
        "dateOfBirth"
    ) {
      setErrors(
        (current) => ({
          ...current,
          undefined,
        }),
      );
    }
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
        validateGuestForm(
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
        let saved:
          Guest;

        if (guest) {
          saved =
            await guestsApi.update(
              selectedPropertyId,
              guest.id,
              toUpdateInput(
                form,
              ),
            );
        } else {
          saved =
            await guestsApi.create(
              selectedPropertyId,
              toCreateInput(
                form,
              ),
            );
        }

        onSaved?.(
          saved,
        );

        if (!guest) {
          setForm(
            emptyGuestForm(),
          );
        }

        setErrors({});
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

  if (!selectedPropertyId) {
    return (
      <div
        className="guest-form__property-warning"
        role="status"
      >
        Select a property before creating or editing a guest.
      </div>
    );
  }

  return (
    <form
      className={[
        "guest-form",

        compact
          ? "guest-form--compact"
          : "",
      ]
        .filter(Boolean)
        .join(" ")}
      onSubmit={
        handleSubmit
      }
      noValidate
    >
      {submitError ? (
        <GuestFormError
          error={
            submitError
          }
        />
      ) : null}

      <section className="guest-form__section">
        <div className="guest-form__section-heading">
          <h3>
            Guest details
          </h3>

          <p>
            Basic identity and contact information used by reservations and
            front-desk operations.
          </p>
        </div>

        <div className="guest-form__grid guest-form__grid--2">
          <Input
            label="First name"
            name="firstName"
            autoComplete="given-name"
            required
            value={
              form.firstName
            }
            error={
              errors.firstName
            }
            disabled={
              submitting
            }
            onChange={(
              event,
            ) => {
              updateField(
                "firstName",
                event.target
                  .value,
              );
            }}
          />

          <Input
            label="Last name"
            name="lastName"
            autoComplete="family-name"
            required
            value={
              form.lastName
            }
            error={
              errors.lastName
            }
            disabled={
              submitting
            }
            onChange={(
              event,
            ) => {
              updateField(
                "lastName",
                event.target
                  .value,
              );
            }}
          />

          <Input
            type="email"
            label="Email"
            name="email"
            autoComplete="email"
            value={form.email}
            error={
              errors.email
            }
            disabled={
              submitting
            }
            onChange={(
              event,
            ) => {
              updateField(
                "email",
                event.target
                  .value,
              );
            }}
          />

          <Input
            type="tel"
            label="Phone"
            name="phone"
            autoComplete="tel"
            value={form.phone}
            error={
              errors.phone
            }
            disabled={
              submitting
            }
            onChange={(
              event,
            ) => {
              updateField(
                "phone",
                event.target
                  .value,
              );
            }}
          />

          <Input
            type="date"
            label="Date of birth"
            name="dateOfBirth"
            value={
              form.dateOfBirth
            }
            error={
              errors.dateOfBirth
            }
            disabled={
              submitting
            }
            onChange={(
              event,
            ) => {
              updateField(
                "dateOfBirth",
                event.target
                  .value,
              );
            }}
          />

          <Input
            label="Nationality"
            name="nationality"
            autoComplete="country-name"
            value={
              form.nationality
            }
            disabled={
              submitting
            }
            onChange={(
              event,
            ) => {
              updateField(
                "nationality",
                event.target
                  .value,
              );
            }}
          />

          <Input
            label="Preferred language"
            name="preferredLanguage"
            value={
              form.preferredLanguage
            }
            placeholder="English"
            disabled={
              submitting
            }
            onChange={(
              event,
            ) => {
              updateField(
                "preferredLanguage",
                event.target
                  .value,
              );
            }}
          />

          {isEditing ? (
            <Select
              label="Status"
              value={
                form.status
              }
              disabled={
                submitting
              }
              onChange={(
                event,
              ) => {
                updateField(
                  "status",
                  event.target
                    .value,
                );
              }}
            >
              <option value="ACTIVE">
                Active
              </option>

              <option value="INACTIVE">
                Inactive
              </option>

              <option value="BLOCKED">
                Blocked
              </option>
            </Select>
          ) : null}
        </div>
      </section>

      <section className="guest-form__section">
        <div className="guest-form__section-heading">
          <h3>
            Operational notes
          </h3>

          <p>
            Keep notes relevant to normal hotel operations. Sensitive identity
            documentation should use the dedicated guest-detail workflow.
          </p>
        </div>

        <label className="guest-form__textarea-field">
          <span className="field__label">
            Notes
          </span>

          <textarea
            name="notes"
            className="guest-form__textarea"
            rows={4}
            value={form.notes}
            disabled={
              submitting
            }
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
        </label>
      </section>

      <div className="guest-form__actions">
        {onCancel ? (
          <Button
            type="button"
            variant="secondary"
            disabled={
              submitting
            }
            onClick={
              onCancel
            }
          >
            Cancel
          </Button>
        ) : null}

        <Button
          type="submit"
          loading={
            submitting
          }
          loadingLabel={
            isEditing
              ? "Saving guest…"
              : "Creating guest…"
          }
        >
          {submitLabel ??
            (
              isEditing
                ? "Save guest"
                : "Create guest"
            )}
        </Button>
      </div>
    </form>
  );
}

function GuestFormError({
  error,
}: {
  error: ApiError;
}) {
  return (
    <div
      className="guest-form__error"
      role="alert"
      aria-live="assertive"
    >
      <strong>
        Unable to save guest
      </strong>

      <div>
        {error.message}
      </div>

      {error.requestId ? (
        <div className="guest-form__error-reference">
          Reference:{" "}

          <code>
            {error.requestId}
          </code>
        </div>
      ) : null}
    </div>
  );
}

function emptyGuestForm():
  GuestFormState {
  return {
    firstName: "",

    lastName: "",

    email: "",

    phone: "",

    dateOfBirth: "",

    nationality: "",

    preferredLanguage:
      "",

    status: "ACTIVE",

    notes: "",
  };
}

function formFromGuest(
  guest:
    | Guest
    | null
    | undefined,
): GuestFormState {
  if (!guest) {
    return emptyGuestForm();
  }

  return {
    firstName:
      guest.first_name ??
      "",

    lastName:
      guest.last_name ??
      "",

    email:
      guest.email ??
      "",

    phone:
      guest.phone ??
      "",

    dateOfBirth:
      guest.date_of_birth ??
      "",

    nationality:
      guest.nationality ??
      "",

    preferredLanguage:
      guest.preferred_language ??
      "",

    status:
      guest.status ??
      "ACTIVE",

    notes:
      guest.notes ??
      "",
  };
}

function validateGuestForm(
  form: GuestFormState,
): GuestFormErrors {
  const errors:
    GuestFormErrors = {};

  if (
    !form.firstName.trim()
  ) {
    errors.firstName =
      "First name is required.";
  }

  if (
    !form.lastName.trim()
  ) {
    errors.lastName =
      "Last name is required.";
  }

  const email =
    form.email.trim();

  if (
    email &&
    !looksLikeEmail(email)
  ) {
    errors.email =
      "Enter a valid email address.";
  }

  const phone =
    form.phone.trim();

  if (
    phone &&
    phone.length < 5
  ) {
    errors.phone =
      "Enter a valid phone number.";
  }

  if (
    form.dateOfBirth &&
    !isValidDateInput(
      form.dateOfBirth,
    )
  ) {
    errors.dateOfBirth =
      "Enter a valid date of birth.";
  }

  return errors;
}

function toCreateInput(
  form: GuestFormState,
): CreateGuestInput {
  return {
    first_name:
      form.firstName,

    last_name:
      form.lastName,

    email:
      emptyToUndefined(
        form.email,
      ),

    phone:
      emptyToUndefined(
        form.phone,
      ),

    date_of_birth:
      emptyToUndefined(
        form.dateOfBirth,
      ),

    nationality:
      emptyToUndefined(
        form.nationality,
      ),

    preferred_language:
      emptyToUndefined(
        form.preferredLanguage,
      ),

    notes:
      emptyToUndefined(
        form.notes,
      ),
  };
}

function toUpdateInput(
  form: GuestFormState,
): UpdateGuestInput {
  return {
    first_name:
      form.firstName,

    last_name:
      form.lastName,

    email:
      emptyToUndefined(
        form.email,
      ),

    phone:
      emptyToUndefined(
        form.phone,
      ),

    date_of_birth:
      emptyToUndefined(
        form.dateOfBirth,
      ),

    nationality:
      emptyToUndefined(
        form.nationality,
      ),

    preferred_language:
      emptyToUndefined(
        form.preferredLanguage,
      ),

    status:
      form.status,

    notes:
      emptyToUndefined(
        form.notes,
      ),
  };
}

function emptyToUndefined(
  value: string,
): string | undefined {
  const normalized =
    value.trim();

  return normalized ||
    undefined;
}

function looksLikeEmail(
  value: string,
): boolean {
  return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(
    value,
  );
}

function isValidDateInput(
  value: string,
): boolean {
  const match =
    /^(\d{4})-(\d{2})-(\d{2})$/.exec(
      value,
    );

  if (!match) {
    return false;
  }

  const year =
    Number(match[1]);

  const month =
    Number(match[2]);

  const day =
    Number(match[3]);

  const date =
    new Date(
      year,
      month - 1,
      day,
      12,
      0,
      0,
      0,
    );

  return (
    date.getFullYear() ===
      year &&
    date.getMonth() ===
      month - 1 &&
    date.getDate() ===
      day
  );
}
