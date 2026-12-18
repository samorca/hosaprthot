import { useState, type FormEvent } from "react";

import { apiClient } from "@/api/client";
import { Button } from "@/components/ui/Button";
import { Card, CardBody, CardHeader } from "@/components/ui/Card";
import { Input } from "@/components/ui/Input";
import { Table, TableBody, TableCell, TableHead, TableHeaderCell, TableRow } from "@/components/ui/Table";

interface PropertyMetrics {
  property_id: string;
  property_name: string;
  rooms: number;
  ready_rooms: number;
  occupied_rooms: number;
  out_of_order_rooms: number;
  occupancy_percent: number | null;
  housekeeping_completed: number;
  housekeeping_average_minutes: number | null;
  maintenance_resolved: number;
}

interface OperationalReport {
  as_of: string;
  properties: PropertyMetrics[];
}

export function GroupOperationalReport({ organizationId }: { organizationId: string }) {
  const today = new Date().toISOString().slice(0, 10);
  const [from, setFrom] = useState(`${today.slice(0, 7)}-01`);
  const [to, setTo] = useState(today);
  const [report, setReport] = useState<OperationalReport | null>(null);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);

  async function run(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError("");
    setReport(null);
    if (!from || !to || from > to) {
      setError("Choose a valid reporting period.");
      return;
    }
    setLoading(true);
    try {
      const result = await apiClient.get<OperationalReport>(
        `/api/v1/organizations/${encodeURIComponent(organizationId)}/reports/operational`,
        { query: { from: `${from}T00:00:00Z`, to: `${to}T23:59:59.999999Z` } },
      );
      setReport(result);
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : "Unable to load group report.");
    } finally {
      setLoading(false);
    }
  }

  return (
    <Card>
      <CardHeader
        title="Group operational comparison"
        description="Compare current room status and period housekeeping and maintenance activity across branches."
      />
      <CardBody>
        <form className="organization-form organization-form--compact" onSubmit={(event) => void run(event)}>
          <Input label="From (UTC)" type="date" value={from} required onChange={(event) => setFrom(event.target.value)} />
          <Input label="To (UTC)" type="date" value={to} required onChange={(event) => setTo(event.target.value)} />
          <Button type="submit" loading={loading} loadingLabel="Loading…">Run comparison</Button>
        </form>
        {error ? <p className="form-error" role="alert">{error}</p> : null}
        {report ? (
          <>
            <p className="text-muted">
              Room counts are current as of {new Date(report.as_of).toLocaleString()}, not historical counts.
              Occupancy is occupied rooms divided by active rooms excluding out-of-order rooms.
              Housekeeping time covers completed tasks with a start time.
            </p>
            {report.properties.length ? (
              <Table caption="Group operational comparison">
                <TableHead><TableRow>
                  <TableHeaderCell>Branch</TableHeaderCell>
                  <TableHeaderCell>Active rooms</TableHeaderCell>
                  <TableHeaderCell>Ready</TableHeaderCell>
                  <TableHeaderCell>Occupied</TableHeaderCell>
                  <TableHeaderCell>Out of order</TableHeaderCell>
                  <TableHeaderCell>Occupancy</TableHeaderCell>
                  <TableHeaderCell>Cleaning completed</TableHeaderCell>
                  <TableHeaderCell>Avg. cleaning</TableHeaderCell>
                  <TableHeaderCell>Maintenance resolved</TableHeaderCell>
                </TableRow></TableHead>
                <TableBody>{report.properties.map((property) => (
                  <TableRow key={property.property_id}>
                    <TableCell>{property.property_name}</TableCell>
                    <TableCell>{property.rooms}</TableCell>
                    <TableCell>{property.ready_rooms}</TableCell>
                    <TableCell>{property.occupied_rooms}</TableCell>
                    <TableCell>{property.out_of_order_rooms}</TableCell>
                    <TableCell>{property.occupancy_percent == null ? "—" : `${property.occupancy_percent.toFixed(1)}%`}</TableCell>
                    <TableCell>{property.housekeeping_completed}</TableCell>
                    <TableCell>{property.housekeeping_average_minutes == null ? "—" : `${property.housekeeping_average_minutes.toFixed(1)} min`}</TableCell>
                    <TableCell>{property.maintenance_resolved}</TableCell>
                  </TableRow>
                ))}</TableBody>
              </Table>
            ) : <p className="text-muted">No branches are associated with this organization.</p>}
          </>
        ) : null}
      </CardBody>
    </Card>
  );
}
