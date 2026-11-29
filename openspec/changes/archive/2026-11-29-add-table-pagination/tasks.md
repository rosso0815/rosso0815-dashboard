# Tasks

## 1. Define the pagination contract

- [x] 1.1 Add typed page request/result and pagination metadata structures, plus an optional page-aware resource list handler, while preserving the existing `List` callback; verify the package compiles and existing handler tests remain green.
- [x] 1.2 Add focused unit coverage for default page size, positive page parsing, malformed and non-positive values, total-page calculation, and out-of-range clamping; verify the new pagination tests pass.

## 2. Integrate pagination into resource requests

- [x] 2.1 Update the resource list route to select the page-aware handler when configured, parse the page query, pass a bounded request to the host, and retain the legacy list fallback; verify request tests assert page/page-size inputs and invalid-page safety.
- [x] 2.2 Build previous and next URLs from the incoming request while preserving unrelated query parameters and changing only the page value; verify navigation-link tests cover first, middle, last, and single-page results.
- [x] 2.3 Preserve existing list error handling and empty-state behavior for both paginated and legacy handlers; verify the existing resource lifecycle and list-error tests pass unchanged.

## 3. Render and verify pagination controls

- [x] 3.1 Extend `TableConfig` and `admin/table.templ` to render optional page status and accessible previous/next controls without changing non-paginated table output; verify table rendering tests cover enabled, disabled, and omitted controls.
- [x] 3.2 Regenerate `admin/table_templ.go` using the repository's templ generation command and verify generated output is synchronized with `admin/table.templ`.
- [x] 3.3 Run the focused admin test suite and the repository formatter/build checks; verify all tests, formatting, and compilation succeed.
