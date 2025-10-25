# Company and Project Management Features

This document outlines the desired features for managing companies and projects within the Yew CLI.

## Company Management

### Create a Company

A new command should be implemented to create a new company. This would likely involve creating a new directory structure to hold company-related information.

**Proposed Command:**

```
yew company create [company_name]
```

### Set a Default Company

The ability to set a default company in the `.yewconfig` file would streamline the user experience. This would prevent the user from having to specify the company for every command.

**Proposed Command:**

```
yew config set default-company [company_name]
```

## Project Management

### Create a Project

A command to create a new project within a company. This would create a subdirectory for the project within the company's directory.

**Proposed Command:**

```
yew project create [project_name]
```

### Add ADRs to a Project

The `yew adr new` command should be updated to associate the ADR with a specific project. This would involve creating the ADR within the project's directory structure.

**Proposed Change:**

The `yew adr new` command should be aware of the current project and create the ADR in the correct location, for example: `MyCompany/MyProject/adr/0001-my-adr.md`.
