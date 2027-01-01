import { useState } from 'react';
import { Alert, Avatar, Badge, Button, Card, EmptyState, Input, Label, ProgressBar, Select, Switch, Tabs, Textarea } from '@/components/ui';
import { PriorityBadge, ProjectStatusBadge, RiskBadge } from '@/components/app/StatusBadges';

export default function ShowcasePage() {
  const [tab, setTab] = useState('buttons');
  const [checked, setChecked] = useState(true);

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-[28px] font-semibold tracking-tight text-fg leading-tight">Design System &amp; Component Showcase</h1>
        <p className="mt-1 text-sm text-fg-muted">
          Development-only reference showcasing ProjectOS tokens, states, WCAG 2.2 AA contrast, and multilingual typography.
        </p>
      </div>

      <Tabs
        tabs={[
          { id: 'buttons', label: 'Controls & States' },
          { id: 'feedback', label: 'Feedback & Badges' },
          { id: 'type', label: 'Typography & Scripts' },
        ]}
        active={tab}
        onChange={setTab}
      />

      {tab === 'buttons' ? (
        <div className="grid gap-4 lg:grid-cols-2">
          <Card className="space-y-4 p-5">
            <h2 className="text-base font-semibold">Buttons</h2>
            <div className="flex flex-wrap gap-2">
              <Button variant="primary">Primary</Button>
              <Button variant="secondary">Secondary</Button>
              <Button variant="outline">Outline</Button>
              <Button variant="ghost">Ghost</Button>
              <Button variant="danger">Danger</Button>
              <Button loading>Loading</Button>
              <Button disabled>Disabled</Button>
            </div>
            <div className="flex items-center gap-3 pt-2">
              <Switch checked={checked} onChange={setChecked} label="Demo switch" />
              <span className="text-sm text-fg-secondary">Switch state: {checked ? 'On' : 'Off'}</span>
            </div>
          </Card>

          <Card className="space-y-3 p-5">
            <h2 className="text-base font-semibold">Inputs</h2>
            <div>
              <Label htmlFor="sc-in">Standard Input</Label>
              <Input id="sc-in" placeholder="Enter summary…" />
            </div>
            <div>
              <Label htmlFor="sc-err">Error State</Label>
              <Input id="sc-err" defaultValue="bad-key!" error="Invalid key format" />
            </div>
            <div>
              <Label htmlFor="sc-sel">Select</Label>
              <Select id="sc-sel">
                <option>Option A</option>
                <option>Option B</option>
              </Select>
            </div>
            <Textarea placeholder="Description textarea…" />
          </Card>
        </div>
      ) : null}

      {tab === 'feedback' ? (
        <div className="space-y-4">
          <Card className="flex flex-wrap items-center gap-2 p-5">
            <Badge tone="neutral">Neutral</Badge>
            <Badge tone="primary">Primary</Badge>
            <Badge tone="success">Success</Badge>
            <Badge tone="warning">Warning</Badge>
            <Badge tone="critical">Critical</Badge>
            <Badge tone="info">Info</Badge>
            <PriorityBadge priority="critical" />
            <ProjectStatusBadge status="at_risk" />
            <RiskBadge level="high" />
            <Avatar name="Arjun Mehta" size="sm" />
            <Avatar name="Simran Gill" size="md" />
          </Card>
          <div className="grid gap-3 md:grid-cols-2">
            <Alert tone="info" title="Informational">Connected to PostgreSQL 17 development cluster.</Alert>
            <Alert tone="success" title="Success">All 29 WCAG 2.2 AA contrast checks pass.</Alert>
            <Alert tone="warning" title="Warning">AI provider is disabled by default.</Alert>
            <Alert tone="critical" title="Conflict">Version mismatch preserved local draft.</Alert>
          </div>
          <Card className="space-y-3 p-5">
            <ProgressBar value={74} tone="primary" label="Demo progress" />
            <ProgressBar value={100} tone="success" label="Complete progress" />
            <ProgressBar value={45} tone="warning" label="At risk progress" />
          </Card>
          <EmptyState title="Empty state example" description="Used cleanly whenever a filtered view has zero database records." />
        </div>
      ) : null}

      {tab === 'type' ? (
        <Card className="space-y-3 p-5">
          <p className="text-[40px] font-bold leading-[48px]">Display Heading 40/48</p>
          <p className="text-[30px] font-semibold leading-[38px]">Page Heading 30/38</p>
          <p className="text-[24px] font-semibold leading-[32px]">Section Heading 24/32</p>
          <p className="text-[20px] font-semibold leading-[28px]">Subheading 20/28</p>
          <p className="text-base">Body Large 16/24 — Tabular numbers: <span className="tabular-nums font-semibold">₹12,48,500 · 84.5%</span></p>
          <p className="text-sm" lang="hi">हिन्दी: परियोजना प्रबंधन, कार्य सूची, और स्वचालित प्रगति ट्रैकिंग।</p>
          <p className="text-sm" lang="pa">ਪੰਜਾਬੀ: ਪ੍ਰੋਜੈਕਟ ਪ੍ਰਬੰਧਨ, ਕਾਰਜ ਸੂਚੀ ਅਤੇ ਰਿਪੋਰਟਾਂ।</p>
          <p className="font-mono text-xs text-fg-muted">JetBrains Mono: GET /api/v1/work-items?projectId=STAR → 200 OK (18ms)</p>
        </Card>
      ) : null}
    </div>
  );
}
