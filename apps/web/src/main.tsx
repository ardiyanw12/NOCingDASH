/// <reference types="vite/client" />

import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import './style.css'

function App() {
  return (
    <main className="shell" aria-labelledby="page-title">
      <header className="brand">
        <div className="brand-mark" aria-hidden="true">N</div>
        <div>
          <p className="eyebrow">Network operations</p>
          <h1 id="page-title">NOCingDASH</h1>
        </div>
      </header>
      <section className="welcome" aria-labelledby="welcome-title">
        <p className="eyebrow">Control plane</p>
        <h2 id="welcome-title">Network overview</h2>
        <p className="muted">Foundation workspace. Connect verified network data in later phases.</p>
      </section>
      <footer className="status-line"><span className="status-dot" aria-hidden="true" />Foundation shell ready</footer>
    </main>
  )
}

const rootElement = document.getElementById('root')
if (!rootElement) throw new Error('Missing application root element')

createRoot(rootElement).render(
  <StrictMode>
    <App />
  </StrictMode>,
)
