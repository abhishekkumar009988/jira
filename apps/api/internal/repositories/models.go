package repositories

import (
	"context"
	"time"
)

type Organization struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	Description *string   `json:"description"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type UserSummary struct {
	ID          string  `json:"id"`
	Email       string  `json:"email"`
	FullName    string  `json:"fullName"`
	DisplayName string  `json:"displayName"`
	AvatarURL   *string `json:"avatarUrl"`
	JobTitle    *string `json:"jobTitle"`
	Department  *string `json:"department"`
}

type OrganizationMember struct {
	MembershipID string      `json:"membershipId"`
	User         UserSummary `json:"user"`
	RoleKey      string      `json:"roleKey"`
	RoleName     string      `json:"roleName"`
	Status       string      `json:"status"`
	JoinedAt     time.Time   `json:"joinedAt"`
}

type Project struct {
	ID                 string     `json:"id"`
	OrganizationID     string     `json:"organizationId"`
	Key                string     `json:"key"`
	Name               string     `json:"name"`
	Description        string     `json:"description"`
	Category           string     `json:"category"`
	Template           string     `json:"template"`
	Status             string     `json:"status"`
	Priority           string     `json:"priority"`
	Visibility         string     `json:"visibility"`
	LeadID             *string    `json:"leadId"`
	LeadName           *string    `json:"leadName"`
	ClientName         *string    `json:"clientName"`
	WorkflowID         string     `json:"workflowId"`
	StartDate          *string    `json:"startDate"`
	TargetDate         *string    `json:"targetDate"`
	PlannedProgressPct float64    `json:"plannedProgressPct"`
	ActualProgressPct  float64    `json:"actualProgressPct"`
	OpenItemsCount     int        `json:"openItemsCount"`
	CriticalBugsCount  int        `json:"criticalBugsCount"`
	BlockedItemsCount  int        `json:"blockedItemsCount"`
	Version            int        `json:"version"`
	CreatedAt          time.Time  `json:"createdAt"`
	UpdatedAt          time.Time  `json:"updatedAt"`
	ArchivedAt         *time.Time `json:"archivedAt"`
}

type CreateProjectParams struct {
	OrgID       string
	ActorID     string
	Key         string
	Name        string
	Description string
	Category    string
	Template    string
	Status      string
	Priority    string
	Visibility  string
	LeadID      *string
	ClientName  *string
	StartDate   *string
	TargetDate  *string
}

type UpdateProjectParams struct {
	OrgID       string
	ActorID     string
	ProjectID   string
	Name        *string
	Description *string
	Category    *string
	Status      *string
	Priority    *string
	Visibility  *string
	LeadID      *string
	ClientName  *string
	StartDate   *string
	TargetDate  *string
	Version     int
}

type WorkType struct {
	ID    string `json:"id"`
	Key   string `json:"key"`
	Name  string `json:"name"`
	Color string `json:"color"`
	Icon  string `json:"icon"`
}

type WorkflowStatus struct {
	ID         string `json:"id"`
	WorkflowID string `json:"workflowId"`
	Key        string `json:"key"`
	Name       string `json:"name"`
	Category   string `json:"category"`
	Color      string `json:"color"`
	Position   int    `json:"position"`
	IsInitial  bool   `json:"isInitial"`
	IsTerminal bool   `json:"isTerminal"`
}

type WorkflowTransition struct {
	ID           string  `json:"id"`
	FromStatusID *string `json:"fromStatusId"`
	ToStatusID   string  `json:"toStatusId"`
	ToStatusKey  string  `json:"toStatusKey"`
	ToStatusName string  `json:"toStatusName"`
	Name         string  `json:"name"`
}

type Label struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
}

type WorkItem struct {
	ID                       string        `json:"id"`
	OrganizationID           string        `json:"organizationId"`
	ProjectID                string        `json:"projectId"`
	ProjectKey               string        `json:"projectKey"`
	ProjectName              string        `json:"projectName"`
	ItemNumber               int           `json:"itemNumber"`
	Key                      string        `json:"key"`
	WorkTypeID               string        `json:"workTypeId"`
	WorkTypeKey              string        `json:"workTypeKey"`
	WorkTypeName             string        `json:"workTypeName"`
	StatusID                 string        `json:"statusId"`
	StatusKey                string        `json:"statusKey"`
	StatusName               string        `json:"statusName"`
	StatusCategory           string        `json:"statusCategory"`
	Summary                  string        `json:"summary"`
	Description              string        `json:"description"`
	AcceptanceCriteria       string        `json:"acceptanceCriteria"`
	Priority                 string        `json:"priority"`
	Severity                 string        `json:"severity"`
	IsBlocked                bool          `json:"isBlocked"`
	BlockedReason            *string       `json:"blockedReason"`
	ParentID                 *string       `json:"parentId"`
	PrimaryOwnerID           *string       `json:"primaryOwnerId"`
	PrimaryOwnerName         *string       `json:"primaryOwnerName"`
	ReporterID               *string       `json:"reporterId"`
	ReporterName             *string       `json:"reporterName"`
	ReviewerID               *string       `json:"reviewerId"`
	QAOwnerID                *string       `json:"qaOwnerId"`
	Component                *string       `json:"component"`
	SprintName               *string       `json:"sprintName"`
	ReleaseVersion           *string       `json:"releaseVersion"`
	StartDate                *string       `json:"startDate"`
	DueDate                  *string       `json:"dueDate"`
	StoryPoints              *float64      `json:"storyPoints"`
	OriginalEstimateMinutes  *int          `json:"originalEstimateMinutes"`
	RemainingEstimateMinutes *int          `json:"remainingEstimateMinutes"`
	TimeSpentMinutes         *int          `json:"timeSpentMinutes"`
	BoardPosition            float64       `json:"boardPosition"`
	CommentsCount            int           `json:"commentsCount"`
	SubtasksCount            int           `json:"subtasksCount"`
	SubtasksDoneCount        int           `json:"subtasksDoneCount"`
	Labels                   []Label       `json:"labels"`
	Contributors             []UserSummary `json:"contributors"`
	Version                  int           `json:"version"`
	CreatedAt                time.Time     `json:"createdAt"`
	UpdatedAt                time.Time     `json:"updatedAt"`
}

type WorkItemFilter struct {
	OrgID      string
	ProjectID  string
	StatusID   string
	Priority   string
	AssignedTo string
	IsBlocked  *bool
	Search     string
	SortBy     string
	SortDir    string
	Page       int
	PageSize   int
}

type CreateWorkItemParams struct {
	OrgID                   string
	ActorID                 string
	ProjectID               string
	WorkTypeKey             string
	Summary                 string
	Description             string
	AcceptanceCriteria      string
	Priority                string
	Severity                string
	IsBlocked               bool
	BlockedReason           *string
	ParentID                *string
	PrimaryOwnerID          *string
	ReviewerID              *string
	QAOwnerID               *string
	Component               *string
	SprintName              *string
	ReleaseVersion          *string
	StartDate               *string
	DueDate                 *string
	StoryPoints             *float64
	OriginalEstimateMinutes *int
	Labels                  []string
}

type UpdateWorkItemParams struct {
	OrgID                    string
	ActorID                  string
	WorkItemID               string
	Summary                  *string
	Description              *string
	AcceptanceCriteria       *string
	Priority                 *string
	Severity                 *string
	IsBlocked                *bool
	BlockedReason            *string
	ParentID                 *string
	PrimaryOwnerID           *string
	ReviewerID               *string
	QAOwnerID                *string
	Component                *string
	SprintName               *string
	ReleaseVersion           *string
	StartDate                *string
	DueDate                  *string
	StoryPoints              *float64
	OriginalEstimateMinutes  *int
	RemainingEstimateMinutes *int
	TimeSpentMinutes         *int
	Version                  int
}

type Comment struct {
	ID         string    `json:"id"`
	WorkItemID string    `json:"workItemId"`
	AuthorID   string    `json:"authorId"`
	AuthorName string    `json:"authorName"`
	Body       string    `json:"body"`
	IsInternal bool      `json:"isInternal"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

