import type { LucideIcon } from 'lucide-react';
import {
  Activity,
  AlertTriangle,
  BarChart3,
  Bot,
  Boxes,
  Bug,
  Building2,
  Calendar,
  CheckCircle2,
  Clock,
  Code2,
  Cpu,
  CreditCard,
  DatabaseBackup,
  FileSpreadsheet,
  FileText,
  FlaskConical,
  FolderKanban,
  Gauge,
  GitBranch,
  GitCommitHorizontal,
  GitPullRequest,
  Github,
  HeartPulse,
  HelpCircle,
  Home,
  Inbox,
  KeyRound,
  Kanban,
  Layers,
  LayoutDashboard,
  LifeBuoy,
  ListChecks,
  ListTodo,
  Lock,
  Mail,
  MessageSquare,
  Milestone,
  Network,
  Palette,
  PieChart,
  Plug,
  Receipt,
  Repeat,
  Rocket,
  ScrollText,
  Settings,
  Shield,
  Sparkles,
  Star,
  Trash2,
  TrendingUp,
  UserCheck,
  Users,
  Wallet,
  Webhook,
  Workflow,
  Wrench,
} from 'lucide-react';

export interface NavItem {
  label: string;
  to: string;
  icon: LucideIcon;
  badge?: 'Live' | 'Preview' | 'Planned';
  capability?: string;
}

export interface NavGroup {
  id: string;
  label: string;
  items: NavItem[];
}

