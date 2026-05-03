# task-tracker-cli

A simple command-line task manager written in Go. Tasks are persisted locally in a `tasks.json` file in your working directory.

Project page: https://roadmap.sh/projects/task-tracker

## Requirements

- Go 1.21+

## Installation

```bash
git clone https://github.com/migueteado/task-tracker-cli.git
cd task-tracker-cli
go build -o task-cli .
```

Move the binary somewhere on your `$PATH` to use it from anywhere:

```bash
mv task-cli /usr/local/bin/
```

## Usage

```
task-cli <command> [arguments]
```

### Commands

#### `add` — Add a new task

```bash
task-cli add "Buy groceries"
task-cli add "Fix login bug" --status in-progress
```

#### `update` — Update a task's description

```bash
task-cli update <id> "New description"
task-cli update 3 "Refactor auth module" --status done
```

#### `mark` — Change a task's status

```bash
task-cli mark <id> todo
task-cli mark <id> in-progress
task-cli mark <id> done
```

#### `delete` — Remove a task

```bash
task-cli delete <id>
```

#### `list` — List tasks

```bash
task-cli list                  # all tasks
task-cli list todo             # only todo tasks
task-cli list in-progress      # only in-progress tasks
task-cli list done             # only completed tasks
```

#### `help` — Show available commands

```bash
task-cli help
task-cli help add
task-cli help mark
```

#### `version` — Print the current version

```bash
task-cli version
```

## Task statuses

| Status        | Description               |
| ------------- | ------------------------- |
| `todo`        | Not yet started (default) |
| `in-progress` | Currently being worked on |
| `done`        | Completed                 |

## Example session

```bash
$ task-cli add "Write unit tests"
Added: [1] "Write unit tests"

$ task-cli add "Deploy to staging" --status in-progress
Added: [2] "Deploy to staging"

$ task-cli list
Tasks:
   1: [todo] "Write unit tests"
   2: [in-progress] "Deploy to staging"

$ task-cli mark 1 in-progress
Marked: [1] "Write unit tests" as in-progress

$ task-cli update 2 "Deploy to production"
Updated: [2] "Deploy to staging" -> "Deploy to production"

$ task-cli list done
No tasks found with status done

$ task-cli mark 1 done
Marked: [1] "Write unit tests" as done

$ task-cli delete 2
Deleted: [2] "Deploy to production"
```

## Data storage

Tasks are saved to `tasks.json` in the directory where you run `task-cli`. This file is created automatically on first use.
