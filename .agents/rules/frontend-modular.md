# Rule: Frontend Modular Architecture (`web/`)

1. **Stack**:
   - Vue 3 (`<script setup lang="ts">`), TypeScript, Vite, Tailwind CSS v4, Vue Router, Pinia.

2. **Directory Structure (`web/src/`)**:
   - `views/<feature>/`: Page components (`<Feature>.vue`, `modal.vue` when modals exist, `router.ts`).
   - `services/`: `http.ts` client and `<feature>.service.ts` API modules.
   - `stores/`: Pinia stores (`authStore.ts`, `monitorStore.ts`, `themeStore.ts`).
   - `components/`: Reusable UI primitives (status pills, uptime bars, latency charts, confirmation modals).
   - `routers/`: Aggregates module routes.

3. **UI/UX Rules**:
   - **No Native Dialogs**: Never use `window.alert()`, `window.confirm()`, or `window.prompt()`.
   - **Responsive & Fast**: Keep bundle size minimal so the embedded Go binary stays small.
