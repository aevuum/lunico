import clsx from "clsx";
import { useEffect, useRef, useState } from "react";
import { ApiError } from "../api/client";
import { createReservation } from "../api/reservations";
import { formatDateTime } from "../lib/format";
import {
  MAX_DAYS_AHEAD,
  MAX_GUESTS,
  MIN_GUESTS,
  addDays,
  availableSlots,
  restaurantToday,
  toRestaurantTimestamp,
} from "../lib/restaurant";
import Input from "./Input";
import MainButton from "./MainButton";
import Typography from "./Typography";

const fieldClass = "w-full rounded-2xl";
const selectClass =
  "w-full outline-none bg-[#111] p-4 text-[#B69A52] border-[#B69A52] border-1 rounded-2xl focus:border-[#E4C166] transition-colors";
const phonePattern = /^\+?[0-9\s\-()]{7,20}$/;

const emptyForm = () => ({
  guest_name: "",
  phone: "",
  date: restaurantToday(),
  time: "",
  guests_count: "2",
  comment: "",
});

function validate(form) {
  const errors = {};
  if (form.guest_name.trim().length < 2) {
    errors.guest_name = "Please enter your name";
  }
  if (!phonePattern.test(form.phone.trim())) {
    errors.phone = "Please enter a valid phone number";
  }
  if (!form.date || !form.time) {
    errors.reserved_at = "Please choose a date and time";
  }
  return errors;
}

const FieldError = ({ message }) =>
  message ? <p className="text-red-400 text-xs mt-1 ml-4 text-left">{message}</p> : null;

