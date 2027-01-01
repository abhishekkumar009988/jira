package services

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/projectos/api/internal/authorization"
	"github.com/projectos/api/internal/cache"
	"github.com/projectos/api/internal/configuration"
	apperr "github.com/projectos/api/internal/errors"
	"github.com/projectos/api/internal/repositories"
	"github.com/projectos/api/internal/validation"
)

type Service struct {
	repo  repositories.Repository
	cache *cache.Cache
	cfg   *configuration.Config
}

func New(repo repositories.Repository, c *cache.Cache, cfg *configuration.Config) *Service {
	return &Service{repo: repo, cache: c, cfg: cfg}
}

type MeResponse struct {
	User         repositories.UserSummary  `json:"user"`
	Organization repositories.Organization `json:"organization"`
	MembershipID string                    `json:"membershipId"`
	RoleKey      string                    `json:"roleKey"`
	RoleName     string                    `json:"roleName"`
	Capabilities []string                  `json:"capabilities"`
	Environment  string                    `json:"environment"`
	DevMode      bool                      `json:"devMode"`
	AIEnabled    bool                      `json:"aiEnabled"`
}

func (s *Service) GetMe(ctx context.Context, actor authorization.Actor) (*MeResponse, error) {
	u, err := s.repo.GetUser(ctx, actor.UserID)
	if err != nil {
		return nil, err
	}
	o, err := s.repo.GetOrganization(ctx, actor.OrgID)
	if err != nil {
		return nil, err
	}
	return &MeResponse{
		User:         *u,
		Organization: *o,
		MembershipID: actor.MembershipID,
		RoleKey:      actor.RoleKey,
		RoleName:     actor.RoleName,
		Capabilities: actor.Capabilities,
		Environment:  s.cfg.AppEnv,
		DevMode:      actor.DevMode,
		AIEnabled:    s.cfg.AIProvider != "disabled" && s.cfg.AIProvider != "",
	}, nil
}

func (s *Service) ListOrganizations(ctx context.Context, actor authorization.Actor) ([]repositories.Organization, error) {
	return s.repo.ListOrganizationsForUser(ctx, actor.UserID)
}

func (s *Service) GetOrganization(ctx context.Context, actor authorization.Actor, orgID string) (*repositories.Organization, error) {
	if orgID != actor.OrgID {
		return nil, apperr.Forbidden("Access to another organization is denied.")
	}
	return s.repo.GetOrganization(ctx, orgID)
}

func (s *Service) ListOrganizationMembers(ctx context.Context, actor authorization.Actor, orgID string) ([]repositories.OrganizationMember, error) {
	if orgID != actor.OrgID {
		return nil, apperr.Forbidden("Access to another organization's members is denied.")
	}
	return s.repo.ListOrganizationMembers(ctx, orgID)
}

func (s *Service) ListWorkTypes(ctx context.Context, actor authorization.Actor) ([]repositories.WorkType, error) {
	return s.repo.ListWorkTypes(ctx, actor.OrgID)
}

func (s *Service) ListStatuses(ctx context.Context, actor authorization.Actor, workflowID string) ([]repositories.WorkflowStatus, error) {
	return s.repo.ListStatuses(ctx, actor.OrgID, workflowID)
}

func (s *Service) ListProjects(ctx context.Context, actor authorization.Actor, status, search string, includeArchived bool, sortBy, sortDir string, page, pageSize int) ([]repositories.Project, int, error) {
	return s.repo.ListProjects(ctx, actor.OrgID, status, search, includeArchived, sortBy, sortDir, page, pageSize)
}

func (s *Service) GetProject(ctx context.Context, actor authorization.Actor, projectID string) (*repositories.Project, error) {
	return s.repo.GetProject(ctx, actor.OrgID, projectID)
}

