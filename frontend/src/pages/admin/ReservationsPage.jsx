import { useEffect, useState } from "react";
import { fetchReservations, updateReservationStatus } from "../../api/reservations";
import { formatDateTime } from "../../lib/format";
import {
  RESERVATION_STATUSES,
  STATUS_TRANSITIONS,
  addDays,
  restaurantToday,
  toRestaurantTimestamp,
} from "../../lib/restaurant";
import { Button, ErrorBanner, Field, Panel, StatusBadge, inputClass } from "./ui";

const PAGE_SIZE = 20;

const actionLabels = {
  confirmed: { label: "Confirm", variant: "success" },
  completed: { label: "Complete", variant: "ghost" },
  cancelled: { label: "Cancel", variant: "danger" },
};

export default function ReservationsPage() {
  const [filters, setFilters] = useState({ status: "", from: restaurantToday(), to: "" });
  const [page, setPage] = useState(1);
  const [data, setData] = useState({ items: [], total: 0 });
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [updatingId, setUpdatingId] = useState(null);
  const [reloadKey, setReloadKey] = useState(0);

  useEffect(() => {
    const controller = new AbortController();
    fetchReservations(
      {
        status: filters.status,
        from: filters.from && toRestaurantTimestamp(filters.from),
        to: filters.to && toRestaurantTimestamp(addDays(filters.to, 1)),
        page,
        page_size: PAGE_SIZE,
      },
      controller.signal
    )
      .then((result) => {
        setData(result);
        setError("");
      })
      .catch((err) => {
        if (err.name !== "AbortError") {
          setError(err.message);
        }
      })
      .finally(() => {
        if (!controller.signal.aborted) {
          setLoading(false);
        }
      });
    return () => controller.abort();
  }, [filters, page, reloadKey]);

  const updateFilter = (key) => (event) => {
    setLoading(true);
    setFilters((prev) => ({ ...prev, [key]: event.target.value }));
    setPage(1);
  };

  const goToPage = (next) => {
    setLoading(true);
    setPage(next);
  };

  const reload = () => {
    setLoading(true);
    setReloadKey((n) => n + 1);
  };

  const changeStatus = async (reservation, status) => {
    if (status === "cancelled" && !window.confirm(`Cancel the reservation for ${reservation.guest_name}?`)) {
      return;
    }
    setUpdatingId(reservation.id);
    setError("");
    try {
      const updated = await updateReservationStatus(reservation.id, status);
      setData((prev) => ({ ...prev, items: prev.items.map((r) => (r.id === updated.id ? updated : r)) }));
    } catch (err) {
      setError(err.message);
    } finally {
      setUpdatingId(null);
    }
  };

  const totalPages = Math.max(1, Math.ceil(data.total / PAGE_SIZE));

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-end justify-between gap-4">
        <div>
          <h1 className="text-2xl font-semibold">Reservations</h1>
          <p className="text-sm text-gray-400">Times are shown in Dubai time (GST).</p>
        </div>
        <Button variant="ghost" onClick={reload} disabled={loading}>
          Refresh
        </Button>
      </div>

      <Panel>
        <div className="grid gap-4 sm:grid-cols-3">
          <Field label="Status">
            <select className={inputClass} value={filters.status} onChange={updateFilter("status")}>
              <option value="">All statuses</option>
              {RESERVATION_STATUSES.map((status) => (
                <option key={status} value={status} className="capitalize">
                  {status}
                </option>
              ))}
            </select>
          </Field>
          <Field label="From">
            <input type="date" className={inputClass} value={filters.from} onChange={updateFilter("from")} />
          </Field>
          <Field label="To (inclusive)">
            <input type="date" className={inputClass} value={filters.to} onChange={updateFilter("to")} />
          </Field>
        </div>
      </Panel>

      <ErrorBanner message={error} onDismiss={() => setError("")} />

      <Panel className="overflow-x-auto p-0">
        <table className="w-full min-w-[760px] text-sm">
          <thead className="border-b border-[#BA935A]/30 text-left text-gray-400">
            <tr>
              <th className="px-4 py-3 font-medium">When</th>
              <th className="px-4 py-3 font-medium">Guest</th>
              <th className="px-4 py-3 font-medium">Guests</th>
              <th className="px-4 py-3 font-medium">Comment</th>
              <th className="px-4 py-3 font-medium">Status</th>
              <th className="px-4 py-3 font-medium text-right">Actions</th>
            </tr>
          </thead>
          <tbody>
            {!loading && data.items.length === 0 && (
              <tr>
                <td colSpan={6} className="px-4 py-10 text-center text-gray-500">
                  No reservations match the filters.
                </td>
              </tr>
            )}
            {data.items.map((r) => (
              <tr key={r.id} className="border-b border-white/5 align-top last:border-0">
                <td className="whitespace-nowrap px-4 py-3">{formatDateTime(r.reserved_at)}</td>
                <td className="px-4 py-3">
                  <div className="text-white">{r.guest_name}</div>
                  <a href={`tel:${r.phone}`} className="text-[#E4C166] hover:underline">
                    {r.phone}
                  </a>
                </td>
                <td className="px-4 py-3">{r.guests_count}</td>
                <td className="max-w-xs px-4 py-3 text-gray-300">{r.comment || <span className="text-gray-600">-</span>}</td>
                <td className="px-4 py-3">
                  <StatusBadge status={r.status} />
                </td>
                <td className="px-4 py-3">
                  <div className="flex justify-end gap-2">
                    {STATUS_TRANSITIONS[r.status].map((next) => (
                      <Button
                        key={next}
                        variant={actionLabels[next].variant}
                        className="px-3 py-1 text-xs"
                        disabled={updatingId === r.id}
                        onClick={() => changeStatus(r, next)}
                      >
                        {actionLabels[next].label}
                      </Button>
                    ))}
                  </div>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
        {loading && <p className="px-4 py-3 text-sm text-gray-400 animate-pulse">Loading...</p>}
      </Panel>

      <div className="flex items-center justify-between text-sm text-gray-400">
        <span>
          {data.total} reservation{data.total === 1 ? "" : "s"}
        </span>
        <div className="flex items-center gap-3">
          <Button variant="ghost" disabled={page <= 1 || loading} onClick={() => goToPage(page - 1)}>
            Previous
          </Button>
          <span>
            Page {page} of {totalPages}
          </span>
          <Button variant="ghost" disabled={page >= totalPages || loading} onClick={() => goToPage(page + 1)}>
            Next
          </Button>
        </div>
      </div>
    </div>
  );
}
