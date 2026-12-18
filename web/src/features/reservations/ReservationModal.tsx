import {
  useState,
} from "react";

import {
  Modal,
} from "@/components/ui/Modal";

import {
  ReservationForm,
} from "@/features/reservations/ReservationForm";

import type {
  Reservation,
} from "@/features/reservations/types";

import type {
  Guest,
} from "@/features/guests/types";

import type {
  Room,
} from "@/features/rooms/types";

export interface ReservationModalProps {
  open: boolean;

  onClose: () => void;

  /**
   * Receives the authoritative reservation returned by the backend.
   *
   * The owning page can use this callback to refresh or update its reservation
   * directory.
   */
  onCreated?: (
    reservation:
      Reservation,
  ) => void;

  /**
   * Optional values supplied when the booking workflow starts from another
   * feature, such as Availability.
   */
  initialGuest?: Guest | null;

  initialRoom?: Room | null;

  initialArrival?: string;

  initialDeparture?: string;
}

export function ReservationModal({
  open,
  onClose,
  onCreated,
  initialGuest = null,
  initialRoom = null,
  initialArrival,
  initialDeparture,
}: ReservationModalProps) {
  const [
    formInstance,
    setFormInstance,
  ] = useState(0);

  const handleClose = () => {
    onClose();

    /**
     * Reset the form the next time the modal is opened.
     *
     * ReservationForm owns substantial local state including guest/room
     * selection and an availability snapshot. Remounting prevents an abandoned
     * booking from unexpectedly reappearing later.
     */
    setFormInstance(
      (current) =>
        current + 1,
    );
  };

  const handleCreated = (
    reservation:
      Reservation,
  ) => {
    onCreated?.(
      reservation,
    );

    onClose();

    setFormInstance(
      (current) =>
        current + 1,
    );
  };

  return (
    <Modal
      open={open}
      title="New reservation"
      description="Create a property reservation after selecting the guest, room, stay period, and confirming current availability."
      size="xl"
      onClose={
        handleClose
      }
    >
      <ReservationForm
        key={formInstance}
        initialGuest={
          initialGuest
        }
        initialRoom={
          initialRoom
        }
        initialArrival={
          initialArrival
        }
        initialDeparture={
          initialDeparture
        }
        onSaved={
          handleCreated
        }
        onCancel={
          handleClose
        }
      />
    </Modal>
  );
}
