import { useQuery } from '@tanstack/react-query';
import { apiClient } from '@/configuration/env';
import { useMe } from '@/hooks/useWorkspace';
import { Avatar, Badge, Card, Skeleton } from '@/components/ui';
import { formatDate } from '@/utils/format';

export default function EmployeesPage() {
  const { data: me } = useMe();
  const membersQ = useQuery({
    queryKey: ['org-members', me?.organization.id],
    queryFn: ({ signal }) =>
      me ? apiClient.listOrganizationMembers(me.organization.id, { signal }).then((r) => r.data) : [],
    enabled: Boolean(me?.organization.id),
  });

  const members = membersQ.data ?? [];

  return (
    <div className="space-y-5">
      <div>
        <h1 className="text-[28px] font-semibold tracking-tight text-fg leading-tight">Employees &amp; Roles</h1>
        <p className="mt-1 text-sm text-fg-muted">
          Synthetic development team members persisted in PostgreSQL (`memberships`, `users`, `roles`). Zero invasive employee surveillance metrics.
        </p>
      </div>

      {membersQ.isLoading ? (
        <Skeleton className="h-56 w-full" />
      ) : (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {members.map((m) => (
            <Card key={m.membershipId} className="p-4">
              <div className="flex items-start gap-3">
                <Avatar name={m.user.displayName} size="lg" />
                <div className="min-w-0 flex-1">
                  <p className="truncate text-sm font-semibold text-fg">{m.user.displayName}</p>
                  <p className="truncate text-xs text-fg-muted">{m.user.jobTitle || m.roleName}</p>
                  <p className="mt-0.5 truncate text-[11px] text-fg-muted">{m.user.email}</p>
                  <div className="mt-2 flex flex-wrap gap-1.5">
                    <Badge tone="primary">{m.roleName}</Badge>
                    {m.user.department ? <Badge tone="neutral">{m.user.department}</Badge> : null}
                  </div>
                </div>
              </div>
              <p className="mt-3 border-t border-border pt-2 text-[11px] text-fg-muted">
                Joined {formatDate(m.joinedAt)} · Status: {m.status}
              </p>
            </Card>
          ))}
        </div>
      )}
    </div>
  );
}
