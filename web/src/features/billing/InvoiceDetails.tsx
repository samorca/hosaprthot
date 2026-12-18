import {
  Badge,
  StatusBadge,
} from "@/components/ui/Badge";

import {
  Card,
  CardBody,
  CardHeader,
} from "@/components/ui/Card";

import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeaderCell,
  TableRow,
} from "@/components/ui/Table";

import {
  hasOutstandingBalance,
  invoiceDisplayNumber,
  invoiceGuestName,
  normalizeInvoiceStatus,
  type Invoice,
  type InvoiceLine,
} from "@/features/billing/types";

import {
  formatDate,
  formatDateTime,
} from "@/lib/date";

import {
  formatMoney,
} from "@/lib/money";

export interface InvoiceDetailsProps {
  invoice: Invoice;

  compact?: boolean;

  className?: string;
}

export function InvoiceDetails({
  invoice,
  compact = false,
  className,
}: InvoiceDetailsProps) {
  const classes = [
    "invoice-details",

    compact
      ? "invoice-details--compact"
      : "",

    className ?? "",
  ]
    .filter(Boolean)
    .join(" ");

  const outstanding =
    hasOutstandingBalance(
      invoice,
    );

  return (
    <div className={classes}>
      <section className="invoice-details__hero">
        <div className="invoice-details__identity">
          <div className="invoice-details__eyebrow">
            Invoice
          </div>

          <div className="invoice-details__number">
            {invoiceDisplayNumber(
              invoice,
            )}
          </div>

          <div className="invoice-details__badges">
            <StatusBadge
              status={
                invoice.status
              }
            />

            <Badge variant="neutral">
              {invoice.currency
                .trim()
                .toUpperCase()}
            </Badge>

            {outstanding ? (
              <Badge
                variant="warning"
                dot
              >
                Balance due
              </Badge>
            ) : null}
          </div>
        </div>

        <div className="invoice-details__hero-total">
          <span>
            Outstanding
          </span>

          <strong
            className={
              outstanding
                ? "invoice-details__hero-total--outstanding"
                : undefined
            }
          >
            {formatMoney(
              invoice.outstanding,
            )}
          </strong>
        </div>
      </section>

      <div className="invoice-details__grid">
        <Card>
          <CardHeader
            title="Billing identity"
            description="Guest and business records associated with this invoice."
          />

          <CardBody>
            <DetailRow
              label="Guest"
              value={
                invoiceGuestName(
                  invoice,
                )
              }
            />

          </CardBody>
        </Card>

        <Card>
          <CardHeader
            title="Dates"
            description="Invoice issue, due, and payment lifecycle dates."
          />

          <CardBody>
            <DetailRow
              label="Issued"
              value={
                invoice.issued_at
                  ? formatDate(
                      invoice.issued_at,
                    )
                  : "—"
              }
            />

            <DetailRow
              label="Due"
              value={
                invoice.due_at
                  ? formatDate(
                      invoice.due_at,
                    )
                  : "—"
              }
            />

            <DetailRow
              label="Paid"
              value={
                invoice.paid_at
                  ? formatDateTime(
                      invoice.paid_at,
                    )
                  : "—"
              }
            />

            <DetailRow
              label="Voided"
              value={
                invoice.voided_at
                  ? formatDateTime(
                      invoice.voided_at,
                    )
                  : "—"
              }
            />
          </CardBody>
        </Card>
      </div>

      <Card>
        <CardHeader
          title="Invoice lines"
          description="Charges and adjustments represented on the invoice."
        />

        <CardBody>
          {invoice.lines &&
          invoice.lines.length > 0 ? (
            <InvoiceLinesTable
              invoice={invoice}
              lines={
                invoice.lines
              }
            />
          ) : (
            <div className="invoice-details__empty-lines">
              No invoice-line detail was returned by the API.
            </div>
          )}
        </CardBody>
      </Card>

      <Card>
        <CardHeader
          title="Financial summary"
          description="Invoice obligations remain separate from provider payment collection and refund records."
        />

        <CardBody>
          <div className="invoice-details__financial-grid">
            <FinancialValue
              label="Subtotal"
              value={
                invoice.subtotal
              }
            />

            <FinancialValue
              label="Tax"
              value={
                invoice.tax
              }
            />

            <FinancialValue
              label="Fees"
              value={
                invoice.fees
              }
            />

            <FinancialValue
              label="Discounts"
              value={
                invoice.discounts
              }
            />

            <FinancialValue
              label="Invoice total"
              value={
                invoice.total
              }
              emphasized
            />

            <FinancialValue
              label="Paid against invoice"
              value={
                invoice.paid
              }
            />

            <FinancialValue
              label="Outstanding"
              value={
                invoice.outstanding
              }
              emphasized={
                outstanding
              }
              warning={
                outstanding
              }
            />
          </div>

          <div className="invoice-details__financial-note">
            <strong>
              Billing is not payment collection.
            </strong>

            <span>
              The amount applied to this invoice is a billing projection.
              Provider transactions, failed collections, refunds, and net cash
              activity remain part of the Payments domain.
            </span>
          </div>
        </CardBody>
      </Card>

      <Card variant="subtle">
        <CardHeader
          title="Lifecycle"
          description="Invoice lifecycle information reported by the backend."
        />

        <CardBody>
          <div className="invoice-details__lifecycle">
            <LifecycleValue
              label="Status"
              value={
                displayStatus(
                  invoice.status,
                )
              }
            />

            <LifecycleValue
              label="Created"
              value={
                invoice.created_at
                  ? formatDateTime(
                      invoice.created_at,
                    )
                  : "—"
              }
            />

            <LifecycleValue
              label="Last updated"
              value={
                invoice.updated_at
                  ? formatDateTime(
                      invoice.updated_at,
                    )
                  : "—"
              }
            />

            <LifecycleValue
              label="Currency"
              value={
                invoice.currency
                  .trim()
                  .toUpperCase()
              }
            />
          </div>
        </CardBody>
      </Card>

      <InvoiceStateHint
        invoice={invoice}
      />
    </div>
  );
}

