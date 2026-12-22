// Package gitlane is the Git terminal application.
package gitlane

import (
	"context"
	"flag"
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/spf13/cobra"

	"handler-one/apps/gitlane/internal/config"
	"handler-one/apps/gitlane/internal/git"
	"handler-one/apps/gitlane/internal/ui"
)

func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "gitlane: "+format+"\n", args...)
	os.Exit(1)
}

// NewCommand returns the gitlane command. The command parses its own flags with the flag
// package, so flags such as -ascii work as in the standalone program.
func NewCommand() *cobra.Command {
	return &cobra.Command{
		Use:                "gitlane [options] [path-to-repository]",
		Short:              "Terminal Git client",
		DisableFlagParsing: true,
		Run: func(_ *cobra.Command, args []string) {
			run(args)
		},
	}
}

func run(args []string) {
	flags := flag.NewFlagSet("gitlane", flag.ExitOnError)
	ascii := flags.Bool("ascii", false, "draw the commit graph with ASCII characters")
	cfgPath := flags.String("config", "", "path of the configuration file (default: user configuration folder)")
	example := flags.Bool("example-config", false, "print an example configuration file and exit")
	listKeys := flags.Bool("list-keys", false, "print the binding names for the configuration file and exit")
	exportTheme := flags.String("export-theme", "", "write the colors in use to a theme file and exit")
	importTheme := flags.String("import-theme", "", "read a theme file, save its colors in the configuration file and exit")
	version := flags.Bool("version", false, "print the version and exit")
	flags.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: handler-one gitlane [options] [path-to-repository]\n")
		flags.PrintDefaults()
	}
	_ = flags.Parse(args) // ExitOnError: Parse does not return an error

	switch {
	case *version:
		fmt.Println("gitlane", buildVersion())
		return
	case *example:
		fmt.Print(config.ExampleJSON())
		return
	case *exportTheme != "" || *importTheme != "":
		if err := themeFile(*cfgPath, *exportTheme, *importTheme); err != nil {
			fail("%v", err)
		}
		return
	case *listKeys:
		for _, n := range config.KeyNames() {
			fmt.Println(n)
		}
		return
	}

	path := "."
	if flags.NArg() > 0 {
		path = flags.Arg(0)
	}
	cfg, err := loadConfig(*cfgPath)
	if err != nil {
		fail("%v", err)
	}
	var app *ui.App
	repo, err := git.Open(context.Background(), path)
	switch {
	case err == nil:
		app = ui.New(repo)
	case !git.IsNotRepo(err):
		fail("%v", err)
	case flags.NArg() > 0:
		fail("%q is not a Git repository", path)
	default:
		app = ui.NewPicker() // the current folder is not a repository: the user picks a project
	}
	app.SetConfigPath(savePath(*cfgPath))
	if err := app.ApplyConfig(cfg); err != nil {
		fail("%v", err)
	}
	if repo != nil {
		app.MarkUsed()
	}
	if *ascii {
		app.SetASCII(true)
	}
	if _, err := tea.NewProgram(app).Run(); err != nil {
		fail("%v", err)
	}
}

// savePath returns the file where settings are saved.
func savePath(explicit string) string {
	if explicit != "" {
		return explicit
	}
	p, _ := config.DefaultPath()
	return p
}

// loadConfig reads the file from --config (required) or from the user configuration folder (optional).
func loadConfig(explicit string) (config.Config, error) {
	if explicit != "" {
		return config.Load(explicit, true)
	}
	p, err := config.DefaultPath()
	if err != nil {
		return config.Default(), nil // no configuration folder: use the defaults
	}
	return config.Load(p, false)
}

// themeFile exports the colors in use to export, or imports the file import into the configuration file.
func themeFile(cfgPath, export, imp string) error {
	if export != "" && imp != "" {
		return fmt.Errorf("use only one of --export-theme and --import-theme")
	}
	cfg, err := loadConfig(cfgPath)
	if err != nil {
		return err
	}
	if export != "" {
		data, err := ui.ExportTheme(cfg)
		if err != nil {
			return err
		}
		if err := os.WriteFile(export, data, 0o644); err != nil {
			return err
		}
		fmt.Println("Theme written to", export)
		return nil
	}
	data, err := os.ReadFile(imp)
	if err != nil {
		return err
	}
	if err := ui.ImportTheme(&cfg, data); err != nil {
		return err
	}
	path := savePath(cfgPath)
	if path == "" {
		return fmt.Errorf("no configuration file path")
	}
	if err := config.Save(path, cfg); err != nil {
		return err
	}
	fmt.Println("Theme saved in", path)
	return nil
}
