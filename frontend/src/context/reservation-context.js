import { createContext, useContext } from "react";

export const ReservationContext = createContext({ openReservation: () => {} });

export function useReservation() {
  return useContext(ReservationContext);
}
