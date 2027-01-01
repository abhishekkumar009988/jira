import { RouterProvider } from 'react-router-dom';
import { ThemeProvider } from '@/providers/ThemeProvider';
import { QueryProvider } from '@/providers/QueryProvider';
import { ToastProvider } from '@/providers/ToastProvider';
import { RealtimeProvider } from '@/providers/RealtimeProvider';
import { router } from './router';

export function App() {
  return (
    <ThemeProvider>
      <QueryProvider>
        <ToastProvider>
          <RealtimeProvider>
            <RouterProvider router={router} />
          </RealtimeProvider>
        </ToastProvider>
      </QueryProvider>
    </ThemeProvider>
  );
}