const ReservationModal = ({ open, onClose }) => {
  const [form, setForm] = useState(emptyForm);
  const [errors, setErrors] = useState({});
  const [submitting, setSubmitting] = useState(false);
  const [confirmed, setConfirmed] = useState(null);
  const nameRef = useRef(null);

  useEffect(() => {
    if (!open) {
      return undefined;
    }
    const onKeyDown = (event) => {
      if (event.key === "Escape") {
        onClose();
      }
    };
    const previousOverflow = document.body.style.overflow;
    document.body.style.overflow = "hidden";
    document.addEventListener("keydown", onKeyDown);
    nameRef.current?.focus();
    return () => {
      document.body.style.overflow = previousOverflow;
      document.removeEventListener("keydown", onKeyDown);
    };
  }, [open, onClose]);

  if (!open) {
    return null;
  }

  const today = restaurantToday();
  const slots = availableSlots(form.date);

  const update = (field) => (event) => {
    const value = event.target.value;
    setForm((prev) => {
      const next = { ...prev, [field]: value };
      if (field === "date" && !availableSlots(value).includes(prev.time)) {
        next.time = "";
      }
      return next;
    });
    setErrors((prev) => ({ ...prev, [field === "date" || field === "time" ? "reserved_at" : field]: undefined, form: undefined }));
  };

  const handleClose = () => {
    onClose();
    if (confirmed) {
      setConfirmed(null);
      setForm(emptyForm());
    }
  };

  const handleSubmit = async (event) => {
    event.preventDefault();
    const clientErrors = validate(form);
    if (Object.keys(clientErrors).length > 0) {
      setErrors(clientErrors);
      return;
    }

    setSubmitting(true);
    setErrors({});
    try {
      const reservation = await createReservation({
        guest_name: form.guest_name.trim(),
        phone: form.phone.trim(),
        reserved_at: toRestaurantTimestamp(form.date, form.time),
        guests_count: Number(form.guests_count),
        comment: form.comment.trim(),
      });
      setConfirmed(reservation);
    } catch (err) {
      if (err instanceof ApiError && Object.keys(err.fields).length > 0) {
        setErrors(err.fields);
      } else {
        setErrors({ form: err.message || "Something went wrong, please try again" });
      }
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <div className="fixed inset-0 z-[60] flex items-center justify-center p-4">
      <div className="absolute inset-0 bg-black/75 backdrop-blur-sm" onClick={handleClose} />
      <div
        role="dialog"
        aria-modal="true"
        aria-labelledby="reservation-title"
        className="relative w-full max-w-xl max-h-[calc(100vh-2rem)] overflow-y-auto bg-[#111] border border-[#BA935A]/40 rounded-3xl p-6 md:p-10 shadow-2xl text-center"
      >
        <button
          type="button"
          onClick={handleClose}
          className="absolute top-4 right-5 text-gray-400 hover:text-white text-3xl leading-none"
          aria-label="Close"
        >
          &times;
        </button>

        <p className="text-[#E4C166] text-sm uppercase tracking-[0.3em]">Lúnico</p>
        <div id="reservation-title">
          <Typography className="text-white text-4xl mt-2 mb-6">Book your table</Typography>
        </div>

        {confirmed ? (
          <div className="text-gray-200 space-y-4">
            <p className="text-lg">Thank you, {confirmed.guest_name}!</p>
            <p>
              We have received your request for{" "}
              <span className="text-[#E4C166]">{confirmed.guests_count} guests</span> on{" "}
              <span className="text-[#E4C166]">{formatDateTime(confirmed.reserved_at)}</span>.
            </p>
            <p className="text-gray-400 text-sm">Our team will call you shortly to confirm the reservation.</p>
            <div className="pt-4 flex justify-center">
              <MainButton onClick={handleClose}>Done</MainButton>
            </div>
          </div>
        ) : (
          <form onSubmit={handleSubmit} noValidate className="space-y-4 text-left">
            <div>
              <Input
                ref={nameRef}
                className={fieldClass}
                placeholder="Your name"
                autoComplete="name"
                value={form.guest_name}
                onChange={update("guest_name")}
                aria-invalid={Boolean(errors.guest_name)}
              />
              <FieldError message={errors.guest_name} />
            </div>
            <div>
              <Input
                className={fieldClass}
                type="tel"
                placeholder="Phone, e.g. +971 50 123 4567"
                autoComplete="tel"
                value={form.phone}
                onChange={update("phone")}
                aria-invalid={Boolean(errors.phone)}
              />
              <FieldError message={errors.phone} />
            </div>
            <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
              <label className="block">
                <span className="sr-only">Date</span>
                <input
                  type="date"
                  className={clsx(selectClass, "[color-scheme:dark]")}
                  min={today}
                  max={addDays(today, MAX_DAYS_AHEAD)}
                  value={form.date}
                  onChange={update("date")}
                />
              </label>
              <label className="block">
                <span className="sr-only">Time</span>
                <select className={selectClass} value={form.time} onChange={update("time")}>
                  <option value="" disabled>
                    {slots.length ? "Time" : "Fully booked"}
                  </option>
                  {slots.map((slot) => (
                    <option key={slot} value={slot}>
                      {slot}
                    </option>
                  ))}
                </select>
              </label>
              <label className="block">
                <span className="sr-only">Guests</span>
                <select className={selectClass} value={form.guests_count} onChange={update("guests_count")}>
                  {Array.from({ length: MAX_GUESTS - MIN_GUESTS + 1 }, (_, i) => i + MIN_GUESTS).map((n) => (
                    <option key={n} value={n}>
                      {n} {n === 1 ? "guest" : "guests"}
                    </option>
                  ))}
                </select>
              </label>
            </div>
            <FieldError message={errors.reserved_at || errors.guests_count} />
            <div>
              <Input
                as="textarea"
                rows={3}
                className={clsx(fieldClass, "resize-none")}
                placeholder="Comment (optional): occasion, seating preferences, allergies"
                maxLength={500}
                value={form.comment}
                onChange={update("comment")}
              />
              <FieldError message={errors.comment} />
            </div>

            <p className="text-gray-500 text-xs">
              Times are in Dubai time (GST). For groups larger than {MAX_GUESTS} guests please call us at +971 50 2776 503.
            </p>
            {errors.form && <p className="text-red-400 text-sm">{errors.form}</p>}

            <div className="flex justify-center pt-2">
              <MainButton type="submit" disabled={submitting}>
                {submitting ? "Sending..." : "Reserve"}
              </MainButton>
            </div>
          </form>
        )}
      </div>
    </div>
  );
};

export default ReservationModal;
