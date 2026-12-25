// Package main provides the cm (course management) command-line tool for QuickFeed.
//
// The cm tool helps instructors manage course repositories, assignments, and
// student repositories for courses using the QuickFeed system. It provides
// commands for initializing course environments, managing repositories,
// generating documentation, and maintaining course materials.
//
// # Installation
//
// To install the cm tool:
//
//	go install github.com/quickfeed/cm@latest
//
// # Usage
//
// The general usage pattern is:
//
//	cm <command> [options]
//
// # Common Workflows
//
// Setting up a new course:
//
//	cm init-env -year 2025 -course dat520 -course-name "Distributed Systems"
//	cm init-repos
//	cm init-justfile
//
// Managing student repositories:
//
//	cm list-repos
//	cm clone-repo -repo username-labs
//	cm clone-all-repos
//
// Generating course materials:
//
//	cm gen-readme -labs all
//	cm gen-tests -labs "lab1 lab2"
//
// Generating and syncing course materials to the per-year repositories:
//
//	cm sync -assignments lab1 lab2
//	cm sync -tests lab1 lab2
//	cm sync -website
//	cm sync -dry-run -assignments -tests all
//
// The -labs flag selects active labs, that is, top-level directories with an
// assignment.json file. The special name "all" selects every active lab.
// Hidden directories, such as a local archive of old labs, are never searched.
//
// # Commands
//
// Use 'cm help' to see all available commands, or 'cm help <command>' for
// detailed help on a specific command.
//
// # Environment Variables
//
// The tool uses environment variables stored in a .env file in the repository
// root. These are typically set up using the 'cm init-env' command:
//
//	YEAR - Course year (e.g., 2025)
//	COURSE - Course code (e.g., dat520)
//	COURSE_NAME - Course name (e.g., "Distributed Systems")
//	COURSE_ORG - GitHub organization (defaults to COURSE-YEAR)
//	WEBSITE_REPO - Website repository name (defaults to COURSE.github.io)
//	BOT_USER - Help bot username (defaults to "helpbot")
//	DISCORD_JOIN_URL - Discord server join URL (optional)
//	LAB_PATTERN - Glob pattern for names of active labs, e.g., "[1-9]*" (optional)
//
// # Repository Structure
//
// The tool expects a specific repository structure:
//
//	<parent>/
//	├── <course-repo>/            # Main course repository
//	│   ├── .env                  # Environment variables
//	│   ├── .rsync-filter-<repo>  # Files to sync to assignments, tests, and website
//	│   ├── <lab>/                # Lab with assignment.json, handout, solution, and tests
//	│   └── website/              # Course website content
//	└── <year>/                   # Per-year repositories
//	    ├── assignments/          # Published assignments
//	    ├── tests/                # Published tests
//	    ├── website/              # Published website (e.g., dat520.github.io)
//	    └── student-repos/        # Cloned student repositories
//
// For more information, see the QuickFeed documentation.
package main
