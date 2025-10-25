# Yew CLI

Yew CLI is a command-line tool for managing Architecture Decision Records (ADRs) and chronological project logs.

## Getting Started

### Build the Executable

To build the `yew` executable, navigate to the project root and run:

```bash
go build -o yew.exe
```

### Configuration

The CLI uses a configuration file named `.yewconfig` in your home directory (`~/.yewconfig`). If it doesn't exist, it will be created with default values the first time you run a `yew` command.

Example `.yewconfig`:

```yaml
DefaultCompany: "MyCompany"
DefaultProject: "MainProject"
```

## Usage

All commands should be run with `.\yew.exe` if the executable's directory is not in your system's PATH.

### Architecture Decision Records (ADR)

Create a new Architecture Decision Record:

```bash
.\yew.exe adr new "My Decision Title"
```

This will create a new Markdown file in the `adr/` directory, e.g., `adr/0001-my-decision-title.md`.

### Project Logs

#### Add a Log Entry

Add a new chronological log entry to your project. Logs are stored in `[Company]/[Project]/logs/[ProjectName].md`.

```bash
.\yew.exe log entry "Completed feature X and Y"
```

To add a log entry to a specific project (overriding the default in `.yewconfig`):

```bash
.\yew.exe log entry -p MySpecificProject "Started work on task Z"
```

#### View Project Logs

View the entire log file for a project:

```bash
.\yew.exe show logs
```

To view logs for a specific project (overriding the default):

```bash
.\yew.exe show logs -p MySpecificProject
```

## Project Structure

After using Yew CLI, your project directory might look like this:

```
/your-project-root
  /adr
    0001-initial-architecture.md
    0002-use-postgres-for-database.md
  /MyCompany
    /MainProject
      /logs
        MainProject.md
    /DealFlow
      /logs
        DealFlow.md
  yew.exe
  .yewconfig (in your home directory)
```
