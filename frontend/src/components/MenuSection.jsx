import { useEffect, useState } from "react";
import { fetchMenu } from "../api/menu";
import { formatPrice } from "../lib/format";
import SideButton from "./SideButton";
import Typography from "./Typography";

const MenuSection = () => {
  const [state, setState] = useState({ status: "loading", sections: [] });
  const [activeSlug, setActiveSlug] = useState(null);
  const [attempt, setAttempt] = useState(0);

  useEffect(() => {
    const controller = new AbortController();
    fetchMenu(controller.signal)
      .then((sections) => setState({ status: "ready", sections }))
      .catch((err) => {
        if (err.name !== "AbortError") {
          setState({ status: "error", sections: [] });
        }
      });
    return () => controller.abort();
  }, [attempt]);

  const retry = () => {
    setState({ status: "loading", sections: [] });
    setAttempt((n) => n + 1);
  };

  const active = state.sections.find((s) => s.category.slug === activeSlug) ?? state.sections[0];

  return (
    <div className="flex flex-col items-center justify-center h-full text-center px-4 py-16">
      <Typography className="text-white text-6xl mb-12">Menus</Typography>

      {state.status === "loading" && <p className="text-[#E4C166] animate-pulse">Loading menu...</p>}

      {state.status === "error" && (
        <div className="bg-black/70 rounded-3xl px-8 py-6 flex flex-col items-center gap-4">
          <p className="text-white">Our menu is temporarily unavailable.</p>
          <SideButton onClick={retry}>Try again</SideButton>
        </div>
      )}

      {state.status === "ready" && !active && (
        <p className="text-white bg-black/70 rounded-3xl px-8 py-6">Our menu is being updated, please check back soon.</p>
      )}

      {state.status === "ready" && active && (
        <>
          <div className="flex flex-wrap justify-center gap-4 mb-10" role="tablist">
            {state.sections.map((section) => (
              <SideButton
                key={section.category.id}
                role="tab"
                aria-selected={section === active}
                active={section === active}
                onClick={() => setActiveSlug(section.category.slug)}
              >
                {section.category.name}
              </SideButton>
            ))}
          </div>

          <div role="tabpanel" className="w-full max-w-4xl bg-black/75 backdrop-blur-sm rounded-3xl p-6 md:p-10 text-left">
            <ul className="grid gap-x-12 gap-y-6 md:grid-cols-2">
              {active.dishes.map((dish) => (
                <li key={dish.id} className="border-b border-[#BA935A]/30 pb-4">
                  <div className="flex items-baseline justify-between gap-4">
                    <h3 className="text-white text-lg font-semibold">{dish.name}</h3>
                    <span className="text-[#E4C166] font-semibold whitespace-nowrap">{formatPrice(dish.price)}</span>
                  </div>
                  {dish.description && <p className="text-gray-300 text-sm mt-2">{dish.description}</p>}
                </li>
              ))}
            </ul>
          </div>
        </>
      )}
    </div>
  );
};

export default MenuSection;
