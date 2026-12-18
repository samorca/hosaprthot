import {
  forwardRef,
  useId,
  type ReactNode,
  type SelectHTMLAttributes,
} from "react";

export interface SelectOption {
  value: string;

  label: string;

  disabled?: boolean;
}

export interface SelectProps
  extends Omit<
    SelectHTMLAttributes<HTMLSelectElement>,
    "size"
  > {
  /**
   * Visible field label.
   */
  label?: ReactNode;

  /**
   * Supporting information displayed below the label.
   */
  description?: ReactNode;

  /**
   * Validation message.
   */
  error?: ReactNode;

  /**
   * Optional placeholder rendered as the first select option.
   */
  placeholder?: string;

  /**
   * Typed convenience options.
   *
   * If children are provided, children take precedence.
   */
  options?: readonly SelectOption[];

  selectSize?: "sm" | "md" | "lg";

  fullWidth?: boolean;

  containerClassName?: string;
}

export const Select =
  forwardRef<
    HTMLSelectElement,
    SelectProps
  >(function Select(
    {
      id,
      label,
      description,
      error,
      placeholder,
      options,
      selectSize = "md",
      fullWidth = true,
      containerClassName,
      className,
      required,
      disabled,
      children,
      "aria-describedby":
        ariaDescribedBy,
      ...rest
    },
    ref,
  ) {
    const generatedId =
      useId();

    const selectId =
      id ??
      `select-${generatedId}`;

    const descriptionId =
      description
        ? `${selectId}-description`
        : undefined;

    const errorId =
      error
        ? `${selectId}-error`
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

    const selectClasses = [
      "select",
      `select--${selectSize}`,

      error
        ? "select--error"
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
            htmlFor={selectId}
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

        <div className="select-wrapper">
          <select
            {...rest}
            ref={ref}
            id={selectId}
            required={required}
            disabled={disabled}
            className={selectClasses}
            aria-invalid={
              error
                ? true
                : undefined
            }
            aria-describedby={
              describedBy
            }
          >
            {placeholder ? (
              <option
                value=""
                disabled={required}
              >
                {placeholder}
              </option>
            ) : null}

            {children ??
              options?.map(
                (option) => (
                  <option
                    key={option.value}
                    value={option.value}
                    disabled={
                      option.disabled
                    }
                  >
                    {option.label}
                  </option>
                ),
              )}
          </select>

          <span
            className="select-wrapper__indicator"
            aria-hidden="true"
          >
            ▾
          </span>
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
