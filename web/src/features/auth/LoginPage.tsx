import {
  useEffect,
  useState,
  type FormEvent,
} from "react";

import {
  Navigate,
  useLocation,
  useNavigate,
} from "react-router-dom";

import {
  normalizeApiError,
  type ApiError,
} from "@/api/errors";

import {
  appConfig,
} from "@/app/config";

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
  useAuth,
} from "@/hooks/useAuth";

interface LoginLocationState {
  returnTo?: string;
}

interface LoginErrors {
  email?: string;

  password?: string;
}

/**
 * Gold Crown International Hotel staff sign-in page.
 *
 * Authentication credentials are submitted directly to the backend through
 * AuthProvider. The password is not persisted in browser storage.
 */
export function LoginPage() {
  const navigate =
    useNavigate();

  const location =
    useLocation();

  const {
    login,
    loginStaffPIN,
    status,
    isAuthenticated,
  } = useAuth();

  const [pinMode, setPinMode] = useState(false);
  const [email, setEmail] =
    useState("");

  const [
    password,
    setPassword,
  ] = useState("");

  const [
    showPassword,
    setShowPassword,
  ] = useState(false);

  const [
    submitting,
    setSubmitting,
  ] = useState(false);

  const [
    errors,
    setErrors,
  ] = useState<LoginErrors>(
    {},
  );

  const [
    submitError,
    setSubmitError,
  ] = useState<ApiError | null>(
    null,
  );

  const returnTo =
    getReturnTo(
      location.state,
    );

  // Clear an old API error when the user changes credentials.
  useEffect(() => {
    if (!submitError) {
      return;
    }

    setSubmitError(null);
  }, [
    email,
    password,
  ]);

  if (
    status !== "initializing" &&
    isAuthenticated
  ) {
    return (
      <Navigate
        to={returnTo}
        replace
      />
    );
  }

  const handleSubmit =
    async (
      event:
        FormEvent<HTMLFormElement>,
    ) => {
      event.preventDefault();

      if (submitting) {
        return;
      }

      const validation =
        pinMode
          ? {
              ...(!email.trim() ? { email: "Employee ID is required." } : {}),
              ...(!/^[0-9]{8,12}$/.test(password) ? { password: "Enter your 8 to 12 digit PIN." } : {}),
            }
          : validateLogin(email, password);

      setErrors(
        validation,
      );

      setSubmitError(
        null,
      );

      if (
        Object.keys(
          validation,
        ).length > 0
      ) {
        return;
      }

      setSubmitting(true);

      try {
        if (pinMode) {
          await loginStaffPIN({ employee_id: email.trim(), pin: password });
        } else {
          await login({ email: email.trim(), password });
        }

        // Remove the password from component state as soon as authentication
        // succeeds.
        setPassword("");

        navigate(
          returnTo,
          {
            replace: true,
          },
        );
      } catch (error) {
        const normalized =
          normalizeApiError(
            error,
          );

        setSubmitError(
          normalized,
        );

        // Avoid retaining the password after a failed authentication attempt.
        setPassword("");
      } finally {
        setSubmitting(false);
      }
    };

  return (
    <main className="login-page">
      <div className="login-page__background">
        <div className="login-page__brand-panel">
          <div className="login-page__brand">
            <div
              className="login-page__brand-mark"
              aria-hidden="true"
            >
              GC
            </div>

            <div>
              <div className="login-page__brand-name">
                Gold Crown Intl
              </div>

              <div className="login-page__brand-subtitle">
                Hotel & Hospitality
              </div>
            </div>
          </div>

          <div className="login-page__welcome">
            <p className="login-page__eyebrow">
              Staff portal
            </p>

            <h1 className="login-page__welcome-title">
              Welcome back
            </h1>

            <p className="login-page__welcome-copy">
              Manage reservations, rooms, guests,
              operations, billing, payments, and
              reporting from one workspace.
            </p>
          </div>

          <div className="login-page__environment">
            {appConfig.environment !==
            "production" ? (
              <>
                Environment:{" "}
                <strong>
                  {
                    appConfig.environment
                  }
                </strong>
              </>
            ) : null}
          </div>
        </div>

        <div className="login-page__form-panel">
          <Card
            className="login-card"
            padding="lg"
          >
            <CardHeader
              title="Sign in"
              description="Use your Gold Crown Intl staff account."
            />

            <CardBody>
              {submitError ? (
                <LoginError
                  error={
                    submitError
                  }
                  pinMode={pinMode}
                />
              ) : null}

              <button type="button" className="public-rooms__text-link" onClick={() => {
                setPinMode((current) => !current);
                setEmail("");
                setPassword("");
                setErrors({});
                setSubmitError(null);
              }}>
                {pinMode ? "Use email and password" : "Staff: sign in with employee ID and PIN"}
              </button>

              <form
                className="login-form"
                onSubmit={
                  handleSubmit
                }
                noValidate
              >
                <Input
                  type={pinMode ? "text" : "email"}
                  label={pinMode ? "Employee ID" : "Email address"}
                  name={pinMode ? "employee_id" : "email"}
                  value={email}
                  autoComplete="username"
                  inputMode={pinMode ? "text" : "email"}
                  placeholder={pinMode ? "Employee ID" : "name@example.com"}
                  required
                  disabled={
                    submitting
                  }
                  error={
                    errors.email
                  }
                  onChange={(
                    event,
                  ) => {
                    setEmail(
                      event.target
                        .value,
                    );

                    if (
                      errors.email
                    ) {
                      setErrors(
                        (
                          current,
                        ) => ({
                          ...current,
                          email:
                            undefined,
                        }),
                      );
                    }
                  }}
                />

                <Input
                  type={
                    showPassword
                      ? "text"
                      : "password"
                  }
                  label={pinMode ? "PIN" : "Password"}
                  name={pinMode ? "pin" : "password"}
                  value={
                    password
                  }
                  autoComplete="current-password"
                  inputMode={pinMode ? "numeric" : "text"}
                  required
                  disabled={
                    submitting
                  }
                  error={
                    errors.password
                  }
                  trailing={
                    <button
                      type="button"
                      className="password-toggle"
                      onClick={() => {
                        setShowPassword(
                          (
                            current,
                          ) =>
                            !current,
                        );
                      }}
                      disabled={
                        submitting
                      }
                      aria-label={
                        showPassword
                          ? "Hide password"
                          : "Show password"
                      }
                      aria-pressed={
                        showPassword
                      }
                    >
                      {showPassword
                        ? "Hide"
                        : "Show"}
                    </button>
                  }
                  onChange={(
                    event,
                  ) => {
                    setPassword(
                      event.target
                        .value,
                    );

                    if (
                      errors.password
                    ) {
                      setErrors(
                        (
                          current,
                        ) => ({
                          ...current,
                          password:
                            undefined,
                        }),
                      );
                    }
                  }}
                />

                <Button
                  type="submit"
                  fullWidth
                  loading={
                    submitting
                  }
                  loadingLabel="Signing in…"
                >
                  Sign in
                </Button>
              </form>
            </CardBody>
          </Card>

          <footer className="login-page__footer">
            <span>
              {appConfig.name}
            </span>

            <span aria-hidden="true">
              ·
            </span>

            <span>
              {appConfig.version}
            </span>
          </footer>
        </div>
      </div>
    </main>
  );
}

