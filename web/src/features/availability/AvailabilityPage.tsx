import {
  useCallback,
  useEffect,
  useMemo,
  useState,
  type FormEvent,
} from "react";

import {
  useNavigate,
} from "react-router-dom";

import {
  EmptyState,
} from "@/components/common/EmptyState";

import {
  ErrorState,
} from "@/components/common/ErrorState";

import {
  PageHeader,
} from "@/components/common/PageHeader";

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
  Select,
} from "@/components/ui/Select";

import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeaderCell,
  TableRow,
} from "@/components/ui/Table";

import {
  availabilityApi,
} from "@/features/availability/api";

import {
  type AvailabilityCheckResult,
  type AvailabilityNight,
} from "@/features/availability/types";

import {
  roomsApi,
  type RoomTypeOption,
} from "@/features/rooms/api";

import {
  useAsync,
} from "@/hooks/useAsync";

import {
  getSelectedPropertyId,
} from "@/lib/storage";

interface SearchForm {
  arrival: string;

  departure: string;

  adults: string;

  children: string;

  roomType: string;
}

interface SearchErrors {
  arrival?: string;

  departure?: string;

  adults?: string;

  children?: string;

  roomType?: string;
}

export function AvailabilityPage() {
  const navigate =
    useNavigate();

  const [
    selectedPropertyId,
  ] = useState<string | null>(
    getSelectedPropertyId,
  );

  const [form, setForm] =
    useState<SearchForm>(
      createDefaultSearchForm,
    );

  const [errors, setErrors] =
    useState<SearchErrors>(
      {},
    );

  const roomTypes =
    useAsync<
      RoomTypeOption[],
      readonly [string]
    >(
      (signal, propertyId) =>
        roomsApi.listRoomTypes(
          propertyId,
          signal,
        ),
      {
        keepPreviousData: false,
      },
    );

  useEffect(() => {
    if (selectedPropertyId) {
      void roomTypes.execute(
        selectedPropertyId,
      );
    }
  }, [
    roomTypes.execute,
    selectedPropertyId,
  ]);

  const availability =
    useAsync<
      AvailabilityCheckResult,
      readonly [
        string,
        SearchForm,
      ]
    >(
      (
        signal,
        propertyId,
        searchForm,
      ) => {
        const searchInput =
          toAvailabilityInput(
            searchForm,
          );

        return availabilityApi.check(
          propertyId,
          searchInput,
          signal,
        );
      },
      {
        keepPreviousData: false,
      },
    );

  const selectedRoomType =
    useMemo(
      () =>
        roomTypes.data?.find(
          (roomType) =>
            roomType.id ===
            form.roomType,
        ),
      [form.roomType, roomTypes.data],
    );

  const updateField =
    useCallback(
      (
        field: keyof SearchForm,
        value: string,
      ) => {
        setForm(
          (current) => ({
            ...current,
            [field]: value,
          }),
        );

        setErrors(
          (current) => ({
            ...current,
            [field]:
              undefined,
          }),
        );
      },
      [],
    );

  const handleSubmit =
    async (
      event:
        FormEvent<HTMLFormElement>,
    ) => {
      event.preventDefault();

      if (!selectedPropertyId) {
        return;
      }

      const validation =
        validateSearchForm(
          form,
        );

      setErrors(
        validation,
      );

      if (
        Object.keys(
          validation,
        ).length > 0
      ) {
        return;
      }

      await availability.execute(
        selectedPropertyId,
        form,
      );
    };

  if (!selectedPropertyId) {
    return (
      <div className="page availability-page">
        <PageHeader
          title="Availability"
          description="Search bookable room inventory by stay period."
        />

        <EmptyState
          title="Select a property first"
          description="Choose the property whose inventory you want to search."
          action={
            <Button
              variant="secondary"
              onClick={() => {
                navigate(
                  "/properties",
                );
              }}
            >
              Go to properties
            </Button>
          }
        />
      </div>
    );
  }

  return (
    <div className="page availability-page">
      <PageHeader
        title="Availability"
        description="Check room-type inventory for a requested stay period. Final availability is revalidated when a reservation is created."
      />

      <Card>
        <CardHeader
          title="Search inventory"
          description="Choose a room type, stay dates, and expected occupancy."
        />

        <CardBody>
          <form
            onSubmit={
              handleSubmit
            }
          >
            <div
              className="availability-page__search-grid"
              style={{
                display: "grid",
                gridTemplateColumns:
                  "repeat(3, minmax(0, 1fr))",
                gap: "0.75rem",
              }}
            >
              <Input
                type="date"
                label="Arrival"
                required
                value={
                  form.arrival
                }
                error={
                  errors.arrival
                }
                onChange={(
                  event,
                ) => {
                  updateField(
                    "arrival",
                    event.target
                      .value,
                  );
                }}
              />

              <Input
                type="date"
                label="Departure"
                required
                value={
                  form.departure
                }
                error={
                  errors.departure
                }
                onChange={(
                  event,
                ) => {
                  updateField(
                    "departure",
                    event.target
                      .value,
                  );
                }}
              />

              <Select
                label="Room type"
                required
                value={
                  form.roomType
                }
                error={errors.roomType}
                disabled={
                  roomTypes.isLoading ||
                  (roomTypes.data?.length ?? 0) === 0
                }
                onChange={(
                  event,
                ) => {
                  updateField(
                    "roomType",
                    event.target
                      .value,
                  );
                }}
              >
                <option value="">
                  {roomTypes.isLoading
                    ? "Loading room types…"
                    : "Choose a room type"}
                </option>

                {roomTypes.data?.map(
                  (roomType) => (
                    <option
                      key={roomType.id}
                      value={roomType.id}
                    >
                      {roomType.name}
                    </option>
                  ),
                )}
              </Select>

              <Input
                type="number"
                label="Adults"
                min={1}
                step={1}
                required
                value={
                  form.adults
                }
                error={
                  errors.adults
                }
                onChange={(
                  event,
                ) => {
                  updateField(
                    "adults",
                    event.target
                      .value,
                  );
                }}
              />

              <Input
                type="number"
                label="Children"
                min={0}
                step={1}
                value={
                  form.children
                }
                error={
                  errors.children
                }
                onChange={(
                  event,
                ) => {
                  updateField(
                    "children",
                    event.target
                      .value,
                  );
                }}
              />

            </div>

            {roomTypes.isError ? (
              <ErrorState
                error={roomTypes.error}
                onRetry={roomTypes.retry}
              />
            ) : null}

            {roomTypes.isSuccess &&
            roomTypes.data?.length === 0 ? (
              <EmptyState
                title="No active room types"
                description="Create an active room type before checking availability."
                compact
              />
            ) : null}

            <div
              style={{
                display: "flex",
                justifyContent:
                  "flex-end",
                marginTop: "1rem",
              }}
            >
              <Button
                type="submit"
                loading={
                  availability.isLoading
                }
                disabled={
                  !selectedRoomType ||
                  roomTypes.isLoading
                }
                loadingLabel="Checking availability…"
              >
                Check availability
              </Button>
            </div>
          </form>
        </CardBody>
      </Card>

      {availability.isError ? (
        <div
          style={{
            marginTop: "1rem",
          }}
        >
          <ErrorState
            error={
              availability.error
            }
            onRetry={
              availability.retry
            }
          />
        </div>
      ) : null}

      {availability.isSuccess ? (
        <section
          style={{
            marginTop: "1rem",
          }}
        >
          <div
            className="page-grid page-grid--3"
            style={{
              marginBottom:
                "1rem",
            }}
          >
            <AvailabilityMetric
              label="Bookable?"
              value={
                availability.data?.available
                  ? "Yes"
                  : "No"
              }
              tone={
                availability.data?.available
                  ? "success"
                  : "warning"
              }
            />

            <AvailabilityMetric
              label="Minimum remaining inventory"
              value={
                availability.data
                  ?.minimum_remaining_inventory ?? 0
              }
              tone={
                availability.data?.available
                  ? "success"
                  : "warning"
              }
            />

            <AvailabilityMetric
              label="Room type"
              value={
                selectedRoomType?.name ?? "—"
              }
            />
          </div>

          <AvailabilityNightsTable
            result={availability.data}
          />
        </section>
      ) : null}

      {!availability.isSuccess &&
      !availability.isError ? (
        <section
          style={{
            marginTop: "1rem",
          }}
        >
          <EmptyState
            title="Search for a stay"
            description="Choose a room type, stay dates, and occupancy above to check current property availability."
            compact
          />
        </section>
      ) : null}
    </div>
  );
}

