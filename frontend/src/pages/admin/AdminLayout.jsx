import clsx from "clsx";
import { useEffect, useState } from "react";
import { Link, NavLink, Outlet, useNavigate } from "react-router-dom";
import { fetchMe, logout } from "../../api/auth";
import { UNAUTHORIZED_EVENT } from "../../api/client";
import LunicoLogo from "../../components/icons/Logo";
import { Button } from "./ui";

const navClass = ({ isActive }) =>
  clsx(
    "rounded-full px-4 py-2 text-sm transition-colors",
    isActive ? "bg-[#B69A52]/25 text-[#E4C166]" : "text-gray-300 hover:text-white"
  );

export default function AdminLayout() {
  const navigate = useNavigate();
  const [username, setUsername] = useState("");

  useEffect(() => {
    const controller = new AbortController();
    fetchMe(controller.signal)
      .then((me) => setUsername(me.username))
      .catch(() => {});
    const onUnauthorized = () => navigate("/admin/login", { replace: true });
    window.addEventListener(UNAUTHORIZED_EVENT, onUnauthorized);
    return () => {
      controller.abort();
      window.removeEventListener(UNAUTHORIZED_EVENT, onUnauthorized);
    };
  }, [navigate]);

  const handleLogout = () => {
    logout();
    navigate("/admin/login", { replace: true });
  };

  return (
    <div className="min-h-screen bg-[#0b0b0b] text-white [color-scheme:dark]">
      <header className="border-b border-[#BA935A]/30 bg-black/60">
        <div className="mx-auto flex max-w-6xl flex-wrap items-center justify-between gap-4 px-4 py-3">
          <Link to="/" className="flex items-center gap-3" title="Open website">
            <LunicoLogo width={90} height={45} />
            <span className="text-xs uppercase tracking-[0.3em] text-[#E4C166]">Admin</span>
          </Link>
          <nav className="flex gap-2">
            <NavLink to="/admin" end className={navClass}>
              Reservations
            </NavLink>
            <NavLink to="/admin/menu" className={navClass}>
              Menu
            </NavLink>
          </nav>
          <div className="flex items-center gap-3 text-sm text-gray-400">
            {username && <span>{username}</span>}
            <Button variant="ghost" onClick={handleLogout}>
              Log out
            </Button>
          </div>
        </div>
      </header>
      <main className="mx-auto max-w-6xl px-4 py-8">
        <Outlet />
      </main>
    </div>
  );
}
