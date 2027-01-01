package cache

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/projectos/api/internal/observability"
	"github.com/redis/go-redis/v9"
)

// Cache wraps Redis with graceful fallback: if Redis is down, operations degrade cleanly to DB reads.
type Cache struct {
	client  *redis.Client
	logger  *slog.Logger
	metrics *observability.Metrics
}

func New(redisURL string, logger *slog.Logger, metrics *observability.Metrics) *Cache {
	if redisURL == "" {
		logger.Info("redis disabled: REDIS_URL not configured; using direct database reads")
		return &Cache{client: nil, logger: logger, metrics: metrics}
	}
	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		logger.Warn("invalid REDIS_URL; falling back to uncached mode", slog.String("error", err.Error()))
		return &Cache{client: nil, logger: logger, metrics: metrics}
	}
	opts.DialTimeout = 2 * time.Second
	opts.ReadTimeout = 1 * time.Second
	opts.WriteTimeout = 1 * time.Second
	opts.MaxRetries = 2
	client := redis.NewClient(opts)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		logger.Warn("redis unreachable at startup; continuing with graceful fallback", slog.String("error", err.Error()))
	} else {
		logger.Info("redis connected")
	}

	return &Cache{client: client, logger: logger, metrics: metrics}
}

func (c *Cache) Enabled() bool {
	return c.client != nil
}

func (c *Cache) Ping(ctx context.Context) error {
	if c.client == nil {
		return nil
	}
	return c.client.Ping(ctx).Err()
}

func (c *Cache) GetJSON(ctx context.Context, key string, target any) bool {
	if c.client == nil {
		return false
	}
	raw, err := c.client.Get(ctx, key).Result()
	if err != nil {
		if c.metrics != nil {
			c.metrics.CacheMisses.Add(1)
		}
		return false
	}
	if err := json.Unmarshal([]byte(raw), target); err != nil {
		return false
	}
	if c.metrics != nil {
		c.metrics.CacheHits.Add(1)
	}
	return true
}

func (c *Cache) SetJSON(ctx context.Context, key string, value any, ttl time.Duration) error {
	if c.client == nil {
		return nil
	}
	b, err := json.Marshal(value)
	if err != nil {
		return err
	}
	if err := c.client.Set(ctx, key, b, ttl).Err(); err != nil {
		c.logger.Debug("redis set failed (ignored)", slog.String("key", key), slog.String("error", err.Error()))
		return err
	}
	return nil
}

func (c *Cache) Delete(ctx context.Context, keys ...string) {
	if c.client == nil || len(keys) == 0 {
		return
	}
	if err := c.client.Del(ctx, keys...).Err(); err != nil {
		c.logger.Debug("redis delete failed (ignored)", slog.String("error", err.Error()))
	}
}

func (c *Cache) Close() error {
	if c.client == nil {
		return nil
	}
	return c.client.Close()
}

// DashboardSummaryKey returns the tenant-scoped Redis key for dashboard summaries (TTL: 30s).
func DashboardSummaryKey(orgID string) string {
	return "projectos:v1:org:" + orgID + ":dashboard:summary"
}

// ProjectCacheKey returns the tenant- and project-scoped Redis cache key.
func ProjectCacheKey(orgID, projectID string) string {
	return "projectos:v1:org:" + orgID + ":project:" + projectID
}

// InvalidateDashboard removes cached dashboard metrics for one organization only.
func (c *Cache) InvalidateDashboard(ctx context.Context, orgID string) {
	c.Delete(ctx, DashboardSummaryKey(orgID))
}

// InvalidateProject removes cached project and dashboard summary for one organization only.
func (c *Cache) InvalidateProject(ctx context.Context, orgID, projectID string) {
	c.Delete(ctx, ProjectCacheKey(orgID, projectID), DashboardSummaryKey(orgID))
}

// PermissionsCacheKey returns the tenant+user permission cache key.
func PermissionsCacheKey(orgID, userID string) string {
	return "projectos:v1:org:" + orgID + ":perms:" + userID
}

// InvalidateMemberPermissions clears cached effective permissions after role/membership/suspension changes.
func (c *Cache) InvalidateMemberPermissions(ctx context.Context, orgID, userID string) {
	c.Delete(ctx, PermissionsCacheKey(orgID, userID), DashboardSummaryKey(orgID))
}

// InvalidateOrgPolicies clears organization-scoped security and dashboard caches.
func (c *Cache) InvalidateOrgPolicies(ctx context.Context, orgID string) {
	c.Delete(ctx, "projectos:v1:org:"+orgID+":security:policy", DashboardSummaryKey(orgID))
}
