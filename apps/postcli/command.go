// Package postcli is the terminal API client application.
package postcli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/spf13/cobra"

	"handler-one/apps/postcli/internal/app"
	"handler-one/apps/postcli/internal/config"
	"handler-one/apps/postcli/internal/store"
	shared "handler-one/shared/config"
)

// version is set at build time with -ldflags "-X handler-one/apps/postcli.version=...".
var version = "0.0.0-dev"

// cliOptions are the flags of all commands.
type cliOptions struct {
	version    bool
	configFile string
	profile    string
	keymap     string
	workspace  string
	noMouse    bool
	noWatch    bool
	project    bool
	sets       setFlag
}

// setFlag collects the repeated --set key=value flags.
type setFlag []string

func (f *setFlag) String() string { return strings.Join(*f, " ") }

// Type is the name of the value in the help text.
func (f *setFlag) Type() string { return "key=value" }

// Set adds one setting.
func (f *setFlag) Set(s string) error {
	if !strings.Contains(s, "=") {
		return fmt.Errorf("expected key=value, got %q", s)
	}
	*f = append(*f, s)
	return nil
}

// NewCommand returns the postcli command with its config subcommand.
func NewCommand() *cobra.Command {
	o := &cliOptions{}
	cmd := &cobra.Command{
		Use:   "postcli",
		Short: "Terminal API client",
		Args:  cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			if o.version {
				fmt.Fprintln(c.OutOrStdout(), "postcli", version)
				return nil
			}
			return runTUI(o)
		},
	}
	p := cmd.PersistentFlags()
	p.StringVar(&o.configFile, "config", "", "path of the user configuration file (json, yaml or toml; default: config/postcli/ next to the executable, or $POSTCLI_CONFIG)")
	p.StringVar(&o.profile, "profile", "", "name of the profile to use (default: $POSTCLI_PROFILE or the profile setting)")
	p.StringVar(&o.keymap, "keymap", "", "path of a json, yaml or toml file with a keys section")
	p.StringVar(&o.workspace, "workspace", "", "folder with the collections (default: the workspace setting)")
	p.BoolVar(&o.noMouse, "no-mouse", false, "disable the mouse (same as --set ui.mouse=false)")
	p.BoolVar(&o.noWatch, "no-watch", false, "do not look for changes of the files on the disk")
	p.Var(&o.sets, "set", "set a setting for this run (repeat the flag for more settings)")
	cmd.Flags().BoolVar(&o.version, "version", false, "print the version and exit")
	cmd.AddCommand(newConfigCommand(o))
	return cmd
}

// loader builds the configuration loader from the flags and the environment.
func (o *cliOptions) loader() (config.Loader, error) {
	user := o.configFile
	if user == "" {
		user = os.Getenv("POSTCLI_CONFIG")
	}
	if user == "" {
		var err error
		if user, err = config.DefaultUserFile(); err != nil {
			return config.Loader{}, err
		}
	}
	cwd, _ := os.Getwd()
	set := map[string]string{}
	if o.noMouse {
		set["ui.mouse"] = "false"
	}
	for _, s := range o.sets {
		k, v, _ := strings.Cut(s, "=")
		set[strings.TrimSpace(k)] = v
	}
	project, err := config.FindProjectFile(cwd)
	if err != nil {
		return config.Loader{}, err
	}
	commonFile, err := shared.CommonFile()
	if err != nil {
		return config.Loader{}, err
	}
	common, err := shared.LoadCommon()
	if err != nil {
		return config.Loader{}, err
	}
	return config.Loader{CommonFile: commonFile, Common: common, UserFile: user, ProjectFile: project, Profile: o.profile, Set: set, KeysFile: o.keymap}, nil
}

func runTUI(o *cliOptions) error {
	l, err := o.loader()
	if err != nil {
		return err
	}
	res, err := l.Load()
	if err != nil {
		return err
	}
	if _, err := app.BuildRuntime(res.Config, l.UserFile); err != nil {
		return err
	}
	root := o.workspace
	if root == "" {
		root = res.Config.Workspace
	}
	if root == "" {
		base := filepath.Dir(l.UserFile)
		if l.UserFile == "" {
			dir, err := shared.AppDir("postcli")
			if err != nil {
				return fmt.Errorf("cannot find the config folder: %w (use --workspace)", err)
			}
			base = dir
		}
		root = filepath.Join(base, "workspace")
	}
	ws, err := store.Open(root)
	if err != nil {
		return err
	}
	if err := app.Bootstrap(ws); err != nil {
		return err
	}
	m, err := app.New(app.Options{Workspace: ws, Config: res, Loader: &l, NoWatch: o.noWatch})
	if err != nil {
		return err
	}
	var opts []tea.ProgramOption
	if p, ok := colorProfile(res.Config.UI.ColorProfile); ok {
		opts = append(opts, tea.WithColorProfile(p))
	}
	_, err = tea.NewProgram(m, opts...).Run()
	return err
}

// colorProfile converts the ui.color_profile setting. ok is false for "auto".
func colorProfile(name string) (colorprofile.Profile, bool) {
	switch name {
	case "truecolor":
		return colorprofile.TrueColor, true
	case "256":
		return colorprofile.ANSI256, true
	case "16":
		return colorprofile.ANSI, true
	case "ascii":
		return colorprofile.ASCII, true
	}
	return 0, false
}
