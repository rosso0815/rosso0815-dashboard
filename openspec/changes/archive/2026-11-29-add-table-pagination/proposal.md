# Proposal

## Why

The reusable admin resource table currently loads and renders every record in a single request, which makes larger resource lists slow to render and difficult to navigate. Server-side pagination will keep list responses bounded while giving users predictable navigation through the complete result set.

## What Changes

- Extend resource list handling to request a page and return the rows plus pagination metadata.
- Read and validate page-related query parameters, applying safe defaults and bounds.
- Render current-page information and accessible previous/next pagination controls that preserve the resource URL.
- Keep existing non-paginated resource handlers and direct `Table` callers working through a compatibility path.
- Add focused coverage for pagination calculations, request navigation, rendering, and invalid or out-of-range pages.

## Capabilities

### New Capabilities

### Modified Capabilities

- `admin-resource-crud`: Resource list behavior gains bounded, server-side pagination while preserving host-owned persistence.

## Impact

The main impact is in `admin.TableConfig`, `admin.ResourceConfig`, `admin.ResourceHandlers`, and the reusable list route in `admin/resource.go`, with presentation changes in `admin/table.templ`. Existing generated templ output may need regeneration, and resource lifecycle tests will need pagination-aware cases. No new external dependency or database framework is required; hosts remain responsible for fetching a requested page.
