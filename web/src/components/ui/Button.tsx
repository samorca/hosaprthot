import {
  forwardRef,
  type ButtonHTMLAttributes,
  type ReactNode,
} from "react";

export type ButtonVariant =
  | "primary"
  | "secondary"
  | "ghost"
  | "danger";

export type ButtonSize =
  | "sm"
  | "md"
  | "lg";

export interface ButtonProps
  extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: ButtonVariant;

  size?: ButtonSize;

  /**
   * Shows a loading indicator and prevents repeated submission.
   */
  loading?: boolean;

  /**
   * Accessible loading message.
   */
  loadingLabel?: string;

  /**
   * Optional content before the button label.
   *
   * Typically an icon.
   */
  leadingIcon?: ReactNode;

  /**
   * Optional content after the button label.
   */
  trailingIcon?: ReactNode;

  /**
   * Expands the button to the available width.
   */
  fullWidth?: boolean;
}

export const Button =
  forwardRef<
    HTMLButtonElement,
    ButtonProps
  >(function Button(
    {
      variant = "primary",
      size = "md",
      loading = false,
      loadingLabel = "Please wait…",
      leadingIcon,
      trailingIcon,
      fullWidth = false,
      disabled,
      type = "button",
      className,
      children,
      ...rest
    },
    ref,
  ) {
    const isDisabled =
      disabled || loading;

    const classes = [
      "button",
      `button--${variant}`,
      `button--${size}`,

      fullWidth
        ? "button--full-width"
        : "",

      loading
        ? "button--loading"
        : "",

      className ?? "",
    ]
      .filter(Boolean)
      .join(" ");

    return (
      <button
        {...rest}
        ref={ref}
        type={type}
        className={classes}
        disabled={isDisabled}
        aria-disabled={
          isDisabled
            ? true
            : undefined
        }
        aria-busy={
          loading
            ? true
            : undefined
        }
      >
        {loading ? (
          <>
            <span
              className="button__spinner"
              aria-hidden="true"
            />

            <span className="button__loading-label">
              {loadingLabel}
            </span>
          </>
        ) : (
          <>
            {leadingIcon ? (
              <span
                className="button__icon button__icon--leading"
                aria-hidden="true"
              >
                {leadingIcon}
              </span>
            ) : null}

            {children ? (
              <span className="button__label">
                {children}
              </span>
            ) : null}

            {trailingIcon ? (
              <span
                className="button__icon button__icon--trailing"
                aria-hidden="true"
              >
                {trailingIcon}
              </span>
            ) : null}
          </>
        )}
      </button>
    );
  });