func (s *Service) CreateProject(ctx context.Context, actor authorization.Actor, p repositories.CreateProjectParams) (*repositories.Project, error) {
	p.OrgID = actor.OrgID
	p.ActorID = actor.UserID
	p.Key = validation.NormalizeProjectKey(p.Key)
	p.Name = strings.TrimSpace(p.Name)
	p.Description = strings.TrimSpace(p.Description)

	fields := map[string]string{}
	if !validation.IsValidProjectKey(p.Key) {
		fields["key"] = "Project key must start with a letter and be 2–10 uppercase alphanumeric characters."
	}
	if len(p.Name) < 2 || len(p.Name) > 160 {
		fields["name"] = "Project name must be between 2 and 160 characters."
	}
	if p.Template == "" {
		p.Template = "kanban"
	}
	if !validation.IsValidTemplate(p.Template) {
		fields["template"] = "Unsupported project template."
	}
	if p.Status == "" {
		p.Status = "active"
	}
	if !validation.IsValidProjectStatus(p.Status) {
		fields["status"] = "Unsupported project status."
	}
	if p.Priority == "" {
		p.Priority = "medium"
	}
	if !validation.IsValidPriority(p.Priority) {
		fields["priority"] = "Priority must be low, medium, high, or critical."
	}
	if p.Visibility == "" {
		p.Visibility = "internal"
	}
	if !validation.IsValidVisibility(p.Visibility) {
		fields["visibility"] = "Visibility must be private, internal, or client_visible."
	}
	if p.Category == "" {
		p.Category = "Software Engineering"
	}
	if len(fields) > 0 {
		return nil, apperr.Validation("Please correct the highlighted fields.", fields)
	}

	proj, err := s.repo.CreateProject(ctx, p)
	if err != nil {
		return nil, err
	}
	s.cache.Delete(ctx, cache.DashboardSummaryKey(actor.OrgID))
	return proj, nil
}

func (s *Service) UpdateProject(ctx context.Context, actor authorization.Actor, p repositories.UpdateProjectParams) (*repositories.Project, error) {
	p.OrgID = actor.OrgID
	p.ActorID = actor.UserID
	if p.Version < 1 {
		return nil, apperr.Validation("Current project version is required.", map[string]string{"version": "Must be >= 1."})
	}
	proj, err := s.repo.UpdateProject(ctx, p)
	if err != nil {
		return nil, err
	}
	s.cache.Delete(ctx, cache.DashboardSummaryKey(actor.OrgID))
	return proj, nil
}

func (s *Service) ArchiveProject(ctx context.Context, actor authorization.Actor, projectID string, version int) (*repositories.Project, error) {
	if version < 1 {
		return nil, apperr.Validation("Current project version is required.", map[string]string{"version": "Must be >= 1."})
	}
	proj, err := s.repo.ArchiveProject(ctx, actor.OrgID, actor.UserID, projectID, version)
	if err != nil {
		return nil, err
	}
	s.cache.InvalidateProject(ctx, actor.OrgID, projectID)
	return proj, nil
}

func (s *Service) RestoreProject(ctx context.Context, actor authorization.Actor, projectID string, version int) (*repositories.Project, error) {
	if version < 1 {
		return nil, apperr.Validation("Current project version is required.", map[string]string{"version": "Must be >= 1."})
	}
	proj, err := s.repo.RestoreProject(ctx, actor.OrgID, actor.UserID, projectID, version)
	if err != nil {
		return nil, err
	}
	s.cache.InvalidateProject(ctx, actor.OrgID, projectID)
	return proj, nil
}

func (s *Service) GetOutboxStatus(ctx context.Context, actor authorization.Actor) (*repositories.OutboxStatus, error) {
	return s.repo.GetOutboxStatus(ctx, actor.OrgID)
}

func (s *Service) ListWorkItems(ctx context.Context, actor authorization.Actor, f repositories.WorkItemFilter) ([]repositories.WorkItem, int, error) {
	f.OrgID = actor.OrgID
	return s.repo.ListWorkItems(ctx, f)
}

func (s *Service) GetWorkItem(ctx context.Context, actor authorization.Actor, idOrKey string) (*repositories.WorkItem, error) {
	return s.repo.GetWorkItem(ctx, actor.OrgID, idOrKey)
}

