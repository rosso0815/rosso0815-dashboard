# Design

## Context

The current list route calls a zero-argument `List` handler, loads every row, and passes those rows directly to `Table`. The reusable table has no pagination state, while resource URLs already provide a stable base path for navigation. See `proposal.md` for the motivation and `specs/admin-resource-crud/spec.md` for the behavior contract.

## Goals / Non-Goals

**Goals:**

- Add a typed server-side page request/result boundary between the resource route and host persistence.
- Keep page parsing, bounds handling, and URL generation deterministic and testable.
- Render pagination using the existing server-rendered HTML and Bootstrap styles.
- Preserve existing direct table rendering and existing non-paginated resource integrations where practical.

**Non-Goals:**

- Client-side fetching, JavaScript pagination, filtering, sorting, or infinite scrolling.
- Choosing a database-specific pagination query or requiring a persistence framework.
- Changing create, edit, delete, or form behavior.

## Decisions

### Use an optional paginated handler alongside the existing list handler

Add a page-aware handler contract that receives a page number and page size and returns rows with total-count metadata. `RegisterResource` uses it when configured, while the existing `List` callback remains a compatibility path for small or legacy resources. This avoids forcing every current host to migrate at once; replacing `List` outright would be cleaner but would unnecessarily break existing integrations.

### Put pagination state in table configuration

Represent page number, page size, total count, and previous/next URLs in `TableConfig` (or an equivalent typed pagination value), so `Table` remains reusable and does not know about HTTP requests. The resource route owns query parsing and URL construction; the template only renders supplied state.

### Normalize invalid pages to a safe valid page

Parse the page query as a positive integer, default missing or malformed values to page one, and clamp requests beyond the last page to the last available page when a total count is known. A redirect is avoided so the response remains useful for direct links and does not add another request.

### Preserve unrelated query parameters

Build adjacent-page links from the incoming request URL and replace only the page parameter. This keeps future filters or host-defined query parameters intact without making them part of the pagination API.

## Risks / Trade-offs

- [Risk] Legacy `List` handlers still load all rows and therefore cannot improve large datasets → Mitigation: document the page-aware handler as the scalable path and retain compatibility only for existing integrations.
- [Risk] A stale total count can make the requested page empty → Mitigation: clamp using the reported metadata and render the existing empty state when the host returns no rows.
- [Risk] Adding pagination fields can complicate direct `Table` callers → Mitigation: make pagination optional and keep the current no-pagination rendering as the default.

## Migration Plan

1. Add the page request/result types and optional handler contract without removing `List`.
2. Update the resource list route and table component, then regenerate templated Go output.
3. Migrate large host resources to the page-aware handler; existing resources continue using `List`.
4. Roll back by disabling the optional page-aware handler path and retaining the legacy list route.
