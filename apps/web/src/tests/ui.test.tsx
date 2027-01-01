import { describe, expect, it } from 'vitest';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { Badge, Button, Switch, Alert, Input, FieldError, Modal, Tabs, EmptyState, ErrorState } from '@/components/ui';
import { canAccessCapability } from '@/configuration/navigation';

describe('ProjectOS UI primitives & accessibility', () => {
  it('renders Button loading and disabled states with aria-busy', () => {
    render(<Button loading>Saving</Button>);
    const btn = screen.getByRole('button', { name: /saving/i });
    expect(btn).toBeDisabled();
    expect(btn).toHaveAttribute('aria-busy', 'true');
  });

  it('toggles accessible Switch state on click', async () => {
    const user = userEvent.setup();
    let value = false;
    const { rerender } = render(
      <Switch checked={value} onChange={(next) => { value = next; }} label="Reduced motion" />,
    );
    const sw = screen.getByRole('switch', { name: /reduced motion/i });
    expect(sw).toHaveAttribute('aria-checked', 'false');
    await user.click(sw);
    expect(value).toBe(true);
    rerender(<Switch checked={value} onChange={() => undefined} label="Reduced motion" />);
    expect(sw).toHaveAttribute('aria-checked', 'true');
  });

  it('marks invalid Input with aria-invalid and announces FieldError as alert', () => {
    render(
      <>
        <Input aria-label="Project Key" error="Invalid key" />
        <FieldError message="Project key must start with a letter." />
      </>,
    );
    expect(screen.getByLabelText('Project Key')).toHaveAttribute('aria-invalid', 'true');
    expect(screen.getByRole('alert')).toHaveTextContent(/start with a letter/i);
  });

  it('supports Modal Escape close and dialog ARIA semantics', async () => {
    const user = userEvent.setup();
    let closed = false;
    render(
      <Modal open onClose={() => { closed = true; }} title="Create Project">
        <p>Form content</p>
      </Modal>,
    );
    expect(screen.getByRole('dialog')).toHaveAttribute('aria-modal', 'true');
    await user.keyboard('{Escape}');
    expect(closed).toBe(true);
  });

  it('switches Tabs with aria-selected state', async () => {
    const user = userEvent.setup();
    let active = 'details';
    const { rerender } = render(
      <Tabs
        tabs={[
          { id: 'details', label: 'Details' },
          { id: 'comments', label: 'Comments', count: 2 },
        ]}
        active={active}
        onChange={(id) => { active = id; }}
      />,
    );
    await user.click(screen.getByRole('tab', { name: /comments/i }));
    expect(active).toBe('comments');
    rerender(
      <Tabs
        tabs={[
          { id: 'details', label: 'Details' },
          { id: 'comments', label: 'Comments', count: 2 },
        ]}
        active={active}
        onChange={() => undefined}
      />,
    );
    expect(screen.getByRole('tab', { name: /comments/i })).toHaveAttribute('aria-selected', 'true');
  });

  it('renders EmptyState and ErrorState retry action', async () => {
    const user = userEvent.setup();
    let retried = false;
    render(
      <>
        <EmptyState title="No tasks" description="Create one to begin." />
        <ErrorState message="API offline" onRetry={() => { retried = true; }} />
      </>,
    );
    expect(screen.getByText('No tasks')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: /retry request/i }));
    expect(retried).toBe(true);
  });

  it('renders semantic Alert and Badge roles', () => {
    render(
      <>
        <Alert tone="critical" title="Conflict">Draft preserved.</Alert>
        <Badge tone="warning">Preview</Badge>
      </>,
    );
    expect(screen.getByRole('alert')).toHaveTextContent('Conflict');
    expect(screen.getByText('Preview')).toBeInTheDocument();
  });

  it('enforces capability visibility helper', () => {
    expect(canAccessCapability(['*'], 'admin.only')).toBe(true);
    expect(canAccessCapability(['dashboard.read'], '*')).toBe(false);
    expect(canAccessCapability(['dashboard.read'], 'dashboard.read')).toBe(true);
    expect(canAccessCapability(['dashboard.read'], undefined)).toBe(true);
  });
});
