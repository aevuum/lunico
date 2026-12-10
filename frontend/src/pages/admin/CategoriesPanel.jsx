import { useState } from "react";
import { createCategory, deleteCategory, updateCategory } from "../../api/menu";
import { Button, ErrorBanner, Field, Panel, inputClass } from "./ui";

const emptyForm = { slug: "", name: "", sort_order: "" };

const slugify = (value) =>
  value
    .toLowerCase()
    .normalize("NFD")
    .replace(/[̀-ͯ]/g, "")
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-+|-+$/g, "");

const bySortOrder = (a, b) => a.sort_order - b.sort_order || a.id - b.id;

export default function CategoriesPanel({ categories, dishCounts, onChange }) {
  const [form, setForm] = useState(emptyForm);
  const [editingId, setEditingId] = useState(null);
  const [slugTouched, setSlugTouched] = useState(false);
  const [errors, setErrors] = useState({});
  const [saving, setSaving] = useState(false);

  const reset = () => {
    setForm(emptyForm);
    setEditingId(null);
    setSlugTouched(false);
    setErrors({});
  };

  const startEdit = (category) => {
    setEditingId(category.id);
    setSlugTouched(true);
    setErrors({});
    setForm({ slug: category.slug, name: category.name, sort_order: String(category.sort_order) });
  };

  const updateName = (event) => {
    const name = event.target.value;
    setForm((prev) => ({ ...prev, name, slug: slugTouched ? prev.slug : slugify(name) }));
  };

  const updateField = (field) => (event) => {
    if (field === "slug") {
      setSlugTouched(true);
    }
    setForm((prev) => ({ ...prev, [field]: event.target.value }));
  };

  const save = async (event) => {
    event.preventDefault();
    setSaving(true);
    setErrors({});
    const payload = { slug: form.slug, name: form.name, sort_order: Number(form.sort_order) || 0 };
    try {
      const saved = editingId ? await updateCategory(editingId, payload) : await createCategory(payload);
      const next = editingId ? categories.map((c) => (c.id === saved.id ? saved : c)) : [...categories, saved];
      onChange([...next].sort(bySortOrder));
      reset();
    } catch (err) {
      setErrors(Object.keys(err.fields ?? {}).length ? err.fields : { form: err.message });
    } finally {
      setSaving(false);
    }
  };

  const remove = async (category) => {
    if (!window.confirm(`Delete the "${category.name}" category?`)) {
      return;
    }
    setErrors({});
    try {
      await deleteCategory(category.id);
      onChange(categories.filter((c) => c.id !== category.id));
      if (editingId === category.id) {
        reset();
      }
    } catch (err) {
      setErrors({ form: err.status === 409 ? `"${category.name}" still has dishes. Move or delete them first.` : err.message });
    }
  };

  return (
    <Panel title="Categories">
      <ErrorBanner message={errors.form} onDismiss={() => setErrors((prev) => ({ ...prev, form: undefined }))} />
      <ul className="mb-5 divide-y divide-white/5">
        {categories.map((category) => (
          <li key={category.id} className="flex items-center justify-between gap-2 py-2 text-sm">
            <div>
              <div className="text-white">{category.name}</div>
              <div className="text-xs text-gray-500">
                {category.slug} · {dishCounts[category.id] ?? 0} dishes
              </div>
            </div>
            <div className="flex gap-1">
              <Button variant="ghost" className="px-3 py-1 text-xs" onClick={() => startEdit(category)}>
                Edit
              </Button>
              <Button variant="danger" className="px-3 py-1 text-xs" onClick={() => remove(category)}>
                Delete
              </Button>
            </div>
          </li>
        ))}
      </ul>

      <form onSubmit={save} className="space-y-3 border-t border-[#BA935A]/20 pt-4">
        <p className="text-sm text-[#E4C166]">{editingId ? "Edit category" : "New category"}</p>
        <Field label="Name" error={errors.name}>
          <input className={inputClass} value={form.name} onChange={updateName} required />
        </Field>
        <Field label="Slug" error={errors.slug}>
          <input className={inputClass} value={form.slug} onChange={updateField("slug")} placeholder="e.g. tapas" required />
        </Field>
        <Field label="Sort order" error={errors.sort_order}>
          <input type="number" min="0" className={inputClass} value={form.sort_order} onChange={updateField("sort_order")} />
        </Field>
        <div className="flex gap-2">
          <Button type="submit" disabled={saving}>
            {editingId ? "Save" : "Add category"}
          </Button>
          {editingId && (
            <Button variant="ghost" onClick={reset}>
              Cancel
            </Button>
          )}
        </div>
      </form>
    </Panel>
  );
}
