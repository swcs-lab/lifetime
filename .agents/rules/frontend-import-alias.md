# Rule: Mandatory Frontend Import Alias (`@/`)

1. **Always Use `@/` Import Alias**:
   - All imports inside `web/src/` targeting modules across directories (e.g., `components/`, `stores/`, `services/`, `views/`, `routers/`, `composables/`, `utils/`, `types/`) **MUST** use the `@/` alias mapped to `web/src/` (configured in `web/vite.config.ts` and `web/tsconfig.app.json`).
   - Example (Allowed):
     ```ts
     import http from '@/services/http'
     import { useAuthStore } from '@/stores/authStore'
     import StatusBadge from '@/components/StatusBadge.vue'
     ```

2. **Prohibit Deep Relative Parent Imports (`../`)**:
   - Never use parent-directory relative imports (`../`, `../../`, `../../../`) in `web/src/`.
   - Sibling imports in the **same folder** (`./modal.vue`, `./fields.tsx`, `./columns.tsx`, `./types`) may use `./`.

3. **Keep Alias Configuration Intact**:
   - Preserve the `@` alias in `web/vite.config.ts`:
     ```ts
     resolve: {
       alias: {
         '@': fileURLToPath(new URL('./src', import.meta.url)),
       },
     },
     ```
   - Ensure `web/tsconfig.app.json` keeps `"@/*": ["./src/*"]` in `compilerOptions.paths` in sync.
