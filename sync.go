package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// studentFiles maps optional files in the course repository
// to their location in the assignments repository.
var studentFiles = [][2]string{
	{"Justfile.student", "Justfile"},
	{".pull_request_template.md", ".github/pull_request_template.md"},
}

// syncRepos generates course material and synchronizes it from the course repository
// to one or more of the per-year repositories: assignments, tests, and website.
//
// Run with the following command:
//
//	cm sync [-dry-run] [-no-gen] -assignments|-tests|-website [<lab>...]
//
// Examples:
//
//	cm sync -assignments lab1 lab2
//	cm sync -tests lab2
//	cm sync -website
//	cm sync -dry-run -assignments -tests all
//
// Each repository requires a filter file in the root of the course repository, named
// .rsync-filter-<repo>, with rsync filter rules to select the files to publish.
func syncRepos(args []string) {
	fs := flag.NewFlagSet(syncCmd, flag.ExitOnError)
	assignments := fs.Bool("assignments", false, "Sync labs to the assignments repository")
	tests := fs.Bool("tests", false, "Sync labs to the tests repository")
	website := fs.Bool("website", false, "Sync the website folder to the website repository")
	dryRun := fs.Bool("dry-run", false, "Show what would be synced without changing any files")
	noGen := fs.Bool("no-gen", false, "Skip generating READMEs, lab plan, and tests before syncing")
	if err := fs.Parse(args); err != nil {
		exitErr(err, "Error parsing flags")
	}
	if err := loadEnv(); err != nil {
		exitErr(err, "Error loading environment variables")
	}

	s := &syncer{dryRun: *dryRun, generate: !*noGen && !*dryRun}
	for _, target := range []struct {
		repo     string
		selected bool
	}{
		{"assignments", *assignments},
		{"tests", *tests},
		{"website", *website},
	} {
		if target.selected {
			s.repos = append(s.repos, target.repo)
		}
	}
	if err := s.run(fs.Args()); err != nil {
		exitErr(err, "Error syncing")
	}
}

type syncer struct {
	repos    []string // repositories to sync to
	dryRun   bool     // only show what would be synced
	generate bool     // generate files before syncing
}

// run checks all inputs before generating any files, and generates
// all files before changing any of the destination repositories.
func (s *syncer) run(labNames []string) error {
	if err := s.check(labNames); err != nil {
		return err
	}
	var labs []string
	if len(labNames) > 0 {
		var err error
		if labs, err = resolveLabs(labNames); err != nil {
			return err
		}
	}
	if s.generate {
		for _, repo := range s.repos {
			if err := generateFor(repo, labs); err != nil {
				return err
			}
		}
	}
	for _, repo := range s.repos {
		if err := s.syncRepo(repo, labs); err != nil {
			return fmt.Errorf("%s: %w", repo, err)
		}
	}
	return nil
}

func (s *syncer) check(labNames []string) error {
	if len(s.repos) == 0 {
		return errors.New("select at least one of -assignments, -tests, and -website")
	}
	needLabs := slices.ContainsFunc(s.repos, func(repo string) bool { return repo != "website" })
	if needLabs && len(labNames) == 0 {
		return fmt.Errorf("no labs selected; list the labs to sync or use %q", allLabs)
	}
	if !needLabs && len(labNames) > 0 {
		return fmt.Errorf("unexpected arguments for -website: %s", strings.Join(labNames, " "))
	}
	if y, err := strconv.Atoi(year()); err != nil || y <= 0 {
		return fmt.Errorf("invalid $YEAR: %q", year())
	}
	if _, err := exec.LookPath("rsync"); err != nil {
		return err
	}
	for _, repo := range s.repos {
		if info, err := os.Stat(repoPath(repo)); err != nil || !info.IsDir() {
			return fmt.Errorf("repository %s does not exist; run 'cm %s' to create it", repoPath(repo), initReposCmd)
		}
		// Without the filter file we could end up publishing solutions.
		if !exists(filepath.Join(gitRoot, filterFile(repo))) {
			return fmt.Errorf("missing filter file %s in %s", filterFile(repo), gitRoot)
		}
	}
	return nil
}

func filterFile(repo string) string {
	return ".rsync-filter-" + repo
}

// generateFor generates the files to be synced to the given repository.
func generateFor(repo string, labs []string) error {
	switch repo {
	case "assignments":
		return generateLabReadmes(labs)
	case "tests":
		return generateTests(labs, false)
	case "website":
		plan, err := planAssignments()
		if err != nil {
			return err
		}
		return writeLabPlan(plan)
	}
	return nil
}