function LoginError({
  error,
  pinMode,
}: {
  error: ApiError;
  pinMode: boolean;
}) {
  const message =
    loginErrorMessage(
      error,
    );

  return (
    <div
      className="login-error"
      role="alert"
      aria-live="assertive"
    >
      <strong className="login-error__title">
        Unable to sign in
      </strong>

      <div className="login-error__message">
        {error.isUnauthenticated && pinMode ? "The employee ID or PIN is incorrect, or PIN access is unavailable." : message}
      </div>

      {error.requestId ? (
        <div className="login-error__reference">
          Reference:{" "}

          <code>
            {error.requestId}
          </code>
        </div>
      ) : null}
    </div>
  );
}

function loginErrorMessage(
  error: ApiError,
): string {
  if (
    error.isUnauthenticated
  ) {
    // Do not tell the caller whether the email address or password was the
    // incorrect credential.
    return "The email address or password is incorrect.";
  }

  if (
    error.isRateLimited
  ) {
    return "Too many sign-in attempts. Please wait and try again.";
  }

  if (
    error.isUnavailable
  ) {
    return "Gold Crown Intl is temporarily unavailable. Please try again shortly.";
  }

  return error.message;
}

function validateLogin(
  email: string,
  password: string,
): LoginErrors {
  const result:
    LoginErrors = {};

  const normalizedEmail =
    email.trim();

  if (!normalizedEmail) {
    result.email =
      "Email address is required.";
  } else if (
    !looksLikeEmail(
      normalizedEmail,
    )
  ) {
    result.email =
      "Enter a valid email address.";
  }

  if (!password) {
    result.password =
      "Password is required.";
  }

  return result;
}

/**
 * Lightweight usability validation only.
 *
 * The backend remains authoritative for valid account identifiers and
 * authentication.
 */
function looksLikeEmail(
  value: string,
): boolean {
  return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(
    value,
  );
}

function getReturnTo(
  state: unknown,
): string {
  if (
    state === null ||
    typeof state !==
      "object"
  ) {
    return "/dashboard";
  }

  const candidate =
    state as LoginLocationState;

  if (
    typeof candidate.returnTo !==
      "string"
  ) {
    return "/dashboard";
  }

  const returnTo =
    candidate.returnTo.trim();

  // Prevent an external URL from being used as a post-login redirect.
  if (
    !returnTo.startsWith("/") ||
    returnTo.startsWith("//")
  ) {
    return "/dashboard";
  }

  // Login should not redirect straight back to itself.
  if (
    returnTo.startsWith(
      "/login",
    )
  ) {
    return "/dashboard";
  }

  return returnTo;
}
