import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { createBrowserRouter, RouterProvider } from 'react-router'
import '@fontsource-variable/geist'
import './index.css'
import i18n, { loadLanguage } from '@/i18n'
import { Providers } from '@/app/providers'
import { routes } from '@/app/routes'

const router = createBrowserRouter(routes)

// Render once the detected language is loaded, so a Russian or English
// visitor never sees a flash of Uzbek. A failed load falls back to Uzbek.
void loadLanguage(i18n.language)
  .catch(() => undefined)
  .then(() => {
    createRoot(document.getElementById('root')!).render(
      <StrictMode>
        <Providers>
          <RouterProvider router={router} />
        </Providers>
      </StrictMode>,
    )
  })
