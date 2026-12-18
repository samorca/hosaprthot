import { useEffect, useState } from "react";
import { Link, useLocation, useParams } from "react-router-dom";
import { appConfig } from "@/app/config";
import { diningApi, type MenuItem } from "@/features/dining/api";
import { getPublicProperty, type PublicProperty } from "@/features/public/api";
import { resolvePropertySlug } from "@/features/public/routing";
import { formatMoney } from "@/lib/money";
import "./dining.css";

export function PublicMenuPage() {
  const params = useParams<{ propertySlug?: string }>();
  const location = useLocation();
  const slug = resolvePropertySlug(params.propertySlug, new URLSearchParams(location.search));
  const showcase = appConfig.isDevelopment && slug === "gold-crown-demo-showcase";
  const [property, setProperty] = useState<PublicProperty | null>(null);
  const [items, setItems] = useState<MenuItem[]>([]);
  const [page, setPage] = useState(1);
  const [hasNext, setHasNext] = useState(false);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => { setPage(1); setProperty(null); setItems([]); }, [slug]);
  useEffect(() => {
    if (!slug) return;
    const controller = new AbortController();
    setLoading(true); setError(""); setItems([]);
    void Promise.all([
      getPublicProperty(slug, controller.signal),
      diningApi.publicList(slug, page, controller.signal),
    ]).then(([nextProperty, menu]) => {
      setProperty(nextProperty); setItems(menu.items); setHasNext(menu.hasNext);
    }).catch((caught: unknown) => {
      if (!controller.signal.aborted) setError(caught instanceof Error ? caught.message : "Unable to load the menu.");
    }).finally(() => {
      if (!controller.signal.aborted) setLoading(false);
    });
    return () => controller.abort();
  }, [slug, page]);

  return (
    <section className="public-section dining-public">
      <div className="public-container">
        <div className="public-section__eyebrow">Kitchen & Dining</div>
        <h1 className="public-section__title">{property ? `${property.name} menu` : "Our menu"}</h1>
        {!slug ? <p>Select a <Link to="/">hotel location</Link> to view its menu.</p> : null}
        {showcase && <p role="note">Demo property: these dishes and prices are fictional examples.</p>}
        <p>For allergies and dietary requirements, please check with the hotel before ordering.</p>
        {loading && <p role="status">Loading menu…</p>}
        {error && <p role="alert">{error}</p>}
        {!loading && !error && slug && items.length === 0 && <p>No dishes are currently listed. Please contact the hotel for its menu.</p>}
        {!loading && !error && slug && items.length > 0 && (
          <div className="dining-public-grid">
            {items.map((item) => (
              <article className="dining-public-item" key={item.id}>
                {item.has_photo ? <img src={diningApi.publicPhoto(slug, item)} alt={item.name} loading="lazy" /> :
                  showcase && <img src="/images/hospitality-dining.jpg" alt="Illustrative dining setting" loading="lazy" />}
                <div className="dining-public-item__body">
                  <span className="dining-category">{item.category}</span>
                  <h2>{item.name}</h2>
                  {item.description && <p>{item.description}</p>}
                  {item.allergens && <p><strong>Allergens:</strong> {item.allergens}</p>}
                  <div className="dining-public-item__footer">
                    <strong>{formatMoney({ currency: item.currency, minor: item.price_minor })}</strong>
                    <span>{item.available ? "Available" : "Currently unavailable"}</span>
                  </div>
                </div>
              </article>
            ))}
          </div>
        )}
        {slug && !error && (page > 1 || hasNext) && (
          <div className="dining-pagination">
            <button type="button" disabled={loading || page === 1} onClick={() => setPage(page - 1)}>Previous</button>
            <span>Page {page}</span>
            <button type="button" disabled={loading || !hasNext} onClick={() => setPage(page + 1)}>Next</button>
          </div>
        )}
      </div>
    </section>
  );
}
