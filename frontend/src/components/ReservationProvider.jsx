import { useCallback, useMemo, useState } from "react";
import { ReservationContext } from "../context/reservation-context";
import ReservationModal from "./ReservationModal";

const ReservationProvider = ({ children }) => {
  const [open, setOpen] = useState(false);
  const openReservation = useCallback(() => setOpen(true), []);
  const closeReservation = useCallback(() => setOpen(false), []);
  const value = useMemo(() => ({ openReservation }), [openReservation]);

  return (
    <ReservationContext.Provider value={value}>
      {children}
      <ReservationModal open={open} onClose={closeReservation} />
    </ReservationContext.Provider>
  );
};

export default ReservationProvider;
