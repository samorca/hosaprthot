import {
  useEffect,
  useRef,
  useState,
} from "react";

import {
  useNavigate,
} from "react-router-dom";

import {
  normalizeApiError,
  type ApiError,
} from "@/api/errors";

import {
  authUserDisplayName,
  authUserInitials,
} from "@/features/auth/types";

import {
  useAuth,
} from "@/hooks/useAuth";

export function AccountMenu() {
  const navigate =
    useNavigate();

  const {
    user,
    logout,
  } = useAuth();

  const [
    open,
    setOpen,
  ] = useState(false);

  const [
    loggingOut,
    setLoggingOut,
  ] = useState(false);

  const [
    logoutError,
    setLogoutError,
  ] = useState<ApiError | null>(
    null,
  );

  const menuRef =
    useRef<HTMLDivElement | null>(
      null,
    );

  const buttonRef =
    useRef<HTMLButtonElement | null>(
      null,
    );

  const name =
    authUserDisplayName(
      user,
    ) ||
    "Account";

  const initials =
    authUserInitials(
      user,
    ) ||
    "GC";

  useEffect(() => {
    if (!open) {
      return;
    }

    const handlePointerDown = (
      event: MouseEvent,
    ) => {
      const target =
        event.target;

      if (
        !(target instanceof Node)
      ) {
        return;
      }

      if (
        menuRef.current?.contains(
          target,
        ) ||
        buttonRef.current?.contains(
          target,
        )
      ) {
        return;
      }

      setOpen(false);
    };

    const handleKeyDown = (
      event: KeyboardEvent,
    ) => {
      if (
        event.key !== "Escape"
      ) {
        return;
      }

      setOpen(false);

      buttonRef.current?.focus();
    };

    document.addEventListener(
      "mousedown",
      handlePointerDown,
    );

    document.addEventListener(
      "keydown",
      handleKeyDown,
    );

    return () => {
      document.removeEventListener(
        "mousedown",
        handlePointerDown,
      );

      document.removeEventListener(
        "keydown",
        handleKeyDown,
      );
    };
  }, [open]);

  const handleLogout =
    async () => {
      if (loggingOut) {
        return;
      }

      setLoggingOut(true);
      setLogoutError(null);

      try {
        await logout();

        setOpen(false);

        navigate(
          "/login",
          {
            replace: true,
          },
        );
      } catch (error) {
        setLogoutError(
          normalizeApiError(
            error,
          ),
        );
      } finally {
        setLoggingOut(false);
      }
    };

  return (
    <div className="account-menu">
      <button
        ref={buttonRef}
        type="button"
        className="account-menu__trigger"
        aria-label={`Account menu for ${name}`}
        aria-haspopup="menu"
        aria-expanded={open}
        onClick={() => {
          setOpen(
            (current) =>
              !current,
          );

          setLogoutError(null);
        }}
      >
        <span
          className="account-menu__avatar"
          aria-hidden="true"
        >
          {initials}
        </span>

        <span className="account-menu__identity">
          <span className="account-menu__name">
            {name}
          </span>

          <span className="account-menu__email">
            {user?.email ??
              ""}
          </span>
        </span>

        <span
          className="account-menu__chevron"
          aria-hidden="true"
        >
          ▾
        </span>
      </button>

      {open ? (
        <div
          ref={menuRef}
          className="account-menu__popover"
          role="menu"
          aria-label="Account"
        >
          <div className="account-menu__summary">
            <div
              className="account-menu__summary-avatar"
              aria-hidden="true"
            >
              {initials}
            </div>

            <div className="account-menu__summary-copy">
              <strong className="account-menu__summary-name">
                {name}
              </strong>

              {user?.email ? (
                <span className="account-menu__summary-email">
                  {user.email}
                </span>
              ) : null}
            </div>
          </div>

          {user?.roles &&
          user.roles.length > 0 ? (
            <div className="account-menu__roles">
              {user.roles
                .slice(0, 3)
                .map(
                  (role) => (
                    <span
                      key={role}
                      className="account-menu__role"
                    >
                      {displayRole(
                        role,
                      )}
                    </span>
                  ),
                )}
            </div>
          ) : null}

          <div className="account-menu__divider" />

          {user?.properties?.some((property) =>
            ["RECEPTIONIST", "HOUSEKEEPER", "MAINTENANCE_STAFF", "PROPERTY_STAFF"].includes(property.role ?? ""),
          ) ? (
            <button type="button" role="menuitem" className="account-menu__item" onClick={() => {
              setOpen(false);
              navigate("/account/staff-pin");
            }}>
              Staff PIN &amp; sign-in activity
            </button>
          ) : null}

          <button
            type="button"
            role="menuitem"
            className="account-menu__item"
            onClick={() => {
              setOpen(false);

              navigate(
                "/properties",
              );
            }}
          >
            Property access
          </button>

          <button
            type="button"
            role="menuitem"
            className="account-menu__item account-menu__item--danger"
            disabled={loggingOut}
            onClick={() => {
              void handleLogout();
            }}
          >
            {loggingOut
              ? "Signing out…"
              : "Sign out"}
          </button>

          {logoutError ? (
            <div
              className="account-menu__error"
              role="alert"
            >
              <div>
                {
                  logoutError.message
                }
              </div>

              {logoutError.requestId ? (
                <div className="account-menu__error-reference">
                  Reference:{" "}
                  <code>
                    {
                      logoutError.requestId
                    }
                  </code>
                </div>
              ) : null}
            </div>
          ) : null}
        </div>
      ) : null}
    </div>
  );
}

function displayRole(
  role: string,
): string {
  const normalized =
    role.trim();

  if (!normalized) {
    return "User";
  }

  return normalized
    .replace(
      /[\s_.-]+/g,
      " ",
    )
    .toLowerCase()
    .replace(
      /\b\w/g,
      (character) =>
        character.toUpperCase(),
    );
}
