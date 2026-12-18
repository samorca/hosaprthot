import { useEffect, useState, type FormEvent } from "react";

import { normalizeApiError } from "@/api/errors";
import { PageHeader } from "@/components/common/PageHeader";
import { Button } from "@/components/ui/Button";
import { Card, CardBody } from "@/components/ui/Card";
import { Input } from "@/components/ui/Input";
import { authApi, type StaffSession } from "@/features/auth/api";

export function StaffPINPage() {
  const [employeeID, setEmployeeID] = useState("");
  const [password, setPassword] = useState("");
  const [pin, setPIN] = useState("");
  const [confirmation, setConfirmation] = useState("");
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const [sessions, setSessions] = useState<StaffSession[]>([]);
  const [sessionError, setSessionError] = useState("");
  const [loadingSessions, setLoadingSessions] = useState(true);

  useEffect(() => {
    const controller = new AbortController();
    void authApi.listMySessions(controller.signal)
      .then(setSessions)
      .catch((caught: unknown) => {
        if (!controller.signal.aborted) setSessionError(normalizeApiError(caught).message);
      })
      .finally(() => {
        if (!controller.signal.aborted) setLoadingSessions(false);
      });
    return () => controller.abort();
  }, []);

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError("");
    setNotice("");
    if (!/^[0-9]{8,12}$/.test(pin)) {
      setError("Choose a PIN containing 8 to 12 digits.");
      return;
    }
    if (pin !== confirmation) {
      setError("The PINs do not match.");
      return;
    }
    setSaving(true);
    try {
      await authApi.setStaffPIN({ employee_id: employeeID.trim(), current_password: password, pin });
      setNotice("PIN saved. You can now sign in with your employee ID and PIN.");
    } catch (caught) {
      setError(normalizeApiError(caught).message);
    } finally {
      setPassword("");
      setPIN("");
      setConfirmation("");
      setSaving(false);
    }
  }

  return (
    <div className="staff-pin-page">
      <PageHeader title="Set staff PIN" description="Set your own PIN for operational staff sign-in." />
      <Card>
        <CardBody>
          <p>Sign in with your password first. Use the employee ID assigned to your active staff profile. Managers and administrators must use password sign-in.</p>
          {error ? <p role="alert" className="form-error">{error}</p> : null}
          {notice ? <p role="status">{notice}</p> : null}
          <form className="login-form" onSubmit={(event) => void submit(event)}>
            <Input label="Employee ID" value={employeeID} onChange={(event) => setEmployeeID(event.target.value)} required maxLength={100} disabled={saving} />
            <Input label="Current password" type="password" autoComplete="current-password" value={password} onChange={(event) => setPassword(event.target.value)} required disabled={saving} />
            <Input label="New PIN" type="password" inputMode="numeric" autoComplete="new-password" value={pin} onChange={(event) => setPIN(event.target.value)} required maxLength={12} description="8 to 12 digits." disabled={saving} />
            <Input label="Confirm PIN" type="password" inputMode="numeric" autoComplete="new-password" value={confirmation} onChange={(event) => setConfirmation(event.target.value)} required maxLength={12} disabled={saving} />
            <Button type="submit" disabled={saving} loading={saving} loadingLabel="Saving…">Save PIN</Button>
          </form>
        </CardBody>
      </Card>
      <Card>
        <CardBody>
          <h2>Recent sign-in activity</h2>
          <p>Showing up to 25 recent sessions.</p>
          <p>Network IP identifies the connection, not a physical location. It may show a proxy address.</p>
          {loadingSessions ? <p role="status">Loading sign-ins…</p> : sessionError ? <p role="alert">{sessionError}</p> : sessions.length ? (
            <ul>
              {sessions.map((session) => (
                <li key={session.id}>
                  <strong>{new Date(session.created_at).toLocaleString()}</strong>
                  {" · "}{session.auth_method === "STAFF_PIN" ? "Employee ID and PIN" : "Password"}
                  {" · "}{session.current ? "Current session" : session.status}
                  <br />Network IP: {session.ip_address || "Unavailable"}
                  <br />Device/browser: {session.user_agent || "Unavailable"}
                </li>
              ))}
            </ul>
          ) : <p>No sign-in activity found.</p>}
        </CardBody>
      </Card>
    </div>
  );
}
