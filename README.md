# Task Manager

A personal task manager for organising tasks, projects, and recurring responsibilities in a structured way.

This project is being developed to manage my own tasks in one central place and to shape the feature set around my personal workflow. Instead of relying entirely on generic tools, I want to build an application where I control the architecture, data model, and functionality.

> **Status:** This project is currently under active development.

## Motivation

Tasks often come from different areas, projects, and contexts. As the number of tasks grows, it becomes increasingly difficult to keep track of priorities, dependencies, and progress.

This task manager is intended to become more than a simple to-do list. Its long-term purpose is to help with:

* capturing tasks in one central place
* making priorities visible
* breaking larger goals into smaller steps
* assigning tasks to projects and areas of life
* managing deadlines and recurring responsibilities
* tracking progress over time
* identifying the next meaningful action
* reviewing completed and outstanding work

The application is initially being built for my own use. This allows features to evolve from a real workflow rather than from hypothetical requirements.

## Current Features

The first version focuses on the basic management of tasks.

* [ ] Create a task
* [ ] List all tasks
* [ ] View a task by ID
* [ ] Update a task
* [ ] Delete a task
* [ ] Mark a task as completed
* [ ] Manage task status
* [ ] Validate input
* [ ] Handle errors clearly

## Planned Features

### Task Management

* title and detailed description
* status
* priority
* due date
* start date
* tags
* notes
* subtasks
* dependencies between tasks
* recurring tasks
* reminders
* archiving
* search and filtering

### Projects and Areas

Tasks should eventually be organised by projects and personal areas.

Possible areas include:

* work
* personal projects
* learning
* administration
* health
* finances
* household

Planned functionality includes:

* creating and managing projects
* assigning tasks to projects
* tracking project progress
* defining milestones
* archiving projects
* filtering tasks by project, area, or context

### Planning and Overview

In the long term, the application should not only store tasks but also support active planning.

Planned features include:

* daily overview
* weekly planning
* overdue tasks
* upcoming deadlines
* priority overview
* backlog
* completed tasks
* activity history
* statistics and reports

## Technical Direction

The application will initially be developed as a compact Go application and expanded step by step.

The first version will intentionally remain simple:

* CRUD operations
* command-line interface
* local storage
* clear separation between application logic and persistence

Later versions may include:

* relational database
* REST API
* web interface
* authentication
* background jobs
* notifications
* event-driven processing
* observability
* containerisation
* automated deployment

## Architecture

The project will initially be built as a modular monolith.

The goal is to keep domain responsibilities clearly separated without introducing distributed systems too early. Once individual components have a clear purpose and a real need for independent deployment or scaling, suitable areas may be extracted into separate services.

Possible future components include:

* Task Management
* Project Management
* Identity and Authentication
* Notifications
* Scheduling
* Analytics
* AI Assistance

## AI Assistance

The task manager may eventually include optional AI-powered features.

Possible use cases include:

* breaking large tasks into subtasks
* improving task descriptions
* suggesting priorities
* creating tasks from natural language
* preparing daily or weekly plans
* summarising open tasks
* identifying blockers and dependencies
* suggesting the next meaningful action

The AI component should act as an assistant. Changes to tasks should remain transparent and should not be applied without control.

## Development Environment

This project is also being developed as part of my transition to a terminal-focused workflow.

I am using and learning:

* Vim for editing
* Git through the terminal
* command-line tools for building, testing, and managing the project

Because I am still becoming more familiar with Vim and this workflow, some files or commits may occasionally contain formatting inconsistencies. These will be cleaned up as the project evolves, and Go source files will gradually be kept consistent using tools such as `gofmt`.

## Project Goals

In addition to its practical purpose, the project provides a real system in which I can apply and deepen technical concepts.

These include:

* idiomatic Go
* robust error handling
* database design
* API design
* automated testing
* software architecture
* security
* Docker
* CI/CD
* deployment
* monitoring and logging
* distributed systems
* microservices
* integration of a Python-based AI service
* terminal-based development with Vim and Git

These topics are not the sole purpose of the application. Technical decisions should be driven by real requirements of the task manager.

## Running the Project Locally

A working Go installation is required.

Check the installed version:

```bash
go version
```

Clone the repository:

```bash
git clone https://github.com/YOUR-USERNAME/task-manager.git
cd task-manager
```

Run the application:

```bash
go run .
```

Run the tests:

```bash
go test ./...
```

Format the Go source files:

```bash
gofmt -w .
```

> Commands and requirements may change as the project evolves.

## Project Structure

The project structure is still evolving.

```text
task-manager/
├── go.mod
├── main.go
├── README.md
└── .gitignore
```

As the project grows, the application will gradually be organised into clearly separated packages and modules.

## Development

The project is developed iteratively. New features should be introduced in small, understandable steps and should preferably come from an actual need.

The rough development path is:

1. basic task CRUD
2. command-line interface
3. local persistence
4. database integration
5. testing and validation
6. HTTP API
7. web interface
8. projects and advanced planning
9. notifications and background jobs
10. deployment and observability
11. optional AI assistance

## Licence

No licence has been selected for this project yet.
