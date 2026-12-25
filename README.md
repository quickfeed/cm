# Course Management Tool

The course management tool (CM) is designed for teaching staff to manage course material in the different course repositories.

## Syncing course material

The course repository holds everything: handouts, solutions, tests, and the website.
`cm sync` generates the derived files and syncs the result to the per-year repositories in `../$YEAR`, which are created with `cm init-repos`:

```sh
cm sync -assignments lab1 lab2          # READMEs, handout code
cm sync -tests lab1 lab2                # linter tests, main tests, tests.json
cm sync -website                        # lab plan, website folder
cm sync -dry-run -assignments -tests all
```

Nothing is synced if a lab is unknown or its tests don't compile.
The changes are not committed; review and push them from the per-year repository.
Use `-no-gen` to skip the generators.

A lab is a top-level directory with an `assignment.json` file, and `all` selects every such lab.
Set `LAB_PATTERN` in `.env`, e.g., `LAB_PATTERN=[1-9]*`, to consider only directories with matching names.

### Filter files

The files to publish are selected by [rsync filter rules](https://download.samba.org/pub/rsync/rsync.1#FILTER_RULES) in `.rsync-filter-assignments`, `.rsync-filter-tests`, and `.rsync-filter-website`, in the root of the course repository.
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

There is no need for rules to select labs; labs that are not selected are neither synced nor deleted.
Files that match an exclude rule are not deleted from the per-year repository.

If they exist, `Justfile.student` and `.pull_request_template.md` are copied to `Justfile` and `.github/pull_request_template.md` in the assignments repository.

### Justfile

The generic [Justfile](Justfile) wraps the `cm` commands. To set up `cm` and the Justfile in a course repository, run:

```sh
go mod init -modfile=tools.mod cm
go get -tool -modfile=tools.mod github.com/quickfeed/cm
go tool -modfile=tools.mod cm init-justfile
```

Course-specific recipes belong in `course.just`, which is imported automatically and never changed by `cm`.
If the course already has a different Justfile, `cm init-justfile` lists the recipes that are missing from the generic one.
Move those to keep to `course.just`, commit, and run `cm init-justfile -force` to replace the Justfile.

`just update-cm` updates both `cm` and the Justfile.