type HistoryEntry struct {
	ID        string    `json:"id"`
	Kind      string    `json:"kind"`
	ActorName string    `json:"actorName"`
	Summary   string    `json:"summary"`
	FromValue *string   `json:"fromValue"`
	ToValue   *string   `json:"toValue"`
	Version   *int      `json:"version"`
	CreatedAt time.Time `json:"createdAt"`
}

type Board struct {
	ID             string        `json:"id"`
	OrganizationID string        `json:"organizationId"`
	ProjectID      *string       `json:"projectId"`
	ProjectKey     *string       `json:"projectKey"`
	Name           string        `json:"name"`
	Description    *string       `json:"description"`
	IsDefault      bool          `json:"isDefault"`
	Columns        []BoardColumn `json:"columns"`
}

type BoardColumn struct {
	ID              string   `json:"id"`
	BoardID         string   `json:"boardId"`
	Key             string   `json:"key"`
	Name            string   `json:"name"`
	Position        int      `json:"position"`
	WipLimit        *int     `json:"wipLimit"`
	IsCollapsed     bool     `json:"isCollapsed"`
	StatusIDs       []string `json:"statusIds"`
	DefaultStatusID string   `json:"defaultStatusId"`
}

type DashboardSummary struct {
	TotalProjects          int             `json:"totalProjects"`
	ActiveProjects         int             `json:"activeProjects"`
	DelayedProjects        int             `json:"delayedProjects"`
	AtRiskProjects         int             `json:"atRiskProjects"`
	CompletedProjects      int             `json:"completedProjects"`
	TotalEmployees         int             `json:"totalEmployees"`
	OpenWorkItems          int             `json:"openWorkItems"`
	OpenBugs               int             `json:"openBugs"`
	OverdueTasks           int             `json:"overdueTasks"`
	CriticalBugs           int             `json:"criticalBugs"`
	BlockedItems           int             `json:"blockedItems"`
	InProgressItems        int             `json:"inProgressItems"`
	DoneItems              int             `json:"doneItems"`
	PendingApprovalsSample int             `json:"pendingApprovalsSample"`
	StatusBreakdown        []StatusCount   `json:"statusBreakdown"`
	PriorityBreakdown      []PriorityCount `json:"priorityBreakdown"`
	IsCached               bool            `json:"isCached"`
	GeneratedAt            time.Time       `json:"generatedAt"`
}

