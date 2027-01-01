import { describe, expect, it, vi } from 'vitest';
import { ApiClientError, ProjectOSClient } from './index';

describe('ProjectOSClient', () => {
  it('parses successful envelopes and sends dev identity headers', async () => {
    const mockFetch = vi.fn().mockResolvedValue(
      new Response(
        JSON.stringify({
          data: [{ id: 'p1', key: 'STAR', name: 'Star Investigator' }],
          meta: { requestId: 'req-123', total: 1 },
        }),
        { status: 200, headers: { 'Content-Type': 'application/json', 'X-Request-Id': 'req-123' } },
      ),
    );

    const client = new ProjectOSClient({
      baseUrl: 'http://localhost:8090/api/v1',
      getDevUserId: () => 'user-1',
      getDevOrgId: () => 'org-1',
      fetchImpl: mockFetch as unknown as typeof fetch,
    });

    const result = await client.listProjects({ search: 'star' });
    expect(result.data[0]?.key).toBe('STAR');
    expect(result.meta.requestId).toBe('req-123');
    const [url, init] = mockFetch.mock.calls[0] as [string, RequestInit];
    expect(url).toContain('search=star');
    expect((init.headers as Record<string, string>)['X-Dev-User-Id']).toBe('user-1');
    expect((init.headers as Record<string, string>)['X-Dev-Org-Id']).toBe('org-1');
  });

  it('surfaces typed 409 conflict errors without retrying mutations', async () => {
    const mockFetch = vi.fn().mockResolvedValue(
      new Response(
        JSON.stringify({
          error: {
            code: 'VERSION_CONFLICT',
            message: 'This item was updated by someone else.',
            details: { currentVersion: 4 },
          },
          meta: { requestId: 'req-409' },
        }),
        { status: 409, headers: { 'Content-Type': 'application/json' } },
      ),
    );

    const client = new ProjectOSClient({
      baseUrl: 'http://localhost:8090/api/v1',
      fetchImpl: mockFetch as unknown as typeof fetch,
    });

    await expect(client.updateWorkItem('wi-1', { summary: 'New', version: 2 })).rejects.toMatchObject({
      status: 409,
      code: 'VERSION_CONFLICT',
      isConflict: true,
    });
    expect(mockFetch).toHaveBeenCalledTimes(1);
  });

  it('maps aborted requests cleanly', async () => {
    const controller = new AbortController();
    controller.abort();
    const client = new ProjectOSClient({
      baseUrl: 'http://localhost:8090/api/v1',
      fetchImpl: vi.fn() as unknown as typeof fetch,
    });

    try {
      await client.listProjects(undefined, { signal: controller.signal });
      throw new Error('should have thrown');
    } catch (err) {
      expect(err).toBeInstanceOf(ApiClientError);
      expect((err as ApiClientError).code).toBe('ABORTED');
    }
  });
});
