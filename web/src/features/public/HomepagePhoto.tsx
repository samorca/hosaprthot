import { useCallback, useEffect, useRef, useState } from "react";

import { appConfig } from "@/app/config";
import { websiteImagesApi, websiteImageUrl, type WebsiteImage, type WebsiteImageSection } from "@/features/websiteimages/api";

const MAX_PUBLIC_GALLERY_IMAGES = 20;

export function accommodationPhotoFallback(roomType: string) {
  return /apartment/i.test(roomType)
    ? { src: "/images/illustrative-apartment.jpg", alt: "Illustrative apartment living area" }
    : { src: "/images/illustrative-bedroom.jpg", alt: "Illustrative hotel bedroom" };
}

interface HomepagePhotoProps {
  section: WebsiteImageSection;
  fallback: string;
  fallbackAlt: string;
  label: string;
  hero?: boolean;
}

export function HomepagePhoto({ section, fallback, fallbackAlt, label, hero = false }: HomepagePhotoProps) {
  const [images, setImages] = useState<WebsiteImage[]>([]);
  const [page, setPage] = useState(1);
  const [hasNext, setHasNext] = useState(false);
  const [index, setIndex] = useState(0);
  const [error, setError] = useState("");
  const [failedImage, setFailedImage] = useState("");
  const [paused, setPaused] = useState(false);
  const [interacting, setInteracting] = useState(false);
  const [reducedMotion, setReducedMotion] = useState(true);
  const controller = useRef<AbortController | null>(null);
  const loadingMore = useRef(false);
  const slug = appConfig.publicOrganizationSlug;

  useEffect(() => {
    const request = new AbortController();
    controller.current = request;
    setImages([]);
    setIndex(0);
    setPage(1);
    setHasNext(false);
    setError("");
    if (slug) {
      void websiteImagesApi.publicList(slug, section, 1, request.signal)
        .then((result) => {
          if (request.signal.aborted) return;
          setImages(result.data.slice(0, MAX_PUBLIC_GALLERY_IMAGES));
          setHasNext(
            result.meta.has_next &&
              result.data.length < MAX_PUBLIC_GALLERY_IMAGES,
          );
        })
        .catch((caught: unknown) => {
          if (!request.signal.aborted) {
            console.error("Could not load homepage photos", caught);
            setError("Photos are temporarily unavailable.");
          }
        });
    }
    return () => { request.abort(); };
  }, [slug, section]);

  useEffect(() => {
    const preference = window.matchMedia("(prefers-reduced-motion: reduce)");
    const update = () => setReducedMotion(preference.matches);
    update();
    preference.addEventListener("change", update);
    return () => preference.removeEventListener("change", update);
  }, []);

  const next = useCallback(async () => {
    if (loadingMore.current || !images.length) return;
    if (index + 1 < images.length) {
      setIndex(index + 1);
      return;
    }
    if (!hasNext || images.length >= MAX_PUBLIC_GALLERY_IMAGES) {
      setIndex(0);
      return;
    }
    loadingMore.current = true;
    try {
      const result = await websiteImagesApi.publicList(slug, section, page + 1, controller.current?.signal);
      if (controller.current?.signal.aborted) return;
      const remaining =
        MAX_PUBLIC_GALLERY_IMAGES - images.length;
      const nextImages =
        result.data.slice(0, remaining);
      if (nextImages.length) {
        setImages((current) => [...current, ...nextImages]);
        setIndex(images.length);
      } else {
        setIndex(0);
      }
      setPage(page + 1);
      setHasNext(
        result.meta.has_next &&
          images.length + nextImages.length <
            MAX_PUBLIC_GALLERY_IMAGES,
      );
      setError("");
    } catch (caught) {
      if (!controller.current?.signal.aborted) {
        console.error("Could not load more homepage photos", caught);
        setError("More photos are temporarily unavailable.");
      }
    } finally {
      loadingMore.current = false;
    }
  }, [hasNext, images.length, index, page, section, slug]);

  const canNavigate = images.length > 1 || hasNext;
  useEffect(() => {
    if (!hero || paused || interacting || reducedMotion || !canNavigate) return;
    const timer = window.setTimeout(() => { void next(); }, 6000);
    return () => window.clearTimeout(timer);
  }, [canNavigate, hero, interacting, next, paused, reducedMotion]);

  const selected = images[index];
  const showFallback = !selected || selected.id === failedImage;
  return (
    <div
      className={`guest-photo${hero ? " guest-photo--hero" : ""}`}
      role="region"
      aria-roledescription="carousel"
      aria-label={label}
      onMouseEnter={() => setInteracting(true)}
      onMouseLeave={() => setInteracting(false)}
      onFocus={() => setInteracting(true)}
      onBlur={(event) => {
        if (!event.currentTarget.contains(event.relatedTarget)) setInteracting(false);
      }}
    >
      <img
        src={selected && !showFallback ? websiteImageUrl(slug, selected.id) : fallback}
        alt={showFallback ? fallbackAlt : selected.alt_text}
        onError={() => {
          if (selected && !showFallback) {
            setFailedImage(selected.id);
            setError("This photo is temporarily unavailable.");
          }
        }}
      />
      {showFallback && <span className="guest-photo__illustrative">Illustrative photo</span>}
      {error && <span className="guest-photo__error" role="status">{error}</span>}
      {canNavigate && (
        <div className="guest-photo__controls">
          <button type="button" aria-label={`Previous ${label.toLowerCase()} photo`} disabled={index === 0 && hasNext} onClick={() => setIndex(index > 0 ? index - 1 : images.length - 1)}>‹</button>
          <span aria-live={hero && !paused && !reducedMotion ? "off" : "polite"}>{index + 1}{hasNext ? "+" : ` / ${images.length}`}</span>
          <button type="button" aria-label={`Next ${label.toLowerCase()} photo`} onClick={() => void next()}>›</button>
          {hero && !reducedMotion && <button type="button" onClick={() => setPaused((value) => !value)} aria-label={paused ? "Play slideshow" : "Pause slideshow"}>{paused ? "▶" : "Ⅱ"}</button>}
        </div>
      )}
    </div>
  );
}
