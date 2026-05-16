import { Component } from '@angular/core';
import { RouterOutlet } from '@angular/router';

@Component({
  selector: 'app-root',
  standalone: true,
  imports: [RouterOutlet],
  template: `
    <div class="app-shell">
      <!-- Navigation Bar -->
      <header class="app-header">
        <div class="container header-inner">
          <div class="logo">
            <svg class="logo-icon" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round">
              <path d="M9 11l3 3L22 4"/>
              <path d="M21 12v7a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h11"/>
            </svg>
            <span class="logo-text">Task Manager</span>
          </div>
        </div>
      </header>

      <!-- Main content -->
      <main class="app-main">
        <div class="container">
          <router-outlet></router-outlet>
        </div>
      </main>
    </div>
  `,
  styles: [`
    .app-shell {
      display: flex;
      flex-direction: column;
      min-height: 100vh;
    }

    /* ── Header ─────────────────────────────────── */
    .app-header {
      position: sticky;
      top: 0;
      z-index: 100;
      background: #FFFFFF;
      border-bottom: 1px solid var(--color-border);
      box-shadow: 0 1px 3px rgba(0, 0, 0, 0.04);
    }
    .header-inner {
      display: flex;
      align-items: center;
      height: 56px;
    }

    /* Logo */
    .logo {
      display: flex;
      align-items: center;
      gap: 0.5rem;
    }
    .logo-icon {
      color: var(--color-primary);
    }
    .logo-text {
      font-size: 1.125rem;
      font-weight: 700;
      color: var(--color-text);
      letter-spacing: -0.01em;
    }

    /* ── Main ───────────────────────────────────── */
    .app-main {
      flex: 1;
      padding: var(--space-xl) 0 var(--space-2xl) 0;
    }
  `]
})
export class AppComponent {}
