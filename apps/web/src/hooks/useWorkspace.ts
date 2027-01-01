import { useQuery, useQueryClient } from '@tanstack/react-query';
import { apiClient, setStoredDevUserId } from '@/configuration/env';

export function useMe() {
  return useQuery({
    queryKey: ['me'],
    queryFn: ({ signal }) => apiClient.me({ signal }).then((r) => r.data),
    staleTime: 60_000,
  });
}

export function useOrganizationMembers(organizationId?: string) {
  return useQuery({
    queryKey: ['org-members', organizationId],
    queryFn: ({ signal }) =>
      organizationId ? apiClient.listOrganizationMembers(organizationId, { signal }).then((r) => r.data) : Promise.resolve([]),
    enabled: Boolean(organizationId),
  });
}

export function useSwitchDevPersona() {
  const qc = useQueryClient();
  return (userId: string) => {
    setStoredDevUserId(userId);
    void qc.invalidateQueries();
  };
}
