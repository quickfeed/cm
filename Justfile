# Generic Justfile for QuickFeed courses. Copy it to the root of the course repository
# and keep course-specific recipes in course.just, which is imported if it exists.
# Settings for the course are in .env. Recipes with labs accept one or more labs, or "all".
set dotenv-load
set positional-arguments

import? 'course.just'

cm := "go tool -modfile=tools.mod cm"

[private]
@default:
    just --list

# Set up the cm tool in a dedicated tools.mod file. Do only once.
@setup:
    go mod init -modfile=tools.mod cm
    go get -tool -modfile=tools.mod github.com/quickfeed/cm

# Update the cm tool to the latest version.
@update-cm:
    go get -tool -modfile=tools.mod github.com/quickfeed/cm@latest

# Install the required tools.
@tools:
    brew install gh golangci-lint just rsync

# Create the .env file, e.g.: just env -year 2026 -course dat520 -name "Distributed Systems"
@env +flags:
    {{cm}} init-env "$@"

# Initialize the per-year repositories based on the .env file.
@init:
    {{cm}} init-repos

# Clone your username-labs repository. It must exist on GitHub and be empty.
@clone:
    {{cm}} clone-repo -pull

# Clone or update all student and group repositories.
@clone-all-repos:
    {{cm}} clone-all-repos

# Generate the README.md files for all labs and the lab plan.
@readme:
    {{cm}} gen-readme -labs all

# Generate the linter tests, main tests, and tests.json files.
@gen-tests +labs:
    {{cm}} gen-tests -view -labs "$*"

# Show what would be synced to the assignments and tests repositories.
@check-sync +labs:
    {{cm}} sync -dry-run -assignments -tests "$@"

# Generate and sync to the assignments repository.
@assignments +labs:
    {{cm}} sync -assignments "$@"

# Generate and sync to the tests repository.
@tests +labs:
    {{cm}} sync -tests "$@"

# Generate and sync to the website repository.
@website *flags:
    {{cm}} sync -website "$@"

# Copy solution files to your username-labs repository.
@copy-sol +labs:
    {{cm}} copy-solutions -labs "$*"