func (s *Service) CreateWorkItem(ctx context.Context, actor authorization.Actor, p repositories.CreateWorkItemParams) (*repositories.WorkItem, error) {
	p.OrgID = actor.OrgID
	p.ActorID = actor.UserID
	p.Summary = strings.TrimSpace(p.Summary)
	fields := map[string]string{}
	if uuid.Validate(p.ProjectID) != nil {
		fields["projectId"] = "Valid projectId UUID is required."
	}
	if len(p.Summary) < 2 || len(p.Summary) > 240 {
		fields["summary"] = "Summary must be between 2 and 240 characters."
	}
	if p.WorkTypeKey == "" {
		p.WorkTypeKey = "task"
	}
	if p.Priority == "" {
		p.Priority = "medium"
	}
	if !validation.IsValidPriority(p.Priority) {
		fields["priority"] = "Priority must be low, medium, high, or critical."
	}
	if p.Severity == "" {
		p.Severity = "major"
	}
	if !validation.IsValidSeverity(p.Severity) {
		fields["severity"] = "Severity must be minor, major, critical, or blocker."
	}
	if len(fields) > 0 {
		return nil, apperr.Validation("Please correct the highlighted fields.", fields)
	}

	item, err := s.repo.CreateWorkItem(ctx, p)
	if err != nil {
		return nil, err
	}
	s.cache.Delete(ctx, cache.DashboardSummaryKey(actor.OrgID))
	return item, nil
}

func (s *Service) UpdateWorkItem(ctx context.Context, actor authorization.Actor, p repositories.UpdateWorkItemParams) (*repositories.WorkItem, error) {
	p.OrgID = actor.OrgID
	p.ActorID = actor.UserID
	if p.Version < 1 {
		return nil, apperr.Validation("Current work item version is required.", map[string]string{"version": "Must be >= 1."})
	}
	if p.Summary != nil {
		trimmed := strings.TrimSpace(*p.Summary)
		if len(trimmed) < 2 || len(trimmed) > 240 {
			return nil, apperr.Validation("Please correct the highlighted fields.", map[string]string{"summary": "Summary must be between 2 and 240 characters."})
		}
		p.Summary = &trimmed
	}
	if p.Priority != nil && !validation.IsValidPriority(*p.Priority) {
		return nil, apperr.Validation("Invalid priority.", map[string]string{"priority": "Invalid priority value."})
	}
	item, err := s.repo.UpdateWorkItem(ctx, p)
	if err != nil {
		return nil, err
	}
	s.cache.Delete(ctx, cache.DashboardSummaryKey(actor.OrgID))
	return item, nil
}

func (s *Service) GetWorkItemHistory(ctx context.Context, actor authorization.Actor, id string) ([]repositories.HistoryEntry, error) {
	return s.repo.GetWorkItemHistory(ctx, actor.OrgID, id)
}

func (s *Service) GetAvailableTransitions(ctx context.Context, actor authorization.Actor, id string) ([]repositories.WorkflowTransition, error) {
	return s.repo.GetAvailableTransitions(ctx, actor.OrgID, id)
}

func (s *Service) TransitionWorkItem(ctx context.Context, actor authorization.Actor, id, toStatusID, comment string, version int) (*repositories.WorkItem, error) {
	if uuid.Validate(toStatusID) != nil {
		return nil, apperr.Validation("Valid toStatusId UUID is required.", map[string]string{"toStatusId": "Invalid UUID."})
	}
	item, err := s.repo.TransitionWorkItem(ctx, actor.OrgID, actor.UserID, id, toStatusID, comment, version)
	if err != nil {
		return nil, err
	}
	s.cache.Delete(ctx, cache.DashboardSummaryKey(actor.OrgID))
	return item, nil
}

func (s *Service) ListComments(ctx context.Context, actor authorization.Actor, workItemID string) ([]repositories.Comment, error) {
	return s.repo.ListComments(ctx, actor.OrgID, workItemID)
}

