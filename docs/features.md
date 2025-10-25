# Yew CLI ADR and Project Management Features

This document outlines the currently implemented features of the Yew CLI, all of which contribute to Architecture Decision Record (ADR) management and overall project organization.

## Architecture Decision Records (ADRs)

The `adr` command specifically helps you manage your Architecture Decision Records (ADRs).

### `yew adr [title]`

This command creates a new ADR entry with the specified title. It appends the ADR to the project's markdown file with sequential numbering.

**Example:**

```
yew adr "Use PostgreSQL for the database"
```

This will append an ADR entry to the project's `.md` file.

### `yew show adrs`

This command displays the contents of a project's ADR file, showing all ADR records.

**Example:**

```
yew show adrs -p TestProject
```

This will display the contents of the `MyCompany/TestProject/TestProject.md` file.
