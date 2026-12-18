---
name: reed-ui-check
description: Verify visual and responsive UI changes in apps/app (admin dashboard on :3000) and apps/site (landing & docs on :3001) across mobile (390px), tablet (768px), desktop, and Light/Dark themes without exposing real WhatsApp data. Use after editing routes or components in apps/app or apps/site.
---

# reed UI Check

## 1. Run static checks first

Before starting dev servers or opening a browser, confirm typechecking and production builds pass:

```bash
node scripts/run.ts typecheck
node scripts/run.ts build:web
```

## 2. Start isolated local servers

Never use real personal WhatsApp `data/` for UI testing or screenshots. Use a scratch data directory or synthetic/empty data only:

1. Start the Go server on `http://127.0.0.1:8787` (`pnpm run dev:server` or `./bin/reed run` pointing at a scratch config/data dir).
2. Start the target frontend:
   - Admin dashboard (`apps/app`): `pnpm run dev:app` -> `http://127.0.0.1:3000/app` (proxies `/api`, `/mcp`, `/health` to `:8787`)
   - Docs & landing site (`apps/site`): `pnpm run dev:site` -> `http://127.0.0.1:3001`

## 3. Responsive & theme checklist

Load a page once in the browser and resize the viewport rather than reloading repeatedly (repeated full reloads of `/app` open concurrent `/api/admin/events` SSE streams that can saturate browser localhost connection limits).

Check every changed view at:
- **Mobile (`390px` width):** no horizontal overflow, readable action buttons, wrapping status cards and QR panels.
- **Tablet (`768px` width):** clean layout transitions, sidebar/nav alignment, table scrolling.
- **Desktop (`1280px+` width):** virtualized chat lists, bubble corners, inline links, scrollbars, and charts.
- **Light & Dark themes:** verify QR code contrast, chat bubbles, borders, and code blocks in both themes.

## 4. Capture PR evidence

For visible UI changes, capture before and after viewport screenshots (with synthetic data only, no real phone numbers, names, or bearer tokens) and include them in the PR body under `## How I checked`.
