import { useEffect, useRef, useState, type FormEvent } from "react";

import { PageHeader } from "@/components/common/PageHeader";
import { Button } from "@/components/ui/Button";
import { Card, CardBody, CardHeader } from "@/components/ui/Card";
import { imageSections, websiteImagesApi, websiteImageUrl, type ImageOrganization, type WebsiteImage, type WebsiteImageSection } from "./api";

import "./website-images.css";

export function WebsiteImagesPage() {
  const [organizations, setOrganizations] = useState<ImageOrganization[]>([]);
  const [organizationId, setOrganizationId] = useState("");
  const [section, setSection] = useState<WebsiteImageSection>("hero");
  const [images, setImages] = useState<WebsiteImage[]>([]);
  const [page, setPage] = useState(1);
  const [hasNext, setHasNext] = useState(false);
  const [version, setVersion] = useState(0);
  const [alt, setAlt] = useState("");
  const [files, setFiles] = useState<File[]>([]);
  const [loading, setLoading] = useState(false);
  const [organizationsLoading, setOrganizationsLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const [listError, setListError] = useState("");
  const [notice, setNotice] = useState("");
  const fileInput = useRef<HTMLInputElement>(null);
  const organization = organizations.find((item) => item.id === organizationId);

  useEffect(() => {
    let active = true;
    void websiteImagesApi.organizations()
      .then((items) => {
        if (!active) return;
        setOrganizations(items);
        setOrganizationId(items[0]?.id ?? "");
      })
      .catch((caught: unknown) => {
        if (active) setError(message(caught));
      })
      .finally(() => {
        if (active) setOrganizationsLoading(false);
      });
    return () => { active = false; };
  }, []);

  useEffect(() => {
    if (!organizationId) return;
    const controller = new AbortController();
    setLoading(true);
    setListError("");
    setImages([]);
    void websiteImagesApi.list(organizationId, section, page, controller.signal)
      .then((result) => {
        if (controller.signal.aborted) return;
        setImages(result.data);
        setHasNext(result.meta.has_next);
      })
      .catch((caught: unknown) => {
        if (!controller.signal.aborted) setListError(message(caught));
      })
      .finally(() => {
        if (!controller.signal.aborted) setLoading(false);
      });
    return () => controller.abort();
  }, [organizationId, section, page, version]);

  async function upload(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!organization || !files.length || !alt.trim()) {
      setError("Choose at least one photo and enter a description.");
      return;
    }
    if (files.length > 20) {
      setError("Choose no more than 20 photos at a time.");
      return;
    }
    setSaving(true);
    setError("");
    setNotice("");
    const failures: string[] = [];
    let uploaded = 0;
    for (const file of files) {
      try {
        await websiteImagesApi.upload(organization.id, section, alt.trim(), file);
        uploaded++;
      } catch (caught) {
        failures.push(`${file.name}: ${message(caught)}`);
      }
    }
    if (uploaded) setNotice(`${uploaded} photo${uploaded === 1 ? "" : "s"} uploaded and published.`);
    if (failures.length) setError(failures.join(" "));
    setFiles([]);
    if (fileInput.current) fileInput.current.value = "";
    setPage(1);
    setVersion((value) => value + 1);
    setSaving(false);
  }

  async function remove(image: WebsiteImage) {
    if (!organization || !window.confirm("Remove this photo from the public website?")) return;
    setSaving(true);
    setError("");
    setNotice("");
    try {
      await websiteImagesApi.delete(organization.id, image.id);
      setNotice("Photo removed.");
      if (images.length === 1 && page > 1) setPage(page - 1);
      else setVersion((value) => value + 1);
    } catch (caught) {
      setError(message(caught));
    } finally {
      setSaving(false);
    }
  }

  return (
    <div className="website-images">
      <PageHeader title="Website photos" description="Manage the shared public homepage images for your hotel group." />
      <Card>
        <CardHeader title="Homepage photo library" description="Photos appear publicly as soon as they are uploaded. Branch managers can manage all shared homepage photos." />
        <CardBody>
          {error && <p className="form-error" role="alert">{error}</p>}
          {listError && <p className="form-error" role="alert">{listError}</p>}
          {notice && <p role="status">{notice}</p>}
          {organizationsLoading ? <p role="status">Loading hotel groups…</p> : !organization ? (!error && <p>No hotel groups are available for you to manage.</p>) : (
            <>
              <form className="website-images__form" onSubmit={(event) => void upload(event)}>
                <label>Hotel group
                  <select value={organizationId} disabled={saving} onChange={(event) => { setOrganizationId(event.target.value); setPage(1); }}>
                    {organizations.map((item) => <option value={item.id} key={item.id}>{item.name}</option>)}
                  </select>
                </label>
                <label>Homepage section
                  <select value={section} disabled={saving} onChange={(event) => { setSection(event.target.value as WebsiteImageSection); setPage(1); }}>
                    {imageSections.map((item) => <option value={item.value} key={item.value}>{item.label}</option>)}
                  </select>
                </label>
                <label>Description for these photos
                  <input value={alt} onChange={(event) => setAlt(event.target.value)} maxLength={250} required disabled={saving} placeholder="Describe what guests can see" />
                </label>
                <label>Choose photos
                  <input
                    ref={fileInput}
                    type="file"
                    accept="image/jpeg,image/png"
                    multiple
                    required
                    disabled={saving}
                    onChange={(event) => {
                      const selected = Array.from(event.target.files ?? []);
                      if (selected.length > 20) {
                        setError("Choose no more than 20 photos at a time.");
                        setFiles([]);
                        event.target.value = "";
                        return;
                      }
                      setError("");
                      setFiles(selected);
                    }}
                  />
                </label>
                <p>Choose up to 20 JPEG or PNG photos at a time (5 MiB and 20 megapixels maximum per photo). Public galleries display up to 20 photos per section. Rooms and apartments share one gallery; pool and events share another. Uploaded files, including any embedded metadata, are public.</p>
                <Button type="submit" disabled={saving} loading={saving} loadingLabel="Uploading…">Upload photos</Button>
              </form>
              <h2>Published photos</h2>
              {loading ? <p role="status">Loading photos…</p> : listError ? null : images.length ? (
                <div className="website-images__grid">
                  {images.map((image) => (
                    <article key={image.id} className="website-images__item">
                      <img src={websiteImageUrl(organization.slug, image.id)} alt={image.alt_text} loading="lazy" />
                      <p>{image.alt_text}</p>
                      <Button type="button" disabled={saving} onClick={() => void remove(image)}>Remove</Button>
                    </article>
                  ))}
                </div>
              ) : <p>No photos in this section yet. The homepage will use an illustrative image.</p>}
              <div className="website-images__pagination">
                <Button type="button" disabled={page === 1 || loading || saving} onClick={() => setPage(page - 1)}>Previous</Button>
                <span>Page {page}</span>
                <Button type="button" disabled={!hasNext || loading || saving} onClick={() => setPage(page + 1)}>Next</Button>
              </div>
            </>
          )}
        </CardBody>
      </Card>
    </div>
  );
}

function message(error: unknown): string {
  return error instanceof Error ? error.message : "Unable to manage website photos.";
}
