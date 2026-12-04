---
trigger: glob
globs: apps/web/**, apps/backoffice/**
---

# Ban Middle Dot (`·`) in Frontend

Never use the middle dot character (`·`, Unicode `U+00B7`) anywhere in frontend source files (`apps/web/src/**`, `apps/backoffice/src/**`), including copy, page titles, badges, banners, separators, or templates.

Use clean editorial alternatives instead:
- `//` for technical/editorial kickers and marquee loops
- `/` or `—` for inline metadata and titles
- CSS `gap` / layout spacing where visual separation is enough
