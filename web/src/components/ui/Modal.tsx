import {
  useEffect,
  useId,
  useRef,
  type MouseEvent,
  type ReactNode,
} from "react";
import { createPortal } from "react-dom";

export type ModalSize =
  | "sm"
  | "md"
  | "lg"
  | "xl";

export interface ModalProps {
  open: boolean;

  title: ReactNode;

  description?: ReactNode;

  children: ReactNode;

  footer?: ReactNode;

  size?: ModalSize;

  /**
   * Invoked when the user requests dismissal.
   */
  onClose: () => void;

  /**
   * Prevent closing through Escape or backdrop interaction.
   *
   * Useful while a critical form mutation is actively being submitted.
   */
  closeDisabled?: boolean;

  /**
   * Controls whether clicking the backdrop closes the modal.
   */
  closeOnBackdrop?: boolean;

  /**
   * Controls whether Escape closes the modal.
   */
  closeOnEscape?: boolean;

  /**
   * Hides the normal close button.
   *
   * Only use this when another clear dismissal mechanism is present.
   */
  hideCloseButton?: boolean;

  className?: string;
}

export function Modal({
  open,
  title,
  description,
  children,
  footer,
  size = "md",
  onClose,
  closeDisabled = false,
  closeOnBackdrop = true,
  closeOnEscape = true,
  hideCloseButton = false,
  className,
}: ModalProps) {
  const generatedId =
    useId();

  const titleId =
    `modal-title-${generatedId}`;

  const descriptionId =
    description
      ? `modal-description-${generatedId}`
      : undefined;

  const dialogRef =
    useRef<HTMLDivElement | null>(
      null,
    );

  const previousActiveElementRef =
    useRef<HTMLElement | null>(
      null,
    );

  useEffect(() => {
    if (!open) {
      return;
    }

    previousActiveElementRef.current =
      document.activeElement instanceof
      HTMLElement
        ? document.activeElement
        : null;

    const dialog =
      dialogRef.current;

    const focusable =
      dialog
        ? getFocusableElements(
            dialog,
          )
        : [];

    (
      focusable[0] ??
      dialog
    )?.focus();

    const handleKeyDown = (
      event: KeyboardEvent,
    ) => {
      if (
        event.key === "Escape" &&
        closeOnEscape &&
        !closeDisabled
      ) {
        event.preventDefault();

        onClose();

        return;
      }

      if (
        event.key !== "Tab" ||
        !dialog
      ) {
        return;
      }

      trapFocus(
        event,
        dialog,
      );
    };

    document.addEventListener(
      "keydown",
      handleKeyDown,
    );

    const previousOverflow =
      document.body.style.overflow;

    document.body.style.overflow =
      "hidden";

    return () => {
      document.removeEventListener(
        "keydown",
        handleKeyDown,
      );

      document.body.style.overflow =
        previousOverflow;

      previousActiveElementRef.current
        ?.focus();
    };
  }, [
    open,
    closeDisabled,
    closeOnEscape,
    onClose,
  ]);

  if (
    !open ||
    typeof document === "undefined"
  ) {
    return null;
  }

  const classes = [
    "modal",
    `modal--${size}`,
    className ?? "",
  ]
    .filter(Boolean)
    .join(" ");

  const handleBackdropClick = (
    event: MouseEvent<HTMLDivElement>,
  ) => {
    if (
      event.target !==
      event.currentTarget
    ) {
      return;
    }

    if (
      !closeOnBackdrop ||
      closeDisabled
    ) {
      return;
    }

    onClose();
  };

  return createPortal(
    <div
      className="modal-backdrop"
      onMouseDown={
        handleBackdropClick
      }
    >
      <div
        ref={dialogRef}
        className={classes}
        role="dialog"
        aria-modal="true"
        aria-labelledby={titleId}
        aria-describedby={
          descriptionId
        }
        tabIndex={-1}
      >
        <header className="modal__header">
          <div className="modal__heading">
            <h2
              id={titleId}
              className="modal__title"
            >
              {title}
            </h2>

            {description ? (
              <div
                id={descriptionId}
                className="modal__description"
              >
                {description}
              </div>
            ) : null}
          </div>

          {!hideCloseButton ? (
            <button
              type="button"
              className="modal__close"
              onClick={onClose}
              disabled={closeDisabled}
              aria-label="Close dialog"
            >
              <span
                aria-hidden="true"
              >
                ×
              </span>
            </button>
          ) : null}
        </header>

        <div className="modal__body">
          {children}
        </div>

        {footer ? (
          <footer className="modal__footer">
            {footer}
          </footer>
        ) : null}
      </div>
    </div>,
    document.body,
  );
}

function getFocusableElements(
  root: HTMLElement,
): HTMLElement[] {
  const selector = [
    "a[href]",
    "button:not([disabled])",
    "input:not([disabled])",
    "select:not([disabled])",
    "textarea:not([disabled])",
    "[tabindex]:not([tabindex='-1'])",
  ].join(",");

  return Array.from(
    root.querySelectorAll<HTMLElement>(
      selector,
    ),
  ).filter(
    (element) =>
      !element.hasAttribute(
        "hidden",
      ) &&
      element.getAttribute(
        "aria-hidden",
      ) !== "true",
  );
}

function trapFocus(
  event: KeyboardEvent,
  dialog: HTMLElement,
): void {
  const focusable =
    getFocusableElements(
      dialog,
    );

  if (focusable.length === 0) {
    event.preventDefault();

    dialog.focus();

    return;
  }

  const first =
    focusable[0];

  const last =
    focusable[
      focusable.length - 1
    ];

  if (!first || !last) {
    return;
  }

  const active =
    document.activeElement;

  if (
    event.shiftKey &&
    (
      active === first ||
      !dialog.contains(active)
    )
  ) {
    event.preventDefault();

    last.focus();

    return;
  }

  if (
    !event.shiftKey &&
    active === last
  ) {
    event.preventDefault();

    first.focus();
  }
}
