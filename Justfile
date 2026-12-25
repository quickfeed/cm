# Generic Justfile for QuickFeed courses, created by 'cm init-justfile'. Do not edit;
# 'just update-cm' replaces this file. Add course-specific recipes to course.just.
# Settings for the course are in .env. Recipes with labs accept one or more labs, or "all".
set dotenv-load
set positional-arguments

import? 'course.just'

cm := "go tool -modfile=tools.mod cm"

[private]
@default:
    just --list

# Update the cm tool to the latest version, along with this Justfile.
@update-cm:
    go get -tool -modfile=tools.mod github.com/quickfeed/cm@latest
    {{cm}} init-justfile -force

# Install the required tools.
@tools:
    brew install gh golangci-lint just rsync

# Create the .env file, e.g.: just env -year 2026 -course dat520 -course-name "Distributed Systems"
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