func (s *syncer) syncRepo(repo string, labs []string) error {
	dest := repoPath(repo)
	if repo == "website" {
		labs = nil
	}
	fmt.Printf("Syncing %s -> %s\n", strings.Join(append([]string{repo}, labs...), " "), dest)

	excluded, err := excludedDirs(repo, labs)
	if err != nil {
		return err
	}
	if err := runCommand(gitRoot, s.rsyncArgs(repo, labs, excluded)...); err != nil {
		return err
	}
	if repo == "assignments" {
		for _, file := range studentFiles {
			if err := s.copyFile(filepath.Join(gitRoot, file[0]), filepath.Join(dest, file[1])); err != nil {
				return err
			}
		}
	}
	if s.dryRun {
		return nil
	}

	if repo == "assignments" || repo == "website" {
		if err := replaceSyncedTags(repo, excluded); err != nil {
			return err
		}
	}
	if repo != "website" && exists(filepath.Join(dest, "go.mod")) {
		if err := runCommand(dest, "go", "mod", "tidy"); err != nil {
			return err
		}
	}
	if err := runCommand(dest, "git", "status"); err != nil {
		return err
	}
	fmt.Printf("\nReview, commit, and push the changes in %s\n\n", dest)
	return nil
}

// replaceSyncedTags replaces the course tags in the given destination repository,
// and removes solution build tags from assignments. It skips the excluded directories.
func replaceSyncedTags(repo string, excluded []string) error {
	dest := repoPath(repo)
	entries, err := os.ReadDir(dest)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.Name() == ".git" || slices.Contains(excluded, entry.Name()) {
			continue
		}
		path := filepath.Join(dest, entry.Name())
		if err := replaceTags(path); err != nil {
			return err
		}
		if repo == "assignments" {
			if err := walkRepo(path); err != nil {
				return err
			}
		}
	}
	return nil
}

// excludedDirs returns the top-level directories that must be left unchanged in the
// given destination repository. These are the labs that are not selected. Directories
// that only exist in the destination are also included, since these may be labs that
// have been removed from the course repository.
func excludedDirs(repo string, labs []string) ([]string, error) {
	if repo == "website" {
		return nil, nil
	}
	excluded, err := labDirs(gitRoot)
	if err != nil {
		return nil, err
	}
	dest := repoPath(repo)
	entries, err := os.ReadDir(dest)
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		name := entry.Name()
		if !entry.IsDir() || strings.HasPrefix(name, ".") {
			continue
		}
		if !exists(filepath.Join(gitRoot, name)) {
			fmt.Printf("Keeping %s/%s, which is not in the course repository\n", repo, name)
			excluded = append(excluded, name)
		} else if exists(filepath.Join(dest, name, assignmentFile)) {
			excluded = append(excluded, name)
		}
	}
	slices.Sort(excluded)
	return slices.DeleteFunc(slices.Compact(excluded), func(name string) bool {
		return slices.Contains(labs, name)
	}), nil
}

// rsyncArgs returns the rsync command to sync the given repository.
//
// For assignments and tests, the selected labs are synced along with files shared by
// all labs. The excluded directories are neither synced nor deleted. These rules take
// precedence over the rules in the filter file.
func (s *syncer) rsyncArgs(repo string, labs, excluded []string) []string {
	dest := repoPath(repo)
	args := []string{"rsync", "--itemize-changes", "--prune-empty-dirs", "--delete", "--exclude=.git"}
	if s.dryRun {
		args = append(args, "--dry-run")
	}
	filter := "--filter=merge " + filterFile(repo)
	if repo == "website" {
		return append(args, "-av", filter, "website/", dest+"/")
	}
	for _, lab := range labs {
		args = append(args, "--include=/"+lab+"/")
	}
	for _, name := range excluded {
		args = append(args, "--exclude=/"+name+"/")
	}
	return append(args, "-rtv", filter, "./", dest+"/")
}

// copyFile copies src to dst, unless src does not exist or dst is up to date.
func (s *syncer) copyFile(src, dst string) error {
	content, err := os.ReadFile(src)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if old, err := os.ReadFile(dst); err == nil && bytes.Equal(old, content) {
		return nil
	}
	fmt.Printf("Copying %s to %s\n", filepath.Base(src), dst)
	if s.dryRun {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	return os.WriteFile(dst, content, 0o644)
}