func (s *Service) CreateComment(ctx context.Context, actor authorization.Actor, workItemID, body string, isInternal bool) (*repositories.Comment, error) {
	body = strings.TrimSpace(body)
	if body == "" {
		return nil, apperr.Validation("Comment body cannot be empty.", map[string]string{"body": "Comment is required."})
	}
	return s.repo.CreateComment(ctx, actor.OrgID, actor.UserID, workItemID, body, isInternal)
}

func (s *Service) ListBoards(ctx context.Context, actor authorization.Actor, projectID string) ([]repositories.Board, error) {
	return s.repo.ListBoards(ctx, actor.OrgID, projectID)
}

func (s *Service) GetBoard(ctx context.Context, actor authorization.Actor, boardID string) (*repositories.Board, error) {
	return s.repo.GetBoard(ctx, actor.OrgID, boardID)
}

func (s *Service) GetBoardItems(ctx context.Context, actor authorization.Actor, boardID string) ([]repositories.WorkItem, error) {
	return s.repo.GetBoardItems(ctx, actor.OrgID, boardID)
}

func (s *Service) MoveBoardItem(ctx context.Context, actor authorization.Actor, boardID, workItemID, targetColumnID string, targetPos float64, version int) (*repositories.WorkItem, error) {
	if uuid.Validate(workItemID) != nil || uuid.Validate(targetColumnID) != nil {
		return nil, apperr.Validation("Invalid workItemId or targetColumnId UUID.", nil)
	}
	item, err := s.repo.MoveBoardItem(ctx, actor.OrgID, actor.UserID, boardID, workItemID, targetColumnID, targetPos, version)
	if err != nil {
		return nil, err
	}
	s.cache.Delete(ctx, cache.DashboardSummaryKey(actor.OrgID))
	return item, nil
}

func (s *Service) GetDashboardSummary(ctx context.Context, actor authorization.Actor) (*repositories.DashboardSummary, bool, error) {
	key := cache.DashboardSummaryKey(actor.OrgID)
	var cached repositories.DashboardSummary
	if s.cache.GetJSON(ctx, key, &cached) {
		cached.IsCached = true
		return &cached, true, nil
	}
	ds, err := s.repo.GetDashboardSummary(ctx, actor.OrgID)
	if err != nil {
		return nil, false, err
	}
	s.cache.SetJSON(ctx, key, ds, 30*time.Second)
	return ds, false, nil
}

func (s *Service) GetDashboardActivity(ctx context.Context, actor authorization.Actor, limit int) ([]repositories.ActivityEntry, error) {
	return s.repo.GetDashboardActivity(ctx, actor.OrgID, limit)
}

func (s *Service) GetProjectProgress(ctx context.Context, actor authorization.Actor) ([]repositories.ProjectProgressRow, error) {
	return s.repo.GetProjectProgress(ctx, actor.OrgID)
}

func (s *Service) Search(ctx context.Context, actor authorization.Actor, q string) (*repositories.SearchResult, error) {
	return s.repo.Search(ctx, actor.OrgID, q)
}

func (s *Service) ListNotifications(ctx context.Context, actor authorization.Actor, unreadOnly bool) ([]repositories.NotificationItem, error) {
	return s.repo.ListNotifications(ctx, actor.OrgID, actor.UserID, unreadOnly)
}

func (s *Service) MarkNotificationRead(ctx context.Context, actor authorization.Actor, id string) (*repositories.NotificationItem, error) {
	return s.repo.MarkNotificationRead(ctx, actor.OrgID, actor.UserID, id)
}

func (s *Service) GetPreferences(ctx context.Context, actor authorization.Actor) (*repositories.UserPreferences, error) {
	return s.repo.GetPreferences(ctx, actor.OrgID, actor.UserID)
}

func (s *Service) UpdatePreferences(ctx context.Context, actor authorization.Actor, patch func(*repositories.UserPreferences)) (*repositories.UserPreferences, error) {
	cur, err := s.repo.GetPreferences(ctx, actor.OrgID, actor.UserID)
	if err != nil {
		return nil, err
	}
	patch(cur)
	return s.repo.UpdatePreferences(ctx, actor.OrgID, actor.UserID, *cur)
}