function InvoiceLinesTable({
  invoice,
  lines,
}: {
  invoice: Invoice;

  lines:
    readonly InvoiceLine[];
}) {
  return (
    <Table
      caption="Invoice line items"
      hoverable
    >
      <TableHead>
        <TableRow>
          <TableHeaderCell>
            Description
          </TableHeaderCell>

          <TableHeaderCell>
            Type
          </TableHeaderCell>

          <TableHeaderCell
            align="right"
          >
            Quantity
          </TableHeaderCell>

          <TableHeaderCell
            align="right"
          >
            Unit price
          </TableHeaderCell>

          <TableHeaderCell
            align="right"
          >
            Amount
          </TableHeaderCell>
        </TableRow>
      </TableHead>

      <TableBody>
        {lines.map(
          (
            line,
            index,
          ) => (
            <TableRow
              key={
                line.id ??
                `${invoice.id}-${index}`
              }
            >
              <TableCell>
                <div className="invoice-details__line-description">
                  {
                    line.description
                  }
                </div>
              </TableCell>

              <TableCell>
                <Badge variant="neutral">
                  {displayEnum(
                    line.type,
                  )}
                </Badge>
              </TableCell>

              <TableCell
                align="right"
                noWrap
              >
                {line.quantity ??
                  "—"}
              </TableCell>

              <TableCell
                align="right"
                noWrap
              >
                {formatMoney(
                  line.unit_price,
                )}
              </TableCell>

              <TableCell
                align="right"
                noWrap
              >
                <strong>
                  {formatMoney(
                    line.amount,
                  )}
                </strong>
              </TableCell>
            </TableRow>
          ),
        )}
      </TableBody>
    </Table>
  );
}

function DetailRow({
  label,
  value,
  code = false,
}: {
  label: string;

  value:
    | string
    | null
    | undefined;

  code?: boolean;
}) {
  return (
    <div className="invoice-details__row">
      <span>
        {label}
      </span>

      {code ? (
        <code>
          {value || "—"}
        </code>
      ) : (
        <strong>
          {value || "—"}
        </strong>
      )}
    </div>
  );
}

function FinancialValue({
  label,
  value,
  emphasized = false,
  warning = false,
}: {
  label: string;

  value:
    | Invoice["total"]
    | undefined;

  emphasized?: boolean;

  warning?: boolean;
}) {
  return (
    <div
      className={[
        "invoice-details__financial-value",

        emphasized
          ? "invoice-details__financial-value--emphasized"
          : "",

        warning
          ? "invoice-details__financial-value--warning"
          : "",
      ]
        .filter(Boolean)
        .join(" ")}
    >
      <span>
        {label}
      </span>

      <strong>
        {formatMoney(value)}
      </strong>
    </div>
  );
}

function LifecycleValue({
  label,
  value,
}: {
  label: string;

  value: string;
}) {
  return (
    <div className="invoice-details__lifecycle-value">
      <span>
        {label}
      </span>

      <strong>
        {value}
      </strong>
    </div>
  );
}

function InvoiceStateHint({
  invoice,
}: {
  invoice: Invoice;
}) {
  const status =
    normalizeInvoiceStatus(
      invoice.status,
    );

  let message:
    string | null = null;

  switch (status) {
    case "DRAFT":
      message =
        "This invoice is still a draft. Issue/finalization should use the explicit billing lifecycle operation.";
      break;

    case "ISSUED":
      message =
        "This invoice has been issued and may still have an outstanding balance.";
      break;

    case "PARTIALLY_PAID":
      message =
        "Payments have been applied, but an outstanding invoice balance remains.";
      break;

    case "PAID":
      message =
        "The invoice is represented as paid. Provider payment and refund history remains available through Payments.";
      break;

    case "OVERDUE":
      message =
        "This invoice is overdue and still requires billing attention.";
      break;

    case "VOID":
      message =
        "This invoice has been voided. Voiding an invoice does not itself refund previously collected money.";
      break;
  }

  if (!message) {
    return null;
  }

  return (
    <div className="invoice-details__state-hint">
      {message}
    </div>
  );
}

function displayStatus(
  status: string,
): string {
  return displayEnum(
    normalizeInvoiceStatus(
      status,
    ),
  );
}

function displayEnum(
  value:
    | string
    | null
    | undefined,
): string {
  if (!value?.trim()) {
    return "—";
  }

  return value
    .trim()
    .replace(
      /[\s_-]+/g,
      " ",
    )
    .toLowerCase()
    .replace(
      /^./,
      (character) =>
        character.toUpperCase(),
    );
}
