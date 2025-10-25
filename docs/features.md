# Yew CLI Features

This document outlines the currently implemented features of the Yew CLI.

## Managing Architecture Decision Records (ADRs)

The `adr` command helps you manage your Architecture Decision Records (ADRs).

### `yew adr new [title]`

This command creates a new ADR with the specified title. It generates a new markdown file in the `adr` directory, prefixed with a sequential number and a slugified version of the title.

**Example:**

```
yew adr new "Use PostgreSQL for the database"
```

This will create a file like `adr/0002-use-postgresql-for-the-database.md`.

## Managing Project Logs

The `log` and `show` commands help you manage chronological logs for your projects.

### `yew log entry [message]`

This command adds a new entry to the log file of a project. The log entry is automatically timestamped.

By default, the command uses the `DefaultCompany` and `DefaultProject` settings from your `.yewconfig` file to determine where to store the log. You can override the project with the `--project` or `-p` flag.

**Example:**

```
yew log entry "Deployed version 1.1 to production"
```

This will add a new log entry to the `MyCompany/MainProject/logs/MainProject.md` file (assuming the default settings).

### `yew show logs`

This command displays the contents of a project's log file.

Like the `log entry` command, it uses the default company and project from your `.yewconfig` file, which can be overridden with the `--project` or `-p` flag.

**Example:**

```
yew show logs -p TestProject
```

This will display the contents of the `MyCompany/TestProject/logs/TestProject.md` file.
