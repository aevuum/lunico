import { useState } from "react";
import { Navigate, useLocation, useNavigate } from "react-router-dom";
import { login } from "../../api/auth";
import { getToken } from "../../api/client";
import LunicoLogo from "../../components/icons/Logo";
import Typography from "../../components/Typography";
import { Button, ErrorBanner, Field, inputClass } from "./ui";

export default function LoginPage() {
  const navigate = useNavigate();
  const location = useLocation();
  const [form, setForm] = useState({ username: "", password: "" });
  const [error, setError] = useState("");
  const [submitting, setSubmitting] = useState(false);

  if (getToken()) {
    return <Navigate to="/admin" replace />;
  }

  const update = (field) => (event) => setForm((prev) => ({ ...prev, [field]: event.target.value }));

  const handleSubmit = async (event) => {
    event.preventDefault();
    setSubmitting(true);
    setError("");
    try {
      await login(form.username, form.password);
      navigate(location.state?.from ?? "/admin", { replace: true });
    } catch (err) {
      setError(err.status === 401 ? "Invalid username or password" : err.message);
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <div className="min-h-screen bg-[#0b0b0b] flex items-center justify-center px-4">
      <form
        onSubmit={handleSubmit}
        className="w-full max-w-sm rounded-3xl border border-[#BA935A]/40 bg-[#111] p-8 shadow-2xl space-y-5"
      >
        <div className="flex flex-col items-center gap-2">
          <LunicoLogo width={140} height={70} />
          <Typography className="text-[#E4C166] text-3xl">Admin</Typography>
        </div>
        <ErrorBanner message={error} />
        <Field label="Username">
          <input className={inputClass} autoComplete="username" value={form.username} onChange={update("username")} required />
        </Field>
        <Field label="Password">
          <input
            className={inputClass}
            type="password"
            autoComplete="current-password"
            value={form.password}
            onChange={update("password")}
            required
          />
        </Field>
        <Button type="submit" className="w-full py-3" disabled={submitting}>
          {submitting ? "Signing in..." : "Sign in"}
        </Button>
      </form>
    </div>
  );
}
