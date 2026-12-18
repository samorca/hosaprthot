import {
  useCallback,
  useEffect,
  useMemo,
  useState,
} from "react";

import {
  EmptyState,
} from "@/components/common/EmptyState";

import {
  ErrorState,
} from "@/components/common/ErrorState";

import {
  LoadingState,
} from "@/components/common/LoadingState";

import {
  PageHeader,
} from "@/components/common/PageHeader";

import {
  Badge,
  StatusBadge,
} from "@/components/ui/Badge";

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
  roomsApi,
} from "@/features/rooms/api";

import {
  isRoomOutOfService,
  roomDisplayName,
  type Room,
} from "@/features/rooms/types";

import {
  useAsync,
} from "@/hooks/useAsync";

import {
  formatDate,
} from "@/lib/date";

import {
  getSelectedPropertyId,
} from "@/lib/storage";

const PAGE_SIZE = 20;

type RoomStatusFilter =
  | ""
  | "AVAILABLE"
  | "OCCUPIED"
  | "DIRTY"
  | "CLEANING"
  | "INSPECTING"
  | "OUT_OF_ORDER";

export function RoomsPage() {
  const [page, setPage] =
    useState(1);

  const [search, setSearch] =
    useState("");

  const [
    statusFilter,
    setStatusFilter,
  ] = useState<RoomStatusFilter>(
    "",
  );

  const [
    selectedPropertyId,
  ] = useState<string | null>(
    getSelectedPropertyId,
  );

  const loadRooms =
    useAsync<
      Awaited<
        ReturnType<
          typeof roomsApi.list
        >
      >,
      readonly [
        string,
        number,
        string,
        RoomStatusFilter,
      ]
    >(
      async (
        signal,
        propertyId,
        requestedPage,
        requestedSearch,
        requestedStatus,
      ) => {
        const query = {
          page:
            requestedPage,

          pageSize:
            PAGE_SIZE,

          search:
            requestedSearch ||
            undefined,

          status:
            requestedStatus ||
            undefined,
        };
        const [roomResult, roomTypes] = await Promise.all([
          roomsApi.list(propertyId, query, signal),
          roomsApi.listRoomTypes(propertyId, signal),
        ]);
        const typesByID = new Map(
          roomTypes.map((roomType) => [roomType.id, roomType]),
        );
        return {
          ...roomResult,
          rooms: roomResult.rooms.map((room) => {
            const roomType = room.room_type_id
              ? typesByID.get(room.room_type_id)
              : undefined;
            return {
              ...room,
              room_type: roomType?.name,
              capacity: roomType?.occupancy?.max_occupancy,
            };
          }),
        };
      },
      {
        keepPreviousData: true,
      },
    );

  const refresh =
    useCallback(() => {
      if (!selectedPropertyId) {
        return;
      }

      void loadRooms.execute(
        selectedPropertyId,
        page,
        search,
        statusFilter,
      );
    }, [
      loadRooms.execute,
      page,
      search,
      selectedPropertyId,
      statusFilter,
    ]);

  useEffect(() => {
    if (!selectedPropertyId) {
      return;
    }

    const timeout =
      window.setTimeout(
        () => {
          void loadRooms.execute(
            selectedPropertyId,
            page,
            search,
            statusFilter,
          );
        },
        search ? 250 : 0,
      );

    return () => {
      window.clearTimeout(
        timeout,
      );
    };
  }, [
    loadRooms.execute,
    page,
    search,
    selectedPropertyId,
    statusFilter,
  ]);

  const rooms =
    loadRooms.data
      ?.rooms ??
    [];

  const meta =
    loadRooms.data
      ?.meta;

  const totalItems =
    meta?.total_items ??
    rooms.length;

  const totalPages =
    Math.max(
      1,
      meta?.total_pages ??
        1,
    );

  const availableCount =
    useMemo(
      () =>
        rooms.filter(
          (room) =>
            room.status
              ?.trim()
              .toUpperCase() ===
            "AVAILABLE",
        ).length,
      [rooms],
    );

  const occupiedCount =
    useMemo(
      () =>
        rooms.filter(
          (room) =>
            room.status
              ?.trim()
              .toUpperCase() ===
            "OCCUPIED",
        ).length,
      [rooms],
    );

  const outOfServiceCount =
    useMemo(
      () =>
        rooms.filter(
          isRoomOutOfService,
        ).length,
      [rooms],
    );

  const hasFilters =
    search.trim() !== "" ||
    statusFilter !== "";

  if (!selectedPropertyId) {
    return (
      <div className="page rooms-page">
        <PageHeader
          title="Rooms"
          description="Manage room inventory and operational room state."
        />

        <EmptyState
          title="Select a property first"
          description="Choose a property from the Properties page before managing rooms."
          action={
            <Button
              variant="secondary"
              onClick={() => {
                window.location.assign(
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
    <div className="page rooms-page">
      <PageHeader
        title="Rooms"
        description="Manage physical room inventory and current operational room state."
        context={
          <Badge variant="neutral">
            {totalItems}{" "}
            {totalItems === 1
              ? "room"
              : "rooms"}
          </Badge>
        }
        actions={
          <Button
            type="button"
            disabled
            title="Room creation will be connected after the backend mutation route is verified."
          >
            Add room
          </Button>
        }
      />

      <section
        className="page-grid page-grid--4"
        aria-label="Room overview"
        style={{
          marginBottom: "1rem",
        }}
      >
        <RoomMetric
          label="Total rooms"
          value={totalItems}
        />

        <RoomMetric
          label="Available on page"
          value={availableCount}
          tone="success"
        />

        <RoomMetric
          label="Occupied on page"
          value={occupiedCount}
          tone="info"
        />

        <RoomMetric
          label="Out of service"
          value={outOfServiceCount}
          tone={
            outOfServiceCount > 0
              ? "danger"
              : "neutral"
          }
        />
      </section>

      <Card>
        <CardHeader
          title="Room inventory"
          description="Operational room status does not replace date-range availability checks."
          action={
            <Button
              variant="secondary"
              size="sm"
              onClick={refresh}
              loading={
                loadRooms.isLoading &&
                rooms.length > 0
              }
              loadingLabel="Refreshing…"
            >
              Refresh
            </Button>
          }
        />

        <CardBody>
          <div
            className="rooms-page__filters"
            style={{
              display: "grid",
              gridTemplateColumns:
                "minmax(14rem, 1fr) minmax(12rem, 16rem)",
              gap: "0.75rem",
              marginBottom:
                "1rem",
            }}
          >
            <Input
              type="search"
              label="Search"
              placeholder="Room number, name, or type"
              value={search}
              onChange={(
                event,
              ) => {
                setPage(1);

                setSearch(
                  event.target.value,
                );
              }}
            />

            <Select
              label="Status"
              value={statusFilter}
              onChange={(
                event,
              ) => {
                setPage(1);

                setStatusFilter(
                  event.target
                    .value as RoomStatusFilter,
                );
              }}
            >
              <option value="">
                All statuses
              </option>

              <option value="AVAILABLE">
                Available
              </option>

              <option value="OCCUPIED">
                Occupied
              </option>

              <option value="DIRTY">
                Dirty
              </option>

              <option value="CLEANING">
                Cleaning
              </option>

              <option value="INSPECTING">
                Inspecting
              </option>

              <option value="OUT_OF_ORDER">
                Out of order
              </option>
            </Select>
          </div>

          {loadRooms.isLoading &&
          rooms.length === 0 ? (
            <LoadingState
              message="Loading rooms…"
              description="Retrieving the current room inventory for this property."
            />
          ) : null}

          {loadRooms.isError ? (
            <ErrorState
              error={
                loadRooms.error
              }
              onRetry={
                loadRooms.retry
              }
            />
          ) : null}

          {loadRooms.isSuccess &&
          rooms.length === 0 ? (
            <EmptyState
              title={
                hasFilters
                  ? "No matching rooms"
                  : "No rooms available"
              }
              description={
                hasFilters
                  ? "No rooms match the current search and status filters."
                  : "This property does not currently have room inventory available through the API."
              }
              action={
                hasFilters ? (
                  <Button
                    variant="secondary"
                    onClick={() => {
                      setSearch("");
                      setStatusFilter(
                        "",
                      );
                      setPage(1);
                    }}
                  >
                    Clear filters
                  </Button>
                ) : undefined
              }
            />
          ) : null}

          {rooms.length > 0 ? (
            <>
              <RoomTable
                rooms={rooms}
              />

              <RoomPagination
                page={page}
                totalPages={
                  totalPages
                }
                totalItems={
                  totalItems
                }
                loading={
                  loadRooms.isLoading
                }
                onPrevious={() => {
                  setPage(
                    (current) =>
                      Math.max(
                        1,
                        current - 1,
                      ),
                  );
                }}
                onNext={() => {
                  setPage(
                    (current) =>
                      Math.min(
                        totalPages,
                        current + 1,
                      ),
                  );
                }}
              />
            </>
          ) : null}
        </CardBody>
      </Card>
    </div>
  );
}

interface RoomMetricProps {
  label: string;

  value: number;

  tone?:
    | "neutral"
    | "success"
    | "info"
    | "danger";
}

function RoomMetric({
  label,
  value,
  tone = "neutral",
}: RoomMetricProps) {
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
              metricColor(
                tone,
              ),
          }}
        >
          {value}
        </div>
      </CardBody>
    </Card>
  );
}

function metricColor(
  tone: RoomMetricProps["tone"],
): string {
  switch (tone) {
    case "success":
      return "var(--color-success-700)";

    case "info":
      return "var(--color-info-700)";

    case "danger":
      return "var(--color-danger-700)";

    default:
      return "var(--color-gray-950)";
  }
}

interface RoomTableProps {
  rooms: readonly Room[];
}

function RoomTable({
  rooms,
}: RoomTableProps) {
  return (
    <Table
      caption="Property rooms"
      hoverable
    >
      <TableHead>
        <TableRow>
          <TableHeaderCell>
            Room
          </TableHeaderCell>

          <TableHeaderCell>
            Type
          </TableHeaderCell>

          <TableHeaderCell>
            Floor
          </TableHeaderCell>

          <TableHeaderCell
            align="center"
          >
            Capacity
          </TableHeaderCell>

          <TableHeaderCell>
            Status
          </TableHeaderCell>

          <TableHeaderCell>
            Updated
          </TableHeaderCell>
        </TableRow>
      </TableHead>

      <TableBody>
        {rooms.map(
          (room) => (
            <TableRow
              key={room.id}
            >
              <TableCell>
                <div
                  style={{
                    color:
                      "var(--color-gray-900)",
                    fontWeight:
                      750,
                  }}
                >
                  {roomDisplayName(
                    room,
                  )}
                </div>

                {room.description ? (
                  <div
                    style={{
                      maxWidth:
                        "24rem",
                      marginTop:
                        "0.15rem",
                      overflow:
                        "hidden",
                      color:
                        "var(--text-muted)",
                      fontSize:
                        "0.68rem",
                      textOverflow:
                        "ellipsis",
                      whiteSpace:
                        "nowrap",
                    }}
                  >
                    {
                      room.description
                    }
                  </div>
                ) : null}
              </TableCell>

              <TableCell>
                {room.room_type ||
                  "—"}
              </TableCell>

              <TableCell
                noWrap
              >
                {room.floor ||
                  "—"}
              </TableCell>

              <TableCell
                align="center"
              >
                {room.capacity ??
                  "—"}
              </TableCell>

              <TableCell>
                <StatusBadge
                  status={
                    room.status
                  }
                />
              </TableCell>

              <TableCell
                noWrap
              >
                {formatDate(
                  room.updated_at,
                )}
              </TableCell>
            </TableRow>
          ),
        )}
      </TableBody>
    </Table>
  );
}

interface RoomPaginationProps {
  page: number;

  totalPages: number;

  totalItems: number;

  loading: boolean;

  onPrevious: () => void;

  onNext: () => void;
}

function RoomPagination({
  page,
  totalPages,
  totalItems,
  loading,
  onPrevious,
  onNext,
}: RoomPaginationProps) {
  return (
    <div
      className="rooms-page__pagination"
      style={{
        display: "flex",
        alignItems: "center",
        justifyContent:
          "space-between",
        flexWrap: "wrap",
        gap: "1rem",
        marginTop: "1rem",
      }}
    >
      <div
        style={{
          color:
            "var(--text-muted)",
          fontSize: "0.72rem",
        }}
      >
        Page {page} of{" "}
        {totalPages}
        {" · "}
        {totalItems} total
      </div>

      <div
        style={{
          display: "flex",
          gap: "0.5rem",
        }}
      >
        <Button
          variant="secondary"
          size="sm"
          disabled={
            loading ||
            page <= 1
          }
          onClick={onPrevious}
        >
          Previous
        </Button>

        <Button
          variant="secondary"
          size="sm"
          disabled={
            loading ||
            page >= totalPages
          }
          onClick={onNext}
        >
          Next
        </Button>
      </div>
    </div>
  );
}
