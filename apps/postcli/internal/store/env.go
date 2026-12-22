package store

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	"handler-one/apps/postcli/internal/core"
)

// secretsFile is the YAML layout of a secrets file.
type secretsFile struct {
	Secrets map[string]string `yaml:"secrets"`
}

// Local is the private data of a collection. It is not for Git.
type Local struct {
	ActiveEnv string    `yaml:"active_env,omitempty"`
	Variables []core.KV `yaml:"variables,omitempty"`
}

func envPath(collPath, name string) string {
	return filepath.Join(collPath, envDir, slug(name)+".yaml")
}

// ListEnvs returns the names of the environments of a collection.
func (w *Workspace) ListEnvs(collPath string) ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(collPath, envDir))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		n := e.Name()
		if e.IsDir() || !strings.HasSuffix(n, ".yaml") || strings.HasSuffix(n, secretsSuffix) {
			continue
		}
		env, err := w.LoadEnv(collPath, strings.TrimSuffix(n, ".yaml"))
		if err != nil || env.Name == "" {
			names = append(names, strings.TrimSuffix(n, ".yaml"))
			continue
		}
		names = append(names, env.Name)
	}
	sort.Strings(names)
	return names, nil
}

// LoadEnv reads an environment, including the values of its secret variables.
func (w *Workspace) LoadEnv(collPath, name string) (core.Environment, error) {
	return w.loadVars(envPath(collPath, name), name)
}

// SaveEnv writes an environment. Secret values go to a separate file with permission 0600.
func (w *Workspace) SaveEnv(collPath string, env core.Environment) error {
	return w.saveVars(envPath(collPath, env.Name), env)
}

// DeleteEnv removes an environment and its secrets file.
func (w *Workspace) DeleteEnv(collPath, name string) error {
	p := envPath(collPath, name)
	if err := os.Remove(p); err != nil {
		return err
	}
	err := os.Remove(strings.TrimSuffix(p, ".yaml") + secretsSuffix)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

// LoadGlobals reads the global variables.
func (w *Workspace) LoadGlobals() ([]core.KV, error) {
	env, err := w.loadVars(filepath.Join(w.Root, globalsFile), "globals")
	return env.Variables, err
}

// SaveGlobals writes the global variables.
func (w *Workspace) SaveGlobals(vars []core.KV) error {
	return w.saveVars(filepath.Join(w.Root, globalsFile), core.Environment{Name: "globals", Variables: vars})
}

func (w *Workspace) loadVars(path, name string) (core.Environment, error) {
	env := core.Environment{Name: name}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return env, nil
	}
	if err != nil {
		return env, err
	}
	if err := yaml.Unmarshal(data, &env); err != nil {
		return env, errors.New(path + ": " + err.Error())
	}
	if env.Name == "" {
		env.Name = name
	}
	var sec secretsFile
	if data, err := os.ReadFile(strings.TrimSuffix(path, ".yaml") + secretsSuffix); err == nil {
		_ = yaml.Unmarshal(data, &sec)
	}
	for i, v := range env.Variables {
		if v.Secret {
			env.Variables[i].Value = sec.Secrets[v.Key]
		}
	}
	return env, nil
}

func (w *Workspace) saveVars(path string, env core.Environment) error {
	public := core.Environment{Name: env.Name}
	sec := secretsFile{Secrets: map[string]string{}}
	for _, v := range env.Variables {
		if v.Key == "" {
			continue
		}
		if v.Secret {
			sec.Secrets[v.Key] = v.Value
			v.Value = ""
		}
		public.Variables = append(public.Variables, v)
	}
	if err := writeYAML(path, public, 0o644); err != nil {
		return err
	}
	secPath := strings.TrimSuffix(path, ".yaml") + secretsSuffix
	if len(sec.Secrets) == 0 {
		if err := os.Remove(secPath); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return nil
	}
	return writeYAML(secPath, sec, 0o600)
}

// LoadLocal reads the private data of a collection.
func (w *Workspace) LoadLocal(collPath string) (Local, error) {
	var l Local
	data, err := os.ReadFile(filepath.Join(collPath, localFile))
	if errors.Is(err, fs.ErrNotExist) {
		return l, nil
	}
	if err != nil {
		return l, err
	}
	return l, yaml.Unmarshal(data, &l)
}

// SaveLocal writes the private data of a collection with permission 0600.
func (w *Workspace) SaveLocal(collPath string, l Local) error {
	return writeYAML(filepath.Join(collPath, localFile), l, 0o600)
}
