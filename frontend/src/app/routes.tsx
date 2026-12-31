import type { RouteObject } from 'react-router'
import { RootLayout } from '@/components/layout/root-layout'
import { ComingSoonPage } from '@/pages/coming-soon-page'
import { HomePage } from '@/pages/home/home-page'
import { NotFoundPage } from '@/pages/not-found-page'

export const routes: RouteObject[] = [
  {
    element: <RootLayout />,
    children: [
      { index: true, element: <HomePage /> },
      { path: 'lost', element: <ComingSoonPage title="Yo‘qolgan buyumlar" phase="Phase 2" /> },
      { path: 'found', element: <ComingSoonPage title="Topilgan buyumlar" phase="Phase 2" /> },
      { path: 'post', element: <ComingSoonPage title="E’lon berish" phase="Phase 2" /> },
      { path: 'login', element: <ComingSoonPage title="Kirish" phase="Phase 1" /> },
      { path: '*', element: <NotFoundPage /> },
    ],
  },
]
