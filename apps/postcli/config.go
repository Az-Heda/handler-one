package postcli

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"handler-one/apps/postcli/internal/app"
	"handler-one/apps/postcli/internal/config"
)

// newConfigCommand returns "postcli config" and its subcommands.
func newConfigCommand(o *cliOptions) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Read and change the configuration",
		Args:  cobra.ArbitraryArgs,
		RunE: func(c *cobra.Command, args []string) error {
			if len(args) > 0 {
				return fmt.Errorf("unknown config command %q", args[0])
			}
			if err := c.Help(); err != nil {
				return err
			}
			return fmt.Errorf("a config command is required")
		},
	}
	sub := func(use, short string, args int, run func(out io.Writer, l config.Loader, args []string) error) *cobra.Command {
		c := &cobra.Command{
			Use:   use,
			Short: short,
			Args:  cobra.ExactArgs(args),
			RunE: func(c *cobra.Command, a []string) error {
				l, err := o.loader()
				if err != nil {
					return err
				}
				return run(c.OutOrStdout(), l, a)
			},
		}
		cmd.AddCommand(c)
		return c
	}
	sub("list", "All settings with value and layer", 0, func(out io.Writer, l config.Loader, _ []string) error {
		return configList(out, l)
	})
	sub("get <key>", "The effective value of one setting", 1, func(out io.Writer, l config.Loader, a []string) error {
		return configGet(out, l, a[0])
	})
	set := sub("set <key> <value>", "Write a setting into the user file (or the project file)", 2, func(out io.Writer, l config.Loader, a []string) error {
		return configSet(out, o, l, a[0], a[1])
	})
	set.Flags().BoolVar(&o.project, "project", false, "use the project file (.postcli/config.*)")
	sub("validate", "Check the files, the theme and the key bindings", 0, func(out io.Writer, l config.Loader, _ []string) error {
		return configValidate(out, l)
	})
	sub("edit", "Open the user file in the editor ($VISUAL or $EDITOR)", 0, func(out io.Writer, l config.Loader, _ []string) error {
		return configEdit(out, l)
	})
	sub("path", "Paths of the configuration files", 0, func(out io.Writer, l config.Loader, _ []string) error {
		return configPath(out, l)
	})
	sub("schema", "Print the JSON Schema", 0, func(out io.Writer, _ config.Loader, _ []string) error {
		_, err := out.Write(config.SchemaJSON())
		return err
	})
	return cmd
}

func configList(out io.Writer, l config.Loader) error {
	res, err := l.Load()
	if err != nil {
		return err
	}
	for _, e := range res.Entries() {
		fmt.Fprintf(out, "%s = %s    (%s)\n", e.Path, e.Value, e.Source)
	}
	return nil
}

func configGet(out io.Writer, l config.Loader, key string) error {
	res, err := l.Load()
	if err != nil {
		return err
	}
	v, _, err := res.Value(key)
	if err != nil {
		return err
	}
	fmt.Fprintln(out, v)
	return nil
}

func configSet(out io.Writer, o *cliOptions, l config.Loader, key, value string) error {
	path := l.UserFile
	if o.project {
		cwd, _ := os.Getwd()
		path = l.ProjectFile
		if path == "" {
			path = filepath.Join(cwd, ".postcli", "config.yaml")
		}
	}
	if path == "" {
		return fmt.Errorf("there is no configuration file path (use --config)")
	}
	old, readErr := os.ReadFile(path)
	if err := config.SetValues(path, map[string]string{key: value}); err != nil {
		return err
	}
	// Check the whole configuration, because the theme, the keys and other layers can still make it wrong.
	problem := func() error {
		res, err := l.Load()
		if err != nil {
			return err
		}
		_, err = app.BuildRuntime(res.Config, l.UserFile)
		return err
	}()
	if problem != nil {
		if readErr != nil {
			_ = os.Remove(path)
		} else {
			_ = os.WriteFile(path, old, 0o644)
		}
		return fmt.Errorf("%s was not changed: %w", path, problem)
	}
	fmt.Fprintf(out, "%s = %s  (%s)\n", key, value, path)
	return nil
}

func configValidate(out io.Writer, l config.Loader) error {
	res, err := l.Load()
	if err != nil {
		return err
	}
	if _, err := app.BuildRuntime(res.Config, l.UserFile); err != nil {
		return err
	}
	fmt.Fprintln(out, "The configuration is valid.")
	return nil
}

func configPath(out io.Writer, l config.Loader) error {
	res, _ := l.Load()
	exists := func(p string) string {
		if p == "" {
			return "(none)"
		}
		if _, err := os.Stat(p); err != nil {
			return p + "  (does not exist)"
		}
		return p
	}
	fmt.Fprintf(out, "user file:    %s\n", exists(l.UserFile))
	fmt.Fprintf(out, "project file: %s\n", exists(l.ProjectFile))
	theme := ""
	if res != nil {
		theme = app.ThemeDir(res.Config, l.UserFile)
	} else {
		theme = filepath.Join(filepath.Dir(l.UserFile), "themes")
	}
	fmt.Fprintf(out, "theme folder: %s\n", theme)
	return nil
}

const newFileHeader = `# postcli configuration. See docs/configuration.md for all settings.
`

// newFile returns the content of a new user file in the format of its extension.
func newFile(path string) []byte {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".json":
		return []byte("{}\n")
	case ".toml":
		return []byte(newFileHeader + "#\n# [ui]\n# theme = \"dark\"\n# layout = \"horizontal\"\n")
	}
	return []byte(newFileHeader + "# yaml-language-server: $schema=schema.json\n#\n# ui:\n#   theme: dark\n#   layout: horizontal\n")
}

func configEdit(out io.Writer, l config.Loader) error {
	if l.UserFile == "" {
		return fmt.Errorf("there is no user file path (use --config)")
	}
	if _, err := os.Stat(l.UserFile); os.IsNotExist(err) {
		if err := os.MkdirAll(filepath.Dir(l.UserFile), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(l.UserFile, newFile(l.UserFile), 0o644); err != nil {
			return err
		}
	}
	editor := firstNonEmpty(os.Getenv("VISUAL"), os.Getenv("EDITOR"))
	if editor == "" {
		return fmt.Errorf("no editor: set the VISUAL or the EDITOR variable")
	}
	words := strings.Fields(editor)
	c := exec.Command(words[0], append(words[1:], l.UserFile)...)
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := c.Run(); err != nil {
		return fmt.Errorf("the editor failed: %w", err)
	}
	return configValidate(out, l)
}

func firstNonEmpty(s ...string) string {
	for _, v := range s {
		if v != "" {
			return v
		}
	}
	return ""
}
