# admin-resource-crud Specification

## Purpose

Defines reusable add, edit, and delete behavior for resource entries managed through the admin dashboard.

## Requirements

### Requirement: Create resource entries
The resource interface SHALL allow a host application to present and submit an entry creation form.

#### Scenario: Valid entry submitted
- **WHEN** a user submits a complete and valid create form
- **THEN** the host application creates the entry and refreshes the resource list

#### Scenario: Invalid entry submitted
- **WHEN** a user submits an entry that fails host validation
- **THEN** the interface remains visible and presents the validation errors

### Requirement: Update resource entries
The resource interface SHALL allow a host application to load and submit changes for an existing entry.

#### Scenario: Existing entry edited
- **WHEN** a user opens an entry and submits valid changed values
- **THEN** the host application updates the entry and refreshes the resource list

#### Scenario: Entry no longer exists
- **WHEN** an edit request targets an entry that cannot be found
- **THEN** the interface reports that the entry is unavailable

### Requirement: Delete resource entries
The resource interface SHALL require confirmation before deleting an entry.

#### Scenario: Delete confirmed
- **WHEN** a user confirms deletion of an existing entry
- **THEN** the host application deletes the entry and removes it from the resource list

#### Scenario: Delete cancelled
- **WHEN** a user cancels deletion
- **THEN** the entry remains unchanged

### Requirement: Paginate resource lists
The resource interface SHALL support server-side pagination for resource list requests, returning only the requested page and enough metadata to navigate the complete result set.

#### Scenario: First page requested
- **WHEN** a user opens a paginated resource list without a page parameter
- **THEN** the interface requests and renders the first page using the configured default page size

#### Scenario: Later page requested
- **WHEN** a user opens a resource list with a valid page parameter
- **THEN** the interface requests and renders that page and provides navigation to adjacent available pages

#### Scenario: Invalid page requested
- **WHEN** a resource list request contains a non-positive, malformed, or out-of-range page value
- **THEN** the interface safely renders a valid page according to the pagination rules and does not invoke the host with an invalid page

#### Scenario: Pagination controls preserve resource context
- **WHEN** a user follows a previous or next page control
- **THEN** the request preserves the resource list path and any unrelated query parameters while changing only the page selection

#### Scenario: Single-page result
- **WHEN** the total result count fits within one page
- **THEN** the interface renders the rows without enabled previous or next navigation controls

### Requirement: Host-owned persistence and validation
The reusable components SHALL expose operations for resource persistence and validation without requiring a specific database or form framework, including a host-owned operation for loading the requested resource page and its total count.

#### Scenario: Host supplies resource handlers
- **WHEN** the host application provides list, create, update, and delete handlers
- **THEN** the reusable interface invokes those handlers for the corresponding operations

#### Scenario: Host supplies paginated list data
- **WHEN** the host application provides a requested page, page size, rows, and total count
- **THEN** the reusable interface renders only those rows and derives pagination controls from the supplied metadata
