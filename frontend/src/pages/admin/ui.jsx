import clsx from "clsx";

export const inputClass =
  "w-full rounded-lg bg-black/60 border border-[#B69A52]/50 px-3 py-2 text-white placeholder:text-gray-500 focus:outline-none focus:border-[#E4C166] [color-scheme:dark]";

const buttonVariants = {
  primary: "bg-gradient-to-r from-[#B0854B] via-[#EADDA7] to-[#B0854B] text-black font-semibold",
  ghost: "border border-[#B69A52]/60 text-[#E4C166] hover:bg-[#B69A52]/15",
  danger: "border border-red-500/60 text-red-300 hover:bg-red-500/15",
  success: "border border-emerald-500/60 text-emerald-300 hover:bg-emerald-500/15",
};

export function Button({ variant = "primary", className, type = "button", ...props }) {
  return (
    <button
      type={type}
      className={clsx(
        "rounded-full px-4 py-2 text-sm transition-colors disabled:opacity-50 disabled:cursor-not-allowed",
        buttonVariants[variant],
        className
      )}
      {...props}
    />
  );
}

export function Field({ label, error, className, children }) {
  return (
    <label className={clsx("block text-sm", className)}>
      <span className="block text-gray-400 mb-1">{label}</span>
      {children}
      {error && <span className="block text-red-400 text-xs mt-1">{error}</span>}
    </label>
  );
}

const statusStyles = {
  pending: "bg-amber-500/15 text-amber-300 border-amber-500/40",
  confirmed: "bg-emerald-500/15 text-emerald-300 border-emerald-500/40",
  cancelled: "bg-red-500/10 text-red-300 border-red-500/30",
  completed: "bg-sky-500/15 text-sky-300 border-sky-500/40",
};

export function StatusBadge({ status }) {
  return (
    <span className={clsx("inline-block rounded-full border px-3 py-0.5 text-xs capitalize", statusStyles[status])}>
      {status}
    </span>
  );
}

export function ErrorBanner({ message, onDismiss }) {
  if (!message) {
    return null;
  }
  return (
    <div className="mb-4 flex items-start justify-between gap-4 rounded-lg border border-red-500/40 bg-red-500/10 px-4 py-3 text-sm text-red-200">
      <span>{message}</span>
      {onDismiss && (
        <button type="button" onClick={onDismiss} className="text-red-300 hover:text-white" aria-label="Dismiss">
          &times;
        </button>
      )}
    </div>
  );
}

export function Panel({ title, actions, children, className }) {
  return (
    <section className={clsx("rounded-2xl border border-[#BA935A]/30 bg-[#111] p-5", className)}>
      {(title || actions) && (
        <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
          {title && <h2 className="text-lg font-semibold text-white">{title}</h2>}
          {actions && <div className="flex flex-wrap gap-2">{actions}</div>}
        </div>
      )}
      {children}
    </section>
  );
}
