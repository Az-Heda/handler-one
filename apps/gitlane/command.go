// Package gitlane is the Git terminal application.
package gitlane

import (
	"context"
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/spf13/cobra"

	"handler-one/apps/gitlane/internal/config"
	"handler-one/apps/gitlane/internal/git"
	"handler-one/apps/gitlane/internal/ui"
	shared "handler-one/shared/config"
)

func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "gitlane: "+format+"\n", args...)
	os.Exit(1)
}

// options holds the flags of the command.
type options struct {
	ascii       bool
	cfgPath     string
	example     bool
	listKeys    bool
	exportTheme string
	importTheme string
	version     bool
}

// NewCommand returns the gitlane command.
func NewCommand() *cobra.Command {
	var o options
	cmd := &cobra.Command{
		Use:   "gitlane [path-to-repository]",
		Short: "Terminal Git client",
		Run: func(_ *cobra.Command, args []string) {
			run(o, args)
		},
	}
	f := cmd.Flags()
	f.BoolVar(&o.ascii, "ascii", false, "draw the commit graph with ASCII characters")
	f.StringVar(&o.cfgPath, "config", "", "path of the configuration file (json, yaml or toml; default: config/gitlane/ next to the executable)")
	f.BoolVar(&o.example, "example-config", false, "print an example configuration file and exit")
	f.BoolVar(&o.listKeys, "list-keys", false, "print the binding names for the configuration file and exit")
	f.StringVar(&o.exportTheme, "export-theme", "", "write the colors in use to a theme file and exit")
	f.StringVar(&o.importTheme, "import-theme", "", "read a theme file, save its colors in the configuration file and exit")
	f.BoolVar(&o.version, "version", false, "print the version and exit")
	return cmd
}

func run(o options, args []string) {
	switch {
	case o.version:
		fmt.Println("gitlane", buildVersion())
		return
	case o.example:
		fmt.Print(config.ExampleJSON())
		return
	case o.exportTheme != "" || o.importTheme != "":
		if err := themeFile(o.cfgPath, o.exportTheme, o.importTheme); err != nil {
			fail("%v", err)
		}
		return
	case o.listKeys:
		for _, n := range config.KeyNames() {
			fmt.Println(n)
		}
		return
	}

	path := "."
	if len(args) > 0 {
		path = args[0]
	}
	cfg, err := loadConfig(o.cfgPath)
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
	case len(args) > 0:
		fail("%q is not a Git repository", path)
	default:
		app = ui.NewPicker() // the current folder is not a repository: the user picks a project
	}
	app.SetConfigPath(savePath(o.cfgPath))
	if err := app.ApplyConfig(cfg); err != nil {
		fail("%v", err)
	}
	if repo != nil {
		app.MarkUsed()
	}
	if o.ascii {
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

// loadConfig reads the common file and then the file from --config (required) or from the
// default path (optional).
func loadConfig(explicit string) (config.Config, error) {
	common, err := shared.LoadCommon()
	if err != nil {
		return config.Default(), err
	}
	if explicit != "" {
		return config.LoadWith(explicit, true, common)
	}
	p, err := config.DefaultPath()
	if err != nil {
		return config.Default(), err
	}
	return config.LoadWith(p, false, common)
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