type OutboxStatus struct {
	PendingCount      int                  `json:"pendingCount"`
	ProcessingCount   int                  `json:"processingCount"`
	PublishedCount    int                  `json:"publishedCount"`
	FailedCount       int                  `json:"failedCount"`
	ProcessedEvents   int                  `json:"processedEvents"`
	OldestPendingSecs *float64             `json:"oldestPendingSeconds"`
	RecentFailures    []OutboxFailureEntry `json:"recentFailures"`
}

type OutboxFailureEntry struct {
	ID         string    `json:"id"`
	EventType  string    `json:"eventType"`
	Attempts   int       `json:"attempts"`
	LastError  *string   `json:"lastError"`
	CreatedAt  time.Time `json:"createdAt"`
}

type StatusCount struct {
	StatusKey  string `json:"statusKey"`
	StatusName string `json:"statusName"`
	Count      int    `json:"count"`
}

type PriorityCount struct {
	Priority string `json:"priority"`
	Count    int    `json:"count"`
}

type ProjectProgressRow struct {
	ProjectID          string  `json:"projectId"`
	ProjectKey         string  `json:"projectKey"`
	ProjectName        string  `json:"projectName"`
	ClientName         *string `json:"clientName"`
	LeadName           *string `json:"leadName"`
	Status             string  `json:"status"`
	Priority           string  `json:"priority"`
	StartDate          *string `json:"startDate"`
	TargetDate         *string `json:"targetDate"`
	PlannedProgressPct float64 `json:"plannedProgressPct"`
	ActualProgressPct  float64 `json:"actualProgressPct"`
	ProgressGapPct     float64 `json:"progressGapPct"`
	TotalItems         int     `json:"totalItems"`
	DoneItems          int     `json:"doneItems"`
	CriticalBugs       int     `json:"criticalBugs"`
	BlockedItems       int     `json:"blockedItems"`
	RiskLevel          string  `json:"riskLevel"`
}

type ActivityEntry struct {
	ID         string    `json:"id"`
	EntityType string    `json:"entityType"`
	EntityID   string    `json:"entityId"`
	EntityKey  *string   `json:"entityKey"`
	Action     string    `json:"action"`
	ActorName  string    `json:"actorName"`
	Summary    string    `json:"summary"`
	CreatedAt  time.Time `json:"createdAt"`
}

type SearchResult struct {
	Projects  []SearchProject  `json:"projects"`
	WorkItems []SearchWorkItem `json:"workItems"`
	Users     []SearchUser     `json:"users"`
	Labels    []Label          `json:"labels"`
}

type SearchProject struct {
	ID     string `json:"id"`
	Key    string `json:"key"`
	Name   string `json:"name"`
	Status string `json:"status"`
}

type SearchWorkItem struct {
	ID         string `json:"id"`
	Key        string `json:"key"`
	Summary    string `json:"summary"`
	ProjectKey string `json:"projectKey"`
	StatusName string `json:"statusName"`
	Priority   string `json:"priority"`
}

