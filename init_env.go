package main

import (
	"cmp"
	"flag"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// initEnv initializes the environment variables for the course.
// The environment variables are saved to a .env file in the root of the git repository.
//
// Run with the following command:
//
//	cm init-env -year 2025 -course dat520 -course-name "Distributed Systems"
func initEnv(args []string) {
	fs := flag.NewFlagSet(initEnvCmd, flag.ExitOnError)
	var (
		year           int
		course         string
		courseName     string
		discordJoinURL string
		botUser        string
		websiteRepo    string
	)
	fs.IntVar(&year, "year", 0, "Course year (required)")
	fs.StringVar(&courseName, "course-name", "", "Course name (required)")
	fs.StringVar(&course, "course", "", "Course code (default: git repo name)")
	fs.StringVar(&discordJoinURL, "discord-join-url", "", "Discord join URL")
	fs.StringVar(&botUser, "bot-user", "", "Help bot user (default: helpbot)")
	fs.StringVar(&websiteRepo, "website-repo", "", "Website repository name (default: $COURSE.github.io)")

	if err := fs.Parse(args); err != nil {
		exitErr(err, "Error parsing flags")
	}

	// if course is not set explicitly, use the git repo name
	if course == "" {
		course = filepath.Base(gitRoot)
	}

	// validate required flags
	if year == 0 || course == "" || courseName == "" {
		fs.Usage()
		os.Exit(1)
	}

	// set environment variables to be saved to .env file
	env := make(map[string]string)
	// set the required environment variables
	fs.VisitAll(func(f *flag.Flag) {
		envName := toEnvKey(f.Name)
		envValue := toEnvValue(f.Value.String())
		env[envName] = cmp.Or(envValue, defaultValues[envName])
	})
	if err := saveEnv(env); err != nil {
		exitErr(err, "Error saving environment variables")
	}
}

// toEnvKey converts a flag name to an environment variable key.
func toEnvKey(flagName string) string {
	upper := strings.ToUpper(flagName)
	return strings.ReplaceAll(upper, "-", "_")
}

// toEnvValue converts a flag value to an environment variable value.
func toEnvValue(val string) string {
	// if the provided flag value contains spaces wrap it in quotes
	if strings.Contains(val, " ") {
		return fmt.Sprintf(`"%s"`, val)
	}
	return val
}

// saveEnv saves the env map to the .env file.
// It will not update an existing .env file.
func saveEnv(env map[string]string) error {
	envFile := envFilePath()
	if exists(envFile) {
		return fmt.Errorf("file %s already exists", envFile)
	}
	file, err := os.OpenFile(envFile, os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := file.Close(); err == nil {
			err = closeErr
		}
	}()

	fmt.Printf("Saving environment variables to %s\n", lastDirFile(envFile))

	// sort the variables so that WEBSITE_REPO, which refers to $COURSE, comes after COURSE
	for _, k := range slices.Sorted(maps.Keys(env)) {
		_, err = fmt.Fprintf(file, "%s=%s\n", k, env[k])
		if err != nil {
			return err
		}
	}
	return nil
}

func exists(filename string) bool {
	_, err := os.Stat(filename)
	return err == nil
}

// loadEnv loads environment variables from the .env file.
// Each variable's value is expanded with existing variables from the environment.
// It will not override a variable that already exists in the environment.
//
// The course name was previously saved in the NAME variable, which is still accepted,
// but only from the .env file. It is not read from the environment, since some
// systems use it for other purposes; WSL sets it to the name of the computer.
func loadEnv() error {
	envFile := envFilePath()
	if err := load(envFile); err != nil {
		return err
	}
	if err := checkRequiredEnv(); err != nil {
		return err
	}
	return nil
}

func load(filename string) error {
	b, err := os.ReadFile(filename)
	if err != nil {
		return err
	}
	fmt.Printf("Loading environment variables from %s\n", filename)

	var legacyName string
	for line := range strings.Lines(string(b)) {
		if ignore(line) {
			continue
		}
		key, val, found := strings.Cut(line, "=")
		if !found {
			continue
		}
		k := strings.TrimSpace(key)
		if k == "NAME" {
			legacyName = envFileValue(val)
			continue
		}
		if os.Getenv(k) != "" {
			// Ignore .env entries already set in the environment.
			continue
		}
		os.Setenv(k, envFileValue(val))
	}
	if legacyName != "" {
		fmt.Printf("Warning: NAME is deprecated; rename it to COURSE_NAME in %s\n", filename)
		if name() == "" {
			os.Setenv("COURSE_NAME", legacyName)
		}
	}
	return nil
}

// envFileValue returns the value of a variable in the .env file,
// without quotes and with other variables expanded.
func envFileValue(val string) string {
	return os.ExpandEnv(strings.Trim(strings.TrimSpace(val), `"`))
}

// ignore returns true if the line is empty or a comment.
func ignore(line string) bool {
	trimmedLine := strings.TrimSpace(line)
	return trimmedLine == "" || strings.HasPrefix(trimmedLine, "#")
}

func checkRequiredEnv() error {
	for _, key := range []string{"YEAR", "COURSE", "COURSE_NAME"} {
		if os.Getenv(key) == "" {
			return fmt.Errorf("required environment variable $%s not set", key)
		}
	}
	return nil
}

func envFilePath() string {
	return filepath.Join(gitRoot, ".env")
}

// lastDirFile returns the last directory and file name from a path.
func lastDirFile(path string) string {
	return fmt.Sprintf("%s/%s", filepath.Base(filepath.Dir(path)), filepath.Base(path))
}

func course() string {
	return os.Getenv("COURSE")
}

func name() string {
	return os.Getenv("COURSE_NAME")
}

func year() string {
	return os.Getenv("YEAR")
}

func courseOrg() string {
	return cmp.Or(os.Getenv("COURSE_ORG"), os.ExpandEnv("$COURSE-$YEAR"))
}

func websiteRepo() string {
	return os.ExpandEnv(cmp.Or(os.Getenv("WEBSITE_REPO"), defaultValues["WEBSITE_REPO"]))
}

func replacements() map[string]string {
	return map[string]string{
		"COURSE_CODE":      course(),
		"COURSE_NAME":      name(),
		"COURSE_ORG":       courseOrg(),
		"BOT_USER":         cmp.Or(os.Getenv("BOT_USER"), defaultValues["BOT_USER"]),
		"DISCORD_JOIN_URL": os.Getenv("DISCORD_JOIN_URL"),
		"WEBSITE_REPO":     websiteRepo(),
	}
}

var defaultValues = map[string]string{
	"BOT_USER":     "helpbot",
	"WEBSITE_REPO": "$COURSE.github.io",
}
