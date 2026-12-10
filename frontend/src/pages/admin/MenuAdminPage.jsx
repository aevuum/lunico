import { useEffect, useMemo, useState } from "react";
import { createDish, deleteDish, fetchAdminDishes, fetchCategories, updateDish } from "../../api/menu";
import { formatPrice } from "../../lib/format";
import CategoriesPanel from "./CategoriesPanel";
import { Button, ErrorBanner, Field, Panel, inputClass } from "./ui";

const emptyDish = (categoryId) => ({
  id: null,
  category_id: categoryId ?? "",
  name: "",
  description: "",
  price: "",
  image_url: "",
  is_available: true,
  sort_order: "0",
});

const dishToForm = (dish) => ({ ...dish, price: String(dish.price / 100), sort_order: String(dish.sort_order) });

const dishToPayload = (dish) => ({
  category_id: Number(dish.category_id),
  name: dish.name,
  description: dish.description,
  price: dish.price,
  image_url: dish.image_url,
  is_available: dish.is_available,
  sort_order: Number(dish.sort_order) || 0,
});

export default function MenuAdminPage() {
  const [categories, setCategories] = useState([]);
  const [dishes, setDishes] = useState([]);
  const [filter, setFilter] = useState("");
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [form, setForm] = useState(null);
  const [formErrors, setFormErrors] = useState({});
  const [saving, setSaving] = useState(false);
  const [busyId, setBusyId] = useState(null);

  useEffect(() => {
    const controller = new AbortController();
    Promise.all([fetchCategories(controller.signal), fetchAdminDishes(undefined, controller.signal)])
      .then(([loadedCategories, loadedDishes]) => {
        setCategories(loadedCategories);
        setDishes(loadedDishes);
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
  }, []);

  const categoryNames = useMemo(() => Object.fromEntries(categories.map((c) => [c.id, c.name])), [categories]);
  const dishCounts = useMemo(
    () => dishes.reduce((acc, d) => ({ ...acc, [d.category_id]: (acc[d.category_id] ?? 0) + 1 }), {}),
    [dishes]
  );
  const visible = filter ? dishes.filter((d) => d.category_id === Number(filter)) : dishes;

  const replaceDish = (saved) => setDishes((prev) => prev.map((d) => (d.id === saved.id ? saved : d)));

  const updateForm = (field) => (event) => {
    const value = event.target.type === "checkbox" ? event.target.checked : event.target.value;
    setForm((prev) => ({ ...prev, [field]: value }));
  };

  const saveDish = async (event) => {
    event.preventDefault();
    const price = Number(form.price);
    if (form.price === "" || Number.isNaN(price) || price < 0) {
      setFormErrors({ price: "Enter a price in AED" });
      return;
    }
    setSaving(true);
    setFormErrors({});
    try {
      const payload = dishToPayload({ ...form, price: Math.round(price * 100) });
      const saved = form.id ? await updateDish(form.id, payload) : await createDish(payload);
      if (form.id) {
        replaceDish(saved);
      } else {
        setDishes((prev) => [...prev, saved]);
      }
      setForm(null);
    } catch (err) {
      setFormErrors(Object.keys(err.fields ?? {}).length ? err.fields : { form: err.message });
    } finally {
      setSaving(false);
    }
  };

  const toggleAvailability = async (dish) => {
    setBusyId(dish.id);
    setError("");
    try {
      replaceDish(await updateDish(dish.id, dishToPayload({ ...dish, is_available: !dish.is_available })));
    } catch (err) {
      setError(err.message);
    } finally {
      setBusyId(null);
    }
  };

  const removeDish = async (dish) => {
    if (!window.confirm(`Delete "${dish.name}"?`)) {
      return;
    }
    setBusyId(dish.id);
    setError("");
    try {
      await deleteDish(dish.id);
      setDishes((prev) => prev.filter((d) => d.id !== dish.id));
      if (form?.id === dish.id) {
        setForm(null);
      }
    } catch (err) {
      setError(err.message);
    } finally {
      setBusyId(null);
    }
  };

  const openCreate = () => {
    setFormErrors({});
    setForm(emptyDish(filter ? Number(filter) : categories[0]?.id));
  };

  const openEdit = (dish) => {
    setFormErrors({});
    setForm(dishToForm(dish));
  };

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-semibold">Menu</h1>
        <p className="text-sm text-gray-400">Changes are visible on the website immediately, the menu cache is reset automatically.</p>
      </div>

      <ErrorBanner message={error} onDismiss={() => setError("")} />

      <div className="grid gap-6 lg:grid-cols-[1fr_320px]">
        <div className="space-y-6">
          {form && (
            <Panel title={form.id ? `Edit "${form.name}"` : "New dish"}>
              <form onSubmit={saveDish} className="grid gap-4 sm:grid-cols-2">
                <ErrorBanner message={formErrors.form} />
                <Field label="Name" error={formErrors.name} className="sm:col-span-2">
                  <input className={inputClass} value={form.name} onChange={updateForm("name")} required />
                </Field>
                <Field label="Category" error={formErrors.category_id}>
                  <select className={inputClass} value={form.category_id} onChange={updateForm("category_id")} required>
                    <option value="" disabled>
                      Choose a category
                    </option>
                    {categories.map((c) => (
                      <option key={c.id} value={c.id}>
                        {c.name}
                      </option>
                    ))}
                  </select>
                </Field>
                <Field label="Price, AED" error={formErrors.price}>
                  <input
                    type="number"
                    min="0"
                    step="0.01"
                    className={inputClass}
                    value={form.price}
                    onChange={updateForm("price")}
                    required
                  />
                </Field>
                <Field label="Description" error={formErrors.description} className="sm:col-span-2">
                  <textarea rows={3} className={inputClass} value={form.description} onChange={updateForm("description")} />
                </Field>
                <Field label="Image URL" error={formErrors.image_url}>
                  <input className={inputClass} value={form.image_url} onChange={updateForm("image_url")} placeholder="https://..." />
                </Field>
                <Field label="Sort order" error={formErrors.sort_order}>
                  <input type="number" min="0" className={inputClass} value={form.sort_order} onChange={updateForm("sort_order")} />
                </Field>
                <label className="flex items-center gap-2 text-sm text-gray-300 sm:col-span-2">
                  <input type="checkbox" checked={form.is_available} onChange={updateForm("is_available")} className="accent-[#E4C166]" />
                  Available on the website
                </label>
                <div className="flex gap-2 sm:col-span-2">
                  <Button type="submit" disabled={saving}>
                    {saving ? "Saving..." : "Save dish"}
                  </Button>
                  <Button variant="ghost" onClick={() => setForm(null)}>
                    Cancel
                  </Button>
                </div>
              </form>
            </Panel>
          )}

          <Panel
            title="Dishes"
            actions={
              <>
                <select className={`${inputClass} w-auto`} value={filter} onChange={(e) => setFilter(e.target.value)}>
                  <option value="">All categories</option>
                  {categories.map((c) => (
                    <option key={c.id} value={c.id}>
                      {c.name}
                    </option>
                  ))}
                </select>
                <Button onClick={openCreate} disabled={categories.length === 0}>
                  Add dish
                </Button>
              </>
            }
          >
            {loading && <p className="text-sm text-gray-400 animate-pulse">Loading...</p>}
            {!loading && visible.length === 0 && <p className="text-sm text-gray-500">No dishes yet.</p>}
            <ul className="divide-y divide-white/5">
              {visible.map((dish) => (
                <li key={dish.id} className="flex flex-wrap items-center justify-between gap-3 py-3">
                  <div className="min-w-0 flex-1">
                    <div className="flex items-baseline gap-3">
                      <span className={dish.is_available ? "text-white" : "text-gray-500 line-through"}>{dish.name}</span>
                      <span className="text-sm text-[#E4C166]">{formatPrice(dish.price)}</span>
                    </div>
                    <div className="truncate text-xs text-gray-500">
                      {categoryNames[dish.category_id] ?? "Unknown category"}
                      {dish.description && ` · ${dish.description}`}
                    </div>
                  </div>
                  <div className="flex gap-2">
                    <Button
                      variant={dish.is_available ? "ghost" : "success"}
                      className="px-3 py-1 text-xs"
                      disabled={busyId === dish.id}
                      onClick={() => toggleAvailability(dish)}
                    >
                      {dish.is_available ? "Hide" : "Show"}
                    </Button>
                    <Button variant="ghost" className="px-3 py-1 text-xs" onClick={() => openEdit(dish)}>
                      Edit
                    </Button>
                    <Button variant="danger" className="px-3 py-1 text-xs" disabled={busyId === dish.id} onClick={() => removeDish(dish)}>
                      Delete
                    </Button>
                  </div>
                </li>
              ))}
            </ul>
          </Panel>
        </div>

        <CategoriesPanel categories={categories} dishCounts={dishCounts} onChange={setCategories} />
      </div>
    </div>
  );
}