type SearchUser struct {
	ID          string `json:"id"`
	DisplayName string `json:"displayName"`
	Email       string `json:"email"`
	RoleName    string `json:"roleName"`
}

type NotificationItem struct {
	ID         string     `json:"id"`
	Kind       string     `json:"kind"`
	Title      string     `json:"title"`
	Body       string     `json:"body"`
	EntityType *string    `json:"entityType"`
	EntityID   *string    `json:"entityId"`
	IsRead     bool       `json:"isRead"`
	ReadAt     *time.Time `json:"readAt"`
	CreatedAt  time.Time  `json:"createdAt"`
}

type UserPreferences struct {
	Theme            string    `json:"theme"`
	ReducedMotion    string    `json:"reducedMotion"`
	SidebarCollapsed bool      `json:"sidebarCollapsed"`
	PinnedRoutes     []string  `json:"pinnedRoutes"`
	Locale           string    `json:"locale"`
	Density          string    `json:"density"`
	UpdatedAt        time.Time `json:"updatedAt"`
}

type Repository interface {
	GetUser(ctx context.Context, userID string) (*UserSummary, error)
	ListOrganizationsForUser(ctx context.Context, userID string) ([]Organization, error)
	GetOrganization(ctx context.Context, orgID string) (*Organization, error)
	ListOrganizationMembers(ctx context.Context, orgID string) ([]OrganizationMember, error)
	ListWorkTypes(ctx context.Context, orgID string) ([]WorkType, error)
	ListStatuses(ctx context.Context, orgID, workflowID string) ([]WorkflowStatus, error)

	ListProjects(ctx context.Context, orgID, status, search string, includeArchived bool, sortBy, sortDir string, page, pageSize int) ([]Project, int, error)
	GetProject(ctx context.Context, orgID, projectID string) (*Project, error)
	CreateProject(ctx context.Context, p CreateProjectParams) (*Project, error)
	UpdateProject(ctx context.Context, p UpdateProjectParams) (*Project, error)
	ArchiveProject(ctx context.Context, orgID, actorID, projectID string, version int) (*Project, error)
	RestoreProject(ctx context.Context, orgID, actorID, projectID string, version int) (*Project, error)
	GetOutboxStatus(ctx context.Context, orgID string) (*OutboxStatus, error)

	ListWorkItems(ctx context.Context, filter WorkItemFilter) ([]WorkItem, int, error)
	GetWorkItem(ctx context.Context, orgID, idOrKey string) (*WorkItem, error)
	CreateWorkItem(ctx context.Context, p CreateWorkItemParams) (*WorkItem, error)
	UpdateWorkItem(ctx context.Context, p UpdateWorkItemParams) (*WorkItem, error)
	GetWorkItemHistory(ctx context.Context, orgID, workItemID string) ([]HistoryEntry, error)
	GetAvailableTransitions(ctx context.Context, orgID, workItemID string) ([]WorkflowTransition, error)
	TransitionWorkItem(ctx context.Context, orgID, actorID, workItemID, toStatusID, comment string, version int) (*WorkItem, error)

	ListComments(ctx context.Context, orgID, workItemID string) ([]Comment, error)
	CreateComment(ctx context.Context, orgID, actorID, workItemID, body string, isInternal bool) (*Comment, error)

	ListBoards(ctx context.Context, orgID, projectID string) ([]Board, error)
	GetBoard(ctx context.Context, orgID, boardID string) (*Board, error)
	GetBoardItems(ctx context.Context, orgID, boardID string) ([]WorkItem, error)
	MoveBoardItem(ctx context.Context, orgID, actorID, boardID, workItemID, targetColumnID string, targetPos float64, version int) (*WorkItem, error)

	GetDashboardSummary(ctx context.Context, orgID string) (*DashboardSummary, error)
	GetDashboardActivity(ctx context.Context, orgID string, limit int) ([]ActivityEntry, error)
	GetProjectProgress(ctx context.Context, orgID string) ([]ProjectProgressRow, error)
	Search(ctx context.Context, orgID, query string) (*SearchResult, error)

	ListNotifications(ctx context.Context, orgID, userID string, unreadOnly bool) ([]NotificationItem, error)
	MarkNotificationRead(ctx context.Context, orgID, userID, notificationID string) (*NotificationItem, error)

	GetPreferences(ctx context.Context, orgID, userID string) (*UserPreferences, error)
	UpdatePreferences(ctx context.Context, orgID, userID string, p UserPreferences) (*UserPreferences, error)
}