export const navigationGroups: NavGroup[] = [
  {
    id: 'home',
    label: 'Home',
    items: [
      { label: 'Overview', to: '/', icon: LayoutDashboard, badge: 'Live', capability: 'dashboard.read' },
      { label: 'Developer View', to: '/dashboards/developer', icon: Code2, badge: 'Live', capability: 'dashboard.read' },
      { label: 'PM View', to: '/dashboards/pm', icon: Gauge, badge: 'Live', capability: 'dashboard.read' },
      { label: 'Client Portal', to: '/client-portal', icon: Building2, badge: 'Preview' },
      { label: 'My Work', to: '/my-work', icon: CheckCircle2, badge: 'Live' },
      { label: 'Inbox', to: '/inbox', icon: Inbox, badge: 'Live' },
      { label: 'Calendar', to: '/calendar', icon: Calendar, badge: 'Preview' },
      { label: 'Recent Activity', to: '/activity', icon: Activity, badge: 'Live' },
      { label: 'Favorites', to: '/favorites', icon: Star, badge: 'Live' },
    ],
  },
  {
    id: 'workspace',
    label: 'Workspace',
    items: [
      { label: 'Projects', to: '/projects', icon: FolderKanban, badge: 'Live' },
      { label: 'All Tasks', to: '/work-items', icon: ListTodo, badge: 'Live' },
      { label: 'Boards', to: '/boards', icon: Kanban, badge: 'Live' },
      { label: 'Backlog', to: '/backlog', icon: Layers, badge: 'Preview' },
      { label: 'Sprints', to: '/sprints', icon: Repeat, badge: 'Preview' },
      { label: 'Milestones', to: '/milestones', icon: Milestone, badge: 'Preview' },
      { label: 'Documents', to: '/documents', icon: FileText, badge: 'Preview' },
    ],
  },
  {
    id: 'planning',
    label: 'Planning',
    items: [
      { label: 'Roadmap', to: '/roadmap', icon: TrendingUp, badge: 'Preview' },
      { label: 'Timeline', to: '/timeline', icon: Clock, badge: 'Preview' },
      { label: 'Dependencies', to: '/dependencies', icon: Network, badge: 'Preview' },
      { label: 'Team Capacity', to: '/capacity', icon: Users, badge: 'Preview' },
      { label: 'Resource Planning', to: '/resources', icon: UserCheck, badge: 'Planned' },
      { label: 'Risk Center', to: '/risks', icon: AlertTriangle, badge: 'Preview' },
    ],
  },
  {
    id: 'engineering',
    label: 'Engineering',
    items: [
      { label: 'Repositories', to: '/engineering/repositories', icon: Github, badge: 'Planned' },
      { label: 'Branches', to: '/engineering/branches', icon: GitBranch, badge: 'Planned' },
      { label: 'Commits', to: '/engineering/commits', icon: GitCommitHorizontal, badge: 'Planned' },
      { label: 'Pull Requests', to: '/engineering/pull-requests', icon: GitPullRequest, badge: 'Planned' },
      { label: 'Builds', to: '/engineering/builds', icon: Wrench, badge: 'Planned' },
      { label: 'Deployments', to: '/engineering/deployments', icon: Rocket, badge: 'Planned' },
      { label: 'Releases', to: '/engineering/releases', icon: Boxes, badge: 'Planned' },
    ],
  },
  {
    id: 'quality',
    label: 'Quality',
    items: [
      { label: 'Bug Center', to: '/bugs', icon: Bug, badge: 'Live' },
      { label: 'Test Cases', to: '/testing/cases', icon: ListChecks, badge: 'Planned' },
      { label: 'Test Runs', to: '/testing/runs', icon: FlaskConical, badge: 'Planned' },
      { label: 'Error Monitoring', to: '/monitoring/errors', icon: HeartPulse, badge: 'Planned' },
    ],
  },
  {
    id: 'intelligence',
    label: 'Intelligence',
    items: [
      { label: 'AI Assistant', to: '/ai/assistant', icon: Bot, badge: 'Preview' },
      { label: 'AI Suggestions', to: '/ai/suggestions', icon: Sparkles, badge: 'Planned' },
      { label: 'Automation', to: '/automation', icon: Workflow, badge: 'Preview' },
    ],
  },
  {
    id: 'business',
    label: 'Business',
    items: [
      { label: 'Clients', to: '/clients', icon: Building2, badge: 'Preview' },
      { label: 'Finance Dashboard', to: '/finance', icon: Wallet, badge: 'Preview' },
      { label: 'Invoices', to: '/finance/invoices', icon: Receipt, badge: 'Planned' },
      { label: 'Subscriptions', to: '/subscriptions', icon: CreditCard, badge: 'Preview' },
    ],
  },
  {
    id: 'people',
    label: 'People',
    items: [
      { label: 'Employees', to: '/employees', icon: Users, badge: 'Live' },
      { label: 'Departments', to: '/people/departments', icon: Building2, badge: 'Live' },
      { label: 'Teams', to: '/people/teams', icon: Users, badge: 'Live' },
      { label: 'Leave Calendar', to: '/leave-calendar', icon: Calendar, badge: 'Planned' },
    ],
  },
  {
    id: 'support',
    label: 'Support',
    items: [
      { label: 'Support Tickets', to: '/support', icon: LifeBuoy, badge: 'Preview' },
      { label: 'Customer Feedback', to: '/support/feedback', icon: MessageSquare, badge: 'Planned' },
    ],
  },
  {
    id: 'reports',
    label: 'Reports',
    items: [
      { label: 'Reports & Analytics', to: '/reports', icon: BarChart3, badge: 'Preview' },
      { label: 'Import & Export', to: '/import-export', icon: FileSpreadsheet, badge: 'Planned' },
      { label: 'UI Showcase', to: '/showcase', icon: Palette, badge: 'Live' },
    ],
  },
  {
    id: 'integrations',
    label: 'Integrations',
    items: [
      { label: 'Integration Center', to: '/integrations', icon: Plug, badge: 'Preview' },
      { label: 'MCP Management', to: '/integrations/mcp', icon: Cpu, badge: 'Planned' },
      { label: 'Email & Alerts', to: '/notifications', icon: Mail, badge: 'Live' },
      { label: 'Webhooks', to: '/integrations/webhooks', icon: Webhook, badge: 'Planned' },
    ],
  },
  {
    id: 'administration',
    label: 'Administration',
    items: [
      { label: 'Org Settings', to: '/settings/organization', icon: Settings, badge: 'Live', capability: 'org.read' },
      { label: 'Roles & RBAC', to: '/admin/roles', icon: Shield, badge: 'Live', capability: 'role.read' },
      { label: 'Field Permissions', to: '/admin/field-permissions', icon: Lock, badge: 'Live', capability: 'role.read' },
      { label: 'Project Roles', to: '/admin/project-roles', icon: UserCheck, badge: 'Live', capability: 'project.read' },
      { label: 'Security Settings', to: '/settings/security', icon: Shield, badge: 'Live' },
      { label: 'Active Devices', to: '/settings/devices', icon: KeyRound, badge: 'Live' },
      { label: 'Audit Logs', to: '/admin/audit-logs', icon: ScrollText, badge: 'Live', capability: 'audit.read' },
      { label: 'Ownership Transfer', to: '/admin/ownership-transfer', icon: KeyRound, badge: 'Live', capability: '*' },
      { label: 'Local Mail Capture', to: '/admin/dev-mail', icon: Mail, badge: 'Live' },
      { label: 'Backup & Restore', to: '/admin/backup', icon: DatabaseBackup, badge: 'Planned', capability: '*' },
      { label: 'Recycle Bin', to: '/admin/recycle-bin', icon: Trash2, badge: 'Planned', capability: '*' },
      { label: 'Diagnostics', to: '/admin/diagnostics', icon: PieChart, badge: 'Live', capability: '*' },
      { label: 'Personal Settings', to: '/settings/profile', icon: KeyRound, badge: 'Live' },
      { label: 'Sign In / Auth', to: '/login', icon: Lock, badge: 'Live' },
      { label: 'Help Center', to: '/help', icon: HelpCircle, badge: 'Live' },
      { label: 'Landing Page', to: '/landing', icon: Home, badge: 'Preview' },
    ],
  },
];

export function canAccessCapability(capabilities: string[], required?: string): boolean {
  if (!required) return true;
  if (capabilities.includes('*')) return true;
  return capabilities.includes(required);
}
