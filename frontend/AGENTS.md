# Frontend Guidelines

## Structure

This Next.js and React application uses `app/` for routes, including the root layout and home page. Place route components alongside their routes and static assets in `public/` when needed.

## Development and Verification

Run these commands from `frontend/`:

- `npm ci` installs dependencies from the lockfile.
- `npm run dev` starts the development server.
- `npm run build` creates a production build, and `npm run start` serves it.
- `npx tsc --noEmit` checks TypeScript types.

No frontend test framework or coverage threshold is configured. For changes, run the type check and production build, and document any manual verification.

## Style

Use two-space indentation in TypeScript and TSX, matching existing components. Name React components in PascalCase and follow Next.js file conventions such as `page.tsx` and `layout.tsx`. TypeScript strict mode is enabled. No lint or formatting script is currently configured.