interface AvailabilityMetricProps {
  label: string;

  value: number | string;

  tone?:
    | "neutral"
    | "success"
    | "warning";
}

function AvailabilityMetric({
  label,
  value,
  tone = "neutral",
}: AvailabilityMetricProps) {
  return (
    <Card>
      <CardHeader
        title={label}
      />

      <CardBody>
        <div
          style={{
            fontSize:
              "1.75rem",
            fontWeight: 800,
            letterSpacing:
              "-0.025em",
            color:
              tone === "success"
                ? "var(--color-success-700)"
                : tone ===
                    "warning"
                  ? "var(--color-warning-800)"
                  : "var(--color-gray-950)",
          }}
        >
          {value}
        </div>
      </CardBody>
    </Card>
  );
}

function AvailabilityNightsTable({
  result,
}: {
  result: AvailabilityCheckResult | null;
}) {
  const nights =
    result?.nights ?? [];

  return (
    <Table
      caption="Nightly room-type inventory"
      hoverable
    >
      <TableHead>
        <TableRow>
          <TableHeaderCell>
            Night
          </TableHeaderCell>

          <TableHeaderCell
            align="right"
          >
            Baseline
          </TableHeaderCell>

          <TableHeaderCell
            align="right"
          >
            Sellable
          </TableHeaderCell>

          <TableHeaderCell
            align="right"
          >
            Reserved
          </TableHeaderCell>

          <TableHeaderCell
            align="right"
          >
            Remaining
          </TableHeaderCell>

          <TableHeaderCell>
            Restrictions
          </TableHeaderCell>
        </TableRow>
      </TableHead>

      <TableBody>
        {nights.map(
          (night) => (
            <TableRow
              key={night.date}
            >
              <TableCell>
                {night.date.slice(0, 10)}
              </TableCell>

              <TableCell
                align="right"
              >
                {night.baseline_inventory}
              </TableCell>

              <TableCell
                align="right"
              >
                {night.sellable_inventory}
              </TableCell>

              <TableCell
                align="right"
              >
                {night.consumed_inventory}
              </TableCell>

              <TableCell
                align="right"
              >
                {night.remaining_inventory}
              </TableCell>

              <TableCell>
                {nightRestrictions(night)}
              </TableCell>
            </TableRow>
          ),
        )}

        {nights.length === 0 ? (
          <TableRow>
            <TableCell colSpan={6}>
              No nightly inventory data was returned.
            </TableCell>
          </TableRow>
        ) : null}
      </TableBody>
    </Table>
  );
}

