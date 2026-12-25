# Course Management Tool

`cm` helps teaching staff manage [QuickFeed](https://github.com/quickfeed/quickfeed) courses.
Everything is kept in one private course repository: handouts, solutions, tests, and the website.
`cm` generates the derived files and syncs the right parts to the repositories used by students and QuickFeed.

```text
dat520/                       # course repository
├── .env                      # course settings
├── .rsync-filter-<repo>      # files to sync to each repository
├── lab1/
│   ├── assignment.json
│   ├── readme_tmpl.md        # README.md is generated from this
│   ├── hello.go              # handout, with //go:build !solution
│   ├── hello_sol.go          # solution, with //go:build solution
│   └── hello_qf_test.go      # QuickFeed tests
└── website/
2026/                         # per-year repositories
├── assignments/
├── tests/
├── website/
└── student-repos/
```

## Setup

You need Go, `rsync`, the [GitHub CLI](https://cli.github.com), and SSH access to GitHub.
In the course repository, run:

```sh
go mod init dat520  # unless there is a go.mod file
go mod init -modfile=tools.mod cm
go get -tool -modfile=tools.mod github.com/quickfeed/cm
alias cm="go tool -modfile=tools.mod cm"

cm init-env -year 2026 -course dat520 -course-name "Distributed Systems"
cm init-repos
cm init-justfile    # optional
```

This pins the version of `cm` in `tools.mod`; commit it along with `.env`.
`init-repos` sets up the per-year repositories locally, with the course's GitHub organization as remote.

### Settings

| Variable in `.env` | Description                                      | Default             |
| ------------------ | ------------------------------------------------ | ------------------- |
| `YEAR`             | Course year                                      | required            |
| `COURSE`           | Course code                                      | required            |
| `COURSE_NAME`      | Course name                                      | required            |
| `COURSE_ORG`       | GitHub organization                              | `$COURSE-$YEAR`     |
| `WEBSITE_REPO`     | Website repository in the `$COURSE` organization | `$COURSE.github.io` |
| `BOT_USER`         | Help bot username                                | `helpbot`           |
| `DISCORD_JOIN_URL` | Discord invitation                               |                     |
| `LAB_PATTERN`      | Names of active labs, e.g., `[1-9]*`             | `*`                 |

Variables that are already set in the environment take precedence over `.env`.

## Publishing labs and website

```sh
cm sync -dry-run -assignments -tests lab1   # show what would be synced
cm sync -assignments lab1 lab2
cm sync -tests all
cm sync -website
```

| Repository    | Generated before syncing               | Changed after syncing                        |
| ------------- | -------------------------------------- | -------------------------------------------- |
| `assignments` | `README.md`                            | Placeholders replaced, solution tags removed |
| `tests`       | Linter tests, main tests, `tests.json` |                                              |
| `website`     | `lab-plan.md`                          | Placeholders replaced                        |

- A lab is a top-level directory with an `assignment.json` file; `all` selects every active lab.
- The generated tests use QuickFeed's kit; run `go get github.com/quickfeed/quickfeed/kit` once to add it.
- Nothing is synced if a lab is unknown or its tests don't compile. Other labs are left untouched.
- `cm` doesn't commit. Review, commit, and push from the per-year repository.
- Use `-no-gen` to skip the generators.
- `Justfile.student` and `.pull_request_template.md`, if present, are copied to `Justfile` and `.github/pull_request_template.md` in `assignments`.

These placeholders can be used in Markdown and HTML files:
`COURSE_CODE`, `COURSE_NAME`, `COURSE_ORG`, `WEBSITE_REPO`, `BOT_USER`, and `DISCORD_JOIN_URL`.

### Filter files

`.rsync-filter-assignments`, `.rsync-filter-tests`, and `.rsync-filter-website` select the files to sync, using rsync's [filter rules](https://download.samba.org/pub/rsync/rsync.1#FILTER_RULES).
They are required, since a missing rule could publish solutions.
For example, `.rsync-filter-assignments` could be:

```text
- .*
- *_sol.*
- *_sol_test.go
- *_qf_test.go
- readme_tmpl.md
- tests.json
- /Justfile*
- /tools.*
- /website/
```

Don't add rules for selecting labs; `cm sync` handles that.
Excluded files are never deleted from the per-year repository.

## Student repositories

```sh
cm list-repos
cm clone-all-repos                  # clone or update all, in student-repos
cm clone-repo -repo username-labs   # clone one
cm clone-repo -pull                 # clone your own, and pull the assignments
cm copy-solutions -labs lab1        # copy solutions to your own
```

## Justfile

`cm init-justfile` creates a [Justfile](Justfile) with short recipes for the commands above, e.g., `just tests lab1`.
Add your own recipes to `course.just`, not to the Justfile, since `just update-cm` updates `cm` and replaces the Justfile.

To replace an existing Justfile, run `cm init-justfile` to list the recipes that would be lost, move those you need to `course.just`, commit, and run `cm init-justfile -force`.

## Other commands

`cm sync` runs the generators for you, but they can also be run separately, e.g., `cm gen-readme -labs all` or `cm gen-tests -labs "lab1 lab2"`.
Run `cm help` to list all commands, and `cm help <command>` for usage.
