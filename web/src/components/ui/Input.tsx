import {
  forwardRef,
  useId,
  type InputHTMLAttributes,
  type ReactNode,
} from "react";

export interface InputProps
  extends Omit<
    InputHTMLAttributes<HTMLInputElement>,
    "size"
  > {
  /**
   * Visible form label.
   *
   * Inputs should normally have a label. Use aria-label only for exceptional
   * compact controls where a visible label would be inappropriate.
   */
  label?: ReactNode;

  /**
   * Supporting information displayed below the field.
   */
  description?: ReactNode;

  /**
   * Validation message.
   *
   * When provided, the input receives aria-invalid and the error message is
   * included in aria-describedby.
   */
  error?: ReactNode;

  /**
   * Optional content rendered before the actual input.
   *
   * Examples:
   *
   *   search icon
   *   currency symbol
   */
  leading?: ReactNode;

  /**
   * Optional content rendered after the actual input.
   *
   * Examples:
   *
   *   password visibility control
   *   clear button
   */
  trailing?: ReactNode;

  inputSize?: "sm" | "md" | "lg";

  fullWidth?: boolean;

  containerClassName?: string;
}

export const Input =
  forwardRef<
    HTMLInputElement,
    InputProps
  >(function Input(
    {
      id,
      label,
      description,
      error,
      leading,
      trailing,
      inputSize = "md",
      fullWidth = true,
      containerClassName,
      className,
      required,
      disabled,
      "aria-describedby":
        ariaDescribedBy,
      ...rest
    },
    ref,
  ) {
    const generatedId =
      useId();

    const inputId =
      id ??
      `input-${generatedId}`;

    const descriptionId =
      description
        ? `${inputId}-description`
        : undefined;

    const errorId =
      error
        ? `${inputId}-error`
        : undefined;

    const describedBy = [
      ariaDescribedBy,
      descriptionId,
      errorId,
    ]
      .filter(Boolean)
      .join(" ") || undefined;

    const containerClasses = [
      "field",

      fullWidth
        ? "field--full-width"
        : "",

      disabled
        ? "field--disabled"
        : "",

      error
        ? "field--error"
        : "",

      containerClassName ?? "",
    ]
      .filter(Boolean)
      .join(" ");

    const inputClasses = [
      "input",
      `input--${inputSize}`,

      leading
        ? "input--has-leading"
        : "",

      trailing
        ? "input--has-trailing"
        : "",

      error
        ? "input--error"
        : "",

      className ?? "",
    ]
      .filter(Boolean)
      .join(" ");

    return (
      <div className={containerClasses}>
        {label ? (
          <label
            className="field__label"
            htmlFor={inputId}
          >
            <span>
              {label}
            </span>

            {required ? (
              <>
                <span
                  className="field__required"
                  aria-hidden="true"
                >
                  *
                </span>

                <span className="sr-only">
                  required
                </span>
              </>
            ) : null}
          </label>
        ) : null}

        {description ? (
          <div
            id={descriptionId}
            className="field__description"
          >
            {description}
          </div>
        ) : null}

        <div className="input-wrapper">
          {leading ? (
            <div
              className="input-wrapper__leading"
              aria-hidden="true"
            >
              {leading}
            </div>
          ) : null}

          <input
            {...rest}
            ref={ref}
            id={inputId}
            required={required}
            disabled={disabled}
            className={inputClasses}
            aria-invalid={
              error
                ? true
                : undefined
            }
            aria-describedby={
              describedBy
            }
          />

          {trailing ? (
            <div className="input-wrapper__trailing">
              {trailing}
            </div>
          ) : null}
        </div>

        {error ? (
          <div
            id={errorId}
            className="field__error"
            role="alert"
          >
            {error}
          </div>
        ) : null}
      </div>
    );
  });
