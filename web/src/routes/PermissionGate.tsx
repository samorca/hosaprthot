import type { ReactNode } from "react";

import { Link } from "react-router-dom";

import { Card, CardBody, CardHeader } from "@/components/ui/Card";
import { propertyHasPermission, userHasPermission } from "@/features/auth/types";
import { useAuth } from "@/hooks/useAuth";
import { useProperty } from "@/hooks/useProperty";

interface PermissionGateProps {
  permission: string;
  children: ReactNode;
}

export function PermissionGate({
  permission,
  children,
}: PermissionGateProps) {
  const { user } = useAuth();
  const { selectedPropertyId } = useProperty();
  const allowed =
    propertyHasPermission(user, selectedPropertyId, permission) ||
    userHasPermission(user, permission);

  if (allowed) {
    return children;
  }

  return (
    <div className="page">
      <Card>
        <CardHeader
          title="This workspace is not available to your role"
          description="Your access is determined by your assigned hotel-group and property responsibilities."
        />
        <CardBody>
          <Link to="/dashboard">Return to your operations dashboard</Link>
        </CardBody>
      </Card>
    </div>
  );
}
