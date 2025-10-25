# Yew CLI Overview

Yew CLI is a command-line interface tool built in Go that facilitates the management of Architecture Decision Records (ADRs) and related project activities. It provides a structured way to document architectural decisions and organize work by company and project hierarchies.

## Key Features

### Architecture Decision Records (ADRs)
- Create new ADR documents with sequential numbering and slugified titles
- Store ADRs in a dedicated `adr/` directory
- Template-based generation for consistent formatting
- Hierarchical organization by company and project

### Project Management
- Company and project structure for organizing ADRs
- Configurable default company and project settings
- Override project selection per command

## Project Structure

The tool creates and manages the following directory structure:

```
/your-project-root
  /adr
    0001-initial-architecture.md
    0002-use-postgres-for-database.md
  /MyCompany
    /MainProject
    /TestProject
  yew.exe
  .yewconfig (in home directory)
```

## Technology Stack

- **Language**: Go 1.25.3
- **CLI Framework**: Cobra for command structure
- **Configuration**: Viper for config management
- **Installation**: WiX-based installer for Windows

## Configuration

Uses a YAML configuration file `.yewconfig` in the user's home directory with settings for:
- DefaultCompany
- DefaultProject

## Commands

- `yew adr [title]` - Create a new ADR
- `yew show adrs` - Display project ADRs
- `yew config set company/project` - Set defaults
- `yew add company/project` - Create companies and projects

This tool is designed to be lightweight, cross-platform (currently Windows-focused), and easy to integrate into development workflows for comprehensive ADR management.