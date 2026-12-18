import { useEffect, useRef, useState, type FormEvent } from "react";
import { QRCodeSVG } from "qrcode.react";

import { PageHeader } from "@/components/common/PageHeader";
import { Button } from "@/components/ui/Button";
import { Card, CardBody, CardHeader } from "@/components/ui/Card";
import { diningApi, type MenuInput, type MenuItem } from "@/features/dining/api";
import { menuPriceInput, parseMenuPrice } from "@/features/dining/price";
import { getProperty } from "@/features/properties/api";
import type { Property } from "@/features/properties/types";
import { useProperty } from "@/hooks/useProperty";
import { formatMoney } from "@/lib/money";

import "./dining.css";

export function DiningAdminPage() {
  const { selectedProperty } = useProperty();
  if (!selectedProperty) {
    return <div className="page"><PageHeader title="Kitchen & Dining" /><p>Select a property to manage its menu.</p></div>;
  }
  return <DiningManager key={selectedProperty.id} propertyId={selectedProperty.id} />;
}

function DiningManager({ propertyId }: { propertyId: string }) {
  const [property, setProperty] = useState<Property | null>(null);
  const [items, setItems] = useState<MenuItem[]>([]);
  const [page, setPage] = useState(1);
  const [hasNext, setHasNext] = useState(false);
  const [version, setVersion] = useState(0);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const [listError, setListError] = useState("");
  const [notice, setNotice] = useState("");
  const [editing, setEditing] = useState<MenuItem | null>(null);
  const [name, setName] = useState("");
  const [category, setCategory] = useState("");
  const [description, setDescription] = useState("");
  const [allergens, setAllergens] = useState("");
  const [price, setPrice] = useState("");
  const [available, setAvailable] = useState(true);
  const [photo, setPhoto] = useState<File | null>(null);
  const fileInput = useRef<HTMLInputElement>(null);

  useEffect(() => {
    const controller = new AbortController();
    void getProperty(propertyId, controller.signal).then(setProperty).catch((caught: unknown) => {
      if (!controller.signal.aborted) setError(message(caught));
    });
    return () => controller.abort();
  }, [propertyId]);

  useEffect(() => {
    const controller = new AbortController();
    setLoading(true);
    setListError("");
    void diningApi.list(propertyId, page, controller.signal).then((result) => {
      setItems(result.items);
      setHasNext(result.hasNext);
    }).catch((caught: unknown) => {
      if (!controller.signal.aborted) setListError(message(caught));
    }).finally(() => {
      if (!controller.signal.aborted) setLoading(false);
    });
    return () => controller.abort();
  }, [propertyId, page, version]);

  function clearForm() {
    setEditing(null); setName(""); setCategory(""); setDescription(""); setAllergens("");
    setPrice(""); setAvailable(true); setPhoto(null);
    if (fileInput.current) fileInput.current.value = "";
  }

  function edit(item: MenuItem) {
    setEditing(item); setName(item.name); setCategory(item.category); setDescription(item.description);
    setAllergens(item.allergens); setPrice(menuPriceInput(item.price_minor, item.currency)); setAvailable(item.available);
    setPhoto(null); setError(""); setNotice("");
    if (fileInput.current) fileInput.current.value = "";
    document.getElementById("dining-item-form")?.scrollIntoView({ behavior: "smooth" });
  }

  async function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!property) return;
    setError(""); setNotice("");
    let input: MenuInput;
    try {
      input = {
        name: name.trim(), category: category.trim(), description: description.trim(), allergens: allergens.trim(),
        currency: editing?.currency ?? property.currency,
        price_minor: parseMenuPrice(price, editing?.currency ?? property.currency), available,
      };
      if (!input.name || !input.category) throw new Error("Enter a dish name and category.");
      if (photo && (!["image/jpeg", "image/png"].includes(photo.type) || photo.size > 5 * 1024 * 1024)) {
        throw new Error("Choose a JPEG or PNG photo up to 5 MiB.");
      }
    } catch (caught) {
      setError(message(caught));
      return;
    }
    setSaving(true);
    let saved: MenuItem;
    try {
      saved = editing
        ? await diningApi.update(propertyId, editing.id, input)
        : await diningApi.create(propertyId, input);
    } catch (caught) {
      setError(message(caught));
      setSaving(false);
      return;
    }
    setEditing(saved);
    if (photo) {
      try {
        saved = await diningApi.uploadPhoto(propertyId, saved.id, photo);
      } catch (caught) {
        setError(`Dish saved, but its photo was not uploaded: ${message(caught)} Try saving again.`);
        setVersion((value) => value + 1);
        setSaving(false);
        return;
      }
    }
    clearForm();
    setNotice(`${saved.name} saved.`);
    setPage(1);
    setVersion((value) => value + 1);
    setSaving(false);
  }

  async function archive(item: MenuItem) {
    if (!window.confirm(`Archive ${item.name}? It will no longer appear on the public menu.`)) return;
    setSaving(true); setError(""); setNotice("");
    try {
      await diningApi.archive(propertyId, item.id);
      if (editing?.id === item.id) clearForm();
      setNotice(`${item.name} archived.`);
      if (items.length === 1 && page > 1) setPage(page - 1);
      else setVersion((value) => value + 1);
    } catch (caught) {
      setError(message(caught));
    } finally {
      setSaving(false);
    }
  }

  const menuURL = property ? `${window.location.origin}/${encodeURIComponent(property.slug)}/menu` : "";
  const currency = editing?.currency ?? property?.currency;

  return (
    <div className="page dining-admin">
      <PageHeader title="Kitchen & Dining" description="Manage the dishes and prices guests see on this property's menu." />
      {error && <p className="form-error" role="alert">{error}</p>}
      {listError && <p className="form-error" role="alert">{listError}</p>}
      {notice && <p role="status">{notice}</p>}
      {property && menuURL && (
        <Card>
          <CardHeader title="Guest menu" description={property.public_visible ? "Share this link or QR code with guests." : "Publish this property before sharing its guest menu."} />
          <CardBody>
            <div className="dining-share">
              <QRCodeSVG value={menuURL} size={120} title="Guest menu QR code" />
              <div><a href={menuURL} target="_blank" rel="noreferrer">{menuURL}</a>
                <p>Print or share the QR code. Guests must be able to reach this website address.</p>
              </div>
            </div>
          </CardBody>
        </Card>
      )}
      <Card>
        <CardHeader title={editing ? "Edit dish" : "Add a dish"} description="Changes are published immediately. Enter allergen details only when verified." />
        <CardBody>
          <form id="dining-item-form" className="dining-form" onSubmit={(event) => void save(event)}>
            <label>Dish name<input required maxLength={120} value={name} onChange={(event) => setName(event.target.value)} disabled={saving} /></label>
            <label>Category<input required maxLength={80} value={category} onChange={(event) => setCategory(event.target.value)} disabled={saving} placeholder="Breakfast, mains, drinks…" /></label>
            <label>Price ({currency ?? "property currency"})<input required inputMode="decimal" maxLength={32} value={price} onChange={(event) => setPrice(event.target.value)} disabled={saving || !currency} placeholder="0.00" /></label>
            <label>Description<textarea maxLength={1000} value={description} onChange={(event) => setDescription(event.target.value)} disabled={saving} /></label>
            <label>Allergen information (optional)<textarea maxLength={500} value={allergens} onChange={(event) => setAllergens(event.target.value)} disabled={saving} /></label>
            <label>Dish photo (JPEG or PNG, up to 5 MiB)<input ref={fileInput} type="file" accept="image/jpeg,image/png" disabled={saving} onChange={(event) => setPhoto(event.target.files?.[0] ?? null)} /></label>
            <label className="dining-checkbox"><input type="checkbox" checked={available} disabled={saving} onChange={(event) => setAvailable(event.target.checked)} /> Currently available</label>
            <p>Photos and any embedded metadata are public. Availability is informational; online ordering is not enabled.</p>
            <div className="dining-actions">
              <Button type="submit" disabled={!property || saving} loading={saving}>Save dish</Button>
              {editing && <Button variant="secondary" disabled={saving} onClick={clearForm}>Cancel editing</Button>}
            </div>
          </form>
        </CardBody>
      </Card>
      <Card>
        <CardHeader title="Current menu" description="Unavailable dishes remain visible to guests as unavailable. Archive a dish to hide it." />
        <CardBody>
          {loading ? <p role="status">Loading menu…</p> : items.length ? (
            <div className="dining-list">{items.map((item) => (
              <article className="dining-manage-item" key={item.id}>
                {item.has_photo && <img src={diningApi.staffPhoto(propertyId, item)} alt="" />}
                <div><strong>{item.name}</strong><p>{item.category} · {formatMoney({ currency: item.currency, minor: item.price_minor })} · {item.available ? "Available" : "Unavailable"}</p></div>
                <div className="dining-actions"><Button variant="secondary" disabled={saving} onClick={() => edit(item)}>Edit</Button><Button variant="secondary" disabled={saving} onClick={() => void archive(item)}>Archive</Button></div>
              </article>
            ))}</div>
          ) : !listError ? <p>No dishes yet. Add one above.</p> : null}
          <div className="dining-pagination">
            <Button variant="secondary" disabled={loading || saving || page === 1} onClick={() => setPage(page - 1)}>Previous</Button>
            <span>Page {page}</span>
            <Button variant="secondary" disabled={loading || saving || !hasNext} onClick={() => setPage(page + 1)}>Next</Button>
          </div>
        </CardBody>
      </Card>
    </div>
  );
}

function message(error: unknown): string {
  return error instanceof Error ? error.message : "Unable to manage the menu.";
}
