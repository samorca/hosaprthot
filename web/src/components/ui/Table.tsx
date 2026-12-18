import {
  forwardRef,
  type HTMLAttributes,
  type ReactNode,
  type TableHTMLAttributes,
  type TdHTMLAttributes,
  type ThHTMLAttributes,
} from "react";

export interface TableProps
  extends TableHTMLAttributes<HTMLTableElement> {
  /**
   * Accessible table caption.
   *
   * The caption is visually hidden by default but remains available to
   * assistive technology.
   */
  caption?: string;

  /**
   * Enables a denser presentation for operational screens containing many
   * rows.
   */
  compact?: boolean;

  /**
   * Enables row hover styling.
   */
  hoverable?: boolean;

  /**
   * Keeps the table header visible inside a scrolling table container.
   */
  stickyHeader?: boolean;

  /**
   * Adds alternating row backgrounds.
   */
  striped?: boolean;

  containerClassName?: string;
}

export const Table =
  forwardRef<
    HTMLTableElement,
    TableProps
  >(function Table(
    {
      caption,
      compact = false,
      hoverable = true,
      stickyHeader = false,
      striped = false,
      containerClassName,
      className,
      children,
      ...rest
    },
    ref,
  ) {
    const containerClasses = [
      "table-container",

      stickyHeader
        ? "table-container--sticky-header"
        : "",

      containerClassName ?? "",
    ]
      .filter(Boolean)
      .join(" ");

    const tableClasses = [
      "table",

      compact
        ? "table--compact"
        : "",

      hoverable
        ? "table--hoverable"
        : "",

      striped
        ? "table--striped"
        : "",

      className ?? "",
    ]
      .filter(Boolean)
      .join(" ");

    return (
      <div className={containerClasses}>
        <table
          {...rest}
          ref={ref}
          className={tableClasses}
        >
          {caption ? (
            <caption className="sr-only">
              {caption}
            </caption>
          ) : null}

          {children}
        </table>
      </div>
    );
  });

export interface TableHeadProps
  extends HTMLAttributes<HTMLTableSectionElement> {}

export function TableHead({
  className,
  children,
  ...rest
}: TableHeadProps) {
  return (
    <thead
      {...rest}
      className={[
        "table__head",
        className ?? "",
      ]
        .filter(Boolean)
        .join(" ")}
    >
      {children}
    </thead>
  );
}

export interface TableBodyProps
  extends HTMLAttributes<HTMLTableSectionElement> {}

export function TableBody({
  className,
  children,
  ...rest
}: TableBodyProps) {
  return (
    <tbody
      {...rest}
      className={[
        "table__body",
        className ?? "",
      ]
        .filter(Boolean)
        .join(" ")}
    >
      {children}
    </tbody>
  );
}

export interface TableFooterProps
  extends HTMLAttributes<HTMLTableSectionElement> {}

export function TableFooter({
  className,
  children,
  ...rest
}: TableFooterProps) {
  return (
    <tfoot
      {...rest}
      className={[
        "table__footer",
        className ?? "",
      ]
        .filter(Boolean)
        .join(" ")}
    >
      {children}
    </tfoot>
  );
}

export interface TableRowProps
  extends HTMLAttributes<HTMLTableRowElement> {
  /**
   * Highlights the row as currently selected.
   */
  selected?: boolean;
}

export function TableRow({
  selected = false,
  className,
  children,
  ...rest
}: TableRowProps) {
  return (
    <tr
      {...rest}
      className={[
        "table__row",

        selected
          ? "table__row--selected"
          : "",

        className ?? "",
      ]
        .filter(Boolean)
        .join(" ")}
      aria-selected={
        selected
          ? true
          : undefined
      }
    >
      {children}
    </tr>
  );
}

export type TableCellAlign =
  | "left"
  | "center"
  | "right";

export interface TableHeaderCellProps
  extends ThHTMLAttributes<HTMLTableCellElement> {
  align?: TableCellAlign;

  /**
   * Visually indicate that this column contains row actions.
   */
  actions?: boolean;

  /**
   * Current sorting state when the owning feature implements sorting.
   */
  sort?: "ascending" | "descending" | "none";

  /**
   * Optional sort control.
   *
   * Table does not own sort state. Feature code decides what sorting means.
   */
  onSort?: () => void;

  sortLabel?: string;
}

export function TableHeaderCell({
  align = "left",
  actions = false,
  sort,
  onSort,
  sortLabel,
  className,
  children,
  scope = "col",
  ...rest
}: TableHeaderCellProps) {
  const classes = [
    "table__header-cell",
    `table__cell--${align}`,

    actions
      ? "table__cell--actions"
      : "",

    onSort
      ? "table__header-cell--sortable"
      : "",

    className ?? "",
  ]
    .filter(Boolean)
    .join(" ");

  return (
    <th
      {...rest}
      scope={scope}
      className={classes}
      aria-sort={
        sort === "none"
          ? "none"
          : sort
      }
    >
      {onSort ? (
        <button
          type="button"
          className="table__sort-button"
          onClick={onSort}
          aria-label={
            sortLabel ??
            undefined
          }
        >
          <span>
            {children}
          </span>

          <SortIndicator
            sort={sort}
          />
        </button>
      ) : (
        children
      )}
    </th>
  );
}

export interface TableCellProps
  extends TdHTMLAttributes<HTMLTableCellElement> {
  align?: TableCellAlign;

  actions?: boolean;

  /**
   * Prevent line wrapping for IDs, dates, amounts, and short status fields.
   */
  noWrap?: boolean;
}

export function TableCell({
  align = "left",
  actions = false,
  noWrap = false,
  className,
  children,
  ...rest
}: TableCellProps) {
  const classes = [
    "table__cell",
    `table__cell--${align}`,

    actions
      ? "table__cell--actions"
      : "",

    noWrap
      ? "table__cell--no-wrap"
      : "",

    className ?? "",
  ]
    .filter(Boolean)
    .join(" ");

  return (
    <td
      {...rest}
      className={classes}
    >
      {children}
    </td>
  );
}

export interface TableEmptyRowProps {
  colSpan: number;

  children: ReactNode;
}

/**
 * Provides a semantic empty row when the surrounding design calls for an
 * empty state within the table itself.
 *
 * Larger screens may instead render the shared EmptyState component outside
 * the table.
 */
export function TableEmptyRow({
  colSpan,
  children,
}: TableEmptyRowProps) {
  return (
    <TableRow>
      <TableCell
        colSpan={colSpan}
        className="table__empty-cell"
      >
        {children}
      </TableCell>
    </TableRow>
  );
}

interface SortIndicatorProps {
  sort:
    | "ascending"
    | "descending"
    | "none"
    | undefined;
}

function SortIndicator({
  sort,
}: SortIndicatorProps) {
  let indicator = "↕";

  if (sort === "ascending") {
    indicator = "↑";
  } else if (
    sort === "descending"
  ) {
    indicator = "↓";
  }

  return (
    <span
      className="table__sort-indicator"
      aria-hidden="true"
    >
      {indicator}
    </span>
  );
}