function nightRestrictions(
  night: AvailabilityNight,
): string {
  const restrictions: string[] = [];

  if (night.closed) {
    restrictions.push("Closed");
  }

  if (night.closed_to_arrival) {
    restrictions.push("Closed to arrival");
  }

  if (night.closed_to_departure) {
    restrictions.push("Closed to departure");
  }

  return restrictions.length > 0
    ? restrictions.join(", ")
    : "—";
}

function createDefaultSearchForm():
  SearchForm {
  const arrival =
    new Date();

  arrival.setHours(
    12,
    0,
    0,
    0,
  );

  const departure =
    new Date(arrival);

  departure.setDate(
    departure.getDate() + 1,
  );

  return {
    arrival:
      toDateInputValue(
        arrival,
      ),

    departure:
      toDateInputValue(
        departure,
      ),

    adults: "1",

    children: "0",

    roomType: "",
  };
}

function validateSearchForm(
  form: SearchForm,
): SearchErrors {
  const errors:
    SearchErrors = {};

  const arrival =
    parseDateInput(
      form.arrival,
    );

  const departure =
    parseDateInput(
      form.departure,
    );

  if (!arrival) {
    errors.arrival =
      "Arrival date is required.";
  }

  if (!departure) {
    errors.departure =
      "Departure date is required.";
  }

  if (
    arrival &&
    departure &&
    departure.getTime() <=
      arrival.getTime()
  ) {
    errors.departure =
      "Departure must be after arrival.";
  }

  const adults =
    Number(form.adults);

  if (
    !Number.isInteger(
      adults,
    ) ||
    adults < 1
  ) {
    errors.adults =
      "Adults must be at least 1.";
  }

  const children =
    Number(form.children);

  if (
    !Number.isInteger(
      children,
    ) ||
    children < 0
  ) {
    errors.children =
      "Children cannot be negative.";
  }

  if (!form.roomType.trim()) {
    errors.roomType =
      "Choose a room type.";
  }

  return errors;
}

function toAvailabilityInput(
  form: SearchForm,
) {
  if (!form.roomType.trim()) {
    throw new Error(
      "A room type is required.",
    );
  }

  return {
    room_type_id:
      form.roomType.trim(),

    check_in:
      form.arrival,

    check_out:
      form.departure,

    adults:
      Number(form.adults),

    children:
      Number(form.children),
  };
}

/**
 * Converts YYYY-MM-DD into a local-noon Date.
 *
 * Using noon avoids some edge cases around timezone/DST transitions at local
 * midnight. The backend remains authoritative for property-specific booking
 * day boundaries.
 */
function parseDateInput(
  value: string,
): Date | null {
  const match =
    /^(\d{4})-(\d{2})-(\d{2})$/.exec(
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

  const result =
    new Date(
      year,
      month - 1,
      day,
      12,
      0,
      0,
      0,
    );

  if (
    result.getFullYear() !==
      year ||
    result.getMonth() !==
      month - 1 ||
    result.getDate() !==
      day
  ) {
    return null;
  }

  return result;
}

function toDateInputValue(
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

  return `${year}-${month}-${day}`;
}
