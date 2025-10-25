# Yew CLI

Yew CLI is a command-line tool for managing Architecture Decision Records (ADRs) and related project activities.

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
.\yew.exe adr "My Decision Title"
```

This will append a new ADR entry to the project's `.md` file, e.g., `MyCompany/MyProject/MyProject.md`.

#### View Project ADRs

View the entire ADR file for a project:

```bash
.\yew.exe show adrs
```

To view ADRs for a specific project (overriding the default):

```bash
.\yew.exe show adrs -p MySpecificProject
```

## Project Structure

After using Yew CLI, your project directory might look like this:

```
/your-project-root
  /MyCompany
    /MainProject
      MainProject.md  # Contains all ADRs for the project
    /TestProject
      TestProject.md
  yew.exe
  .yewconfig (in home directory)
```
