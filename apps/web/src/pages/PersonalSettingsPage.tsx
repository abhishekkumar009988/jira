import { useMutation, useQuery } from '@tanstack/react-query';
import { apiClient } from '@/configuration/env';
import { useTheme } from '@/providers/ThemeProvider';
import { useToast } from '@/providers/ToastProvider';
import { Button, Card, Label, Select, Switch } from '@/components/ui';

export default function PersonalSettingsPage() {
  const { mode, setMode, reducedMotion, setReducedMotion, density, setDensity } = useTheme();
  const { push } = useToast();

  const prefsQ = useQuery({
    queryKey: ['preferences'],
    queryFn: ({ signal }) => apiClient.getPreferences({ signal }).then((r) => r.data),
  });

  const saveMutation = useMutation({
    mutationFn: () =>
      apiClient.updatePreferences({
        theme: mode,
        reducedMotion,
        density,
        locale: prefsQ.data?.locale ?? 'en',
      }),
    onSuccess: () => push('Preferences saved to PostgreSQL', { tone: 'success' }),
    onError: (err) => push('Could not save preferences', { description: err instanceof Error ? err.message : 'Error', tone: 'critical' }),
  });

  return (
    <div className="mx-auto max-w-2xl space-y-6">
      <div>
        <h1 className="text-[28px] font-semibold tracking-tight text-fg leading-tight">Personal Settings</h1>
        <p className="mt-1 text-sm text-fg-muted">Theme, accessibility, and typography preferences saved locally and synced to the API.</p>
      </div>

      <Card className="space-y-5 p-5">
        <div className="grid gap-4 sm:grid-cols-2">
          <div>
            <Label htmlFor="pref-theme">Theme</Label>
            <Select id="pref-theme" value={mode} onChange={(e) => setMode(e.target.value as typeof mode)}>
              <option value="light">Light</option>
              <option value="dark">Dark</option>
              <option value="system">System</option>
            </Select>
          </div>
          <div>
            <Label htmlFor="pref-density">Table Density</Label>
            <Select id="pref-density" value={density} onChange={(e) => setDensity(e.target.value as typeof density)}>
              <option value="comfortable">Comfortable</option>
              <option value="compact">Compact</option>
            </Select>
          </div>
        </div>

        <div className="flex items-center justify-between rounded-lg border border-border p-3.5">
          <div>
            <p className="text-sm font-medium text-fg">Reduced Motion</p>
            <p className="text-xs text-fg-muted">Minimizes transitions and animations throughout the workspace.</p>
          </div>
          <Switch
            checked={reducedMotion === 'reduce'}
            onChange={(on) => setReducedMotion(on ? 'reduce' : 'no-preference')}
            label="Toggle reduced motion"
          />
        </div>

        <div className="flex justify-end">
          <Button loading={saveMutation.isPending} onClick={() => saveMutation.mutate()}>
            Save to database
          </Button>
        </div>
      </Card>

      <Card className="space-y-3 p-5">
        <h2 className="text-base font-semibold text-fg">Multilingual Font Verification (Locally Bundled)</h2>
        <p className="text-sm text-fg-secondary" lang="en">
          English (Inter): ProjectOS tracks bugs, milestones, and verified releases clearly.
        </p>
        <p className="text-sm text-fg-secondary" lang="hi">
          हिन्दी (Noto Sans Devanagari): प्रोजेक्ट स्टेटस, बग ट्रैकिंग और सुरक्षित दस्तावेज़ समीक्षा।
        </p>
        <p className="text-sm text-fg-secondary" lang="pa">
          ਪੰਜਾਬੀ (Noto Sans Gurmukhi): ਪ੍ਰੋਜੈਕਟ ਸਥਿਤੀ, ਬੱਗ ਟਰੈਕਿੰਗ ਅਤੇ ਸੁਰੱਖਿਅਤ ਦਸਤਾਵੇਜ਼ ਜਾਂਚ।
        </p>
        <p className="font-mono text-xs text-fg-muted">
          JetBrains Mono: STAR-501 · 100,000 rows · p95 &lt; 300ms target · v0.2.0
        </p>
      </Card>
    </div>
  );
}
