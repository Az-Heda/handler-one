// Package store reads and writes collections as plain files.
//
// Layout of a workspace:
//
//	<root>/
//	  globals.yaml                 global variables
//	  globals.secrets.yaml         values of secret global variables (not for Git)
//	  .gitignore                   created by the store
//	  <collection>/
//	    collection.yaml            name, headers, auth, variables
//	    .local.yaml                private variables and the active environment (not for Git)
//	    environments/<name>.yaml
//	    environments/<name>.secrets.yaml
//	    <request>.yaml             one request
//	    <folder>/folder.yaml       optional folder data
//	    <folder>/<request>.yaml
package store

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	"handler-one/apps/postcli/internal/core"
)

// Kind is the type of a tree node.
type Kind int

// Node kinds.
const (
	KindCollection Kind = iota
	KindFolder
	KindRequest
)

// File names with a special meaning.
const (
	collectionFile = "collection.yaml"
	folderFile     = "folder.yaml"
	envDir         = "environments"
	localFile      = ".local.yaml"
	globalsFile    = "globals.yaml"
	secretsSuffix  = ".secrets.yaml"
)

// Node is a collection, a folder or a request.
type Node struct {
	Kind     Kind
	Name     string
	Path     string // directory (collection, folder) or file (request)
	Parent   *Node
	Children []*Node
	Meta     core.Meta     // collection and folder
	Req      *core.Request // request
	Order    int
}

// IsDir reports whether the node can have children.
func (n *Node) IsDir() bool { return n.Kind != KindRequest }

// Collection returns the collection that contains the node.
func (n *Node) Collection() *Node {
	for n.Parent != nil {
		n = n.Parent
	}
	return n
}

// Parents returns the Meta of all ancestors, from the nearest to the farthest.
func (n *Node) Parents() []core.Meta {
	var out []core.Meta
	for p := n.Parent; p != nil; p = p.Parent {
		out = append(out, p.Meta)
	}
	return out
}

// Walk calls fn for the node and all descendants, in display order.
func (n *Node) Walk(fn func(*Node)) {
	fn(n)
	for _, c := range n.Children {
		c.Walk(fn)
	}
}

// Tree is the loaded workspace.
type Tree struct {
	Collections []*Node
	Errors      []error // files that could not be read
}

// Find returns the node with the given path.
func (t *Tree) Find(path string) *Node {
	var found *Node
	for _, c := range t.Collections {
		c.Walk(func(n *Node) {
			if found == nil && samePath(n.Path, path) {
				found = n
			}
		})
	}
	return found
}

// Workspace is a folder with collections.
type Workspace struct{ Root string }

// Open creates the root folder if needed and returns the workspace.
func Open(root string) (*Workspace, error) {
	if err := os.MkdirAll(root, 0o755); err != nil {
		return nil, err
	}
	w := &Workspace{Root: root}
	if err := w.ensureGitignore(); err != nil {
		return nil, err
	}
	return w, nil
}

func (w *Workspace) ensureGitignore() error {
	path := filepath.Join(w.Root, ".gitignore")
	want := []string{"*" + secretsSuffix, localFile}
	data, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	have := map[string]bool{}
	for _, l := range strings.Split(string(data), "\n") {
		have[strings.TrimSpace(l)] = true
	}
	var add []string
	for _, l := range want {
		if !have[l] {
			add = append(add, l)
		}
	}
	if len(add) == 0 {
		return nil
	}
	out := string(data)
	if out != "" && !strings.HasSuffix(out, "\n") {
		out += "\n"
	}
	return writeFile(path, []byte(out+strings.Join(add, "\n")+"\n"), 0o644)
}

// Load reads all collections. A file that cannot be read goes to Tree.Errors.
func (w *Workspace) Load() (*Tree, error) {
	entries, err := os.ReadDir(w.Root)
	if err != nil {
		return nil, err
	}
	t := &Tree{}
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		dir := filepath.Join(w.Root, e.Name())
		if _, err := os.Stat(filepath.Join(dir, collectionFile)); err != nil {
			continue
		}
		n, errs := loadDir(dir, nil, KindCollection)
		t.Errors = append(t.Errors, errs...)
		t.Collections = append(t.Collections, n)
	}
	sortNodes(t.Collections)
	return t, nil
}

func loadDir(dir string, parent *Node, kind Kind) (*Node, []error) {
	n := &Node{Kind: kind, Path: dir, Parent: parent, Name: filepath.Base(dir)}
	var errs []error
	metaFile := folderFile
	if kind == KindCollection {
		metaFile = collectionFile
	}
	if data, err := os.ReadFile(filepath.Join(dir, metaFile)); err == nil {
		if err := yaml.Unmarshal(data, &n.Meta); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", filepath.Join(dir, metaFile), err))
		}
	}
	if n.Meta.Name != "" {
		n.Name = n.Meta.Name
	}
	n.Meta.Name = n.Name
	n.Order = n.Meta.Order

	entries, err := os.ReadDir(dir)
	if err != nil {
		return n, append(errs, err)
	}
	for _, e := range entries {
		name := e.Name()
		path := filepath.Join(dir, name)
		switch {
		case strings.HasPrefix(name, "."):
		case e.IsDir():
			if name == envDir {
				continue
			}
			c, cerrs := loadDir(path, n, KindFolder)
			errs = append(errs, cerrs...)
			n.Children = append(n.Children, c)
		case isRequestFile(name):
			data, err := os.ReadFile(path)
			if err != nil {
				errs = append(errs, err)
				continue
			}
			var req core.Request
			if err := yaml.Unmarshal(data, &req); err != nil {
				errs = append(errs, fmt.Errorf("%s: %w", path, err))
				continue
			}
			if req.Name == "" {
				req.Name = strings.TrimSuffix(name, ".yaml")
			}
			if req.Method == "" {
				req.Method = "GET"
			}
			n.Children = append(n.Children, &Node{Kind: KindRequest, Name: req.Name, Path: path, Parent: n, Req: &req, Order: req.Order})
		}
	}
	sortNodes(n.Children)
	return n, errs
}

func isRequestFile(name string) bool {
	if !strings.HasSuffix(name, ".yaml") || strings.HasSuffix(name, secretsSuffix) {
		return false
	}
	return name != collectionFile && name != folderFile && name != localFile
}

func sortNodes(list []*Node) {
	sort.SliceStable(list, func(i, j int) bool {
		a, b := list[i], list[j]
		if a.Order != b.Order {
			return a.Order < b.Order
		}
		if a.IsDir() != b.IsDir() {
			return a.IsDir()
		}
		return strings.ToLower(a.Name) < strings.ToLower(b.Name)
	})
}

// --- create, save ---

// NewCollection creates a collection and returns its path.
func (w *Workspace) NewCollection(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", errors.New("the name is empty")
	}
	dir := uniquePath(w.Root, slug(name), "")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	if err := writeYAML(filepath.Join(dir, collectionFile), core.Meta{Name: name}, 0o644); err != nil {
		return "", err
	}
	return dir, nil
}

// NewFolder creates a folder in a collection or folder and returns its path.
func (w *Workspace) NewFolder(parent *Node, name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", errors.New("the name is empty")
	}
	if parent == nil || !parent.IsDir() {
		return "", errors.New("a folder needs a collection or a folder as parent")
	}
	dir := uniquePath(parent.Path, slug(name), "")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	if err := writeYAML(filepath.Join(dir, folderFile), core.Meta{Name: name, Order: nextOrder(parent)}, 0o644); err != nil {
		return "", err
	}
	return dir, nil
}

// NewRequest creates a request in a collection or folder and returns its path.
func (w *Workspace) NewRequest(parent *Node, name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", errors.New("the name is empty")
	}
	if parent == nil || !parent.IsDir() {
		return "", errors.New("a request needs a collection or a folder as parent")
	}
	req := core.NewRequest(name)
	req.Order = nextOrder(parent)
	path := uniquePath(parent.Path, slug(name), ".yaml")
	if err := writeYAML(path, req, 0o644); err != nil {
		return "", err
	}
	return path, nil
}

func nextOrder(parent *Node) int {
	max := 0
	for _, c := range parent.Children {
		if c.Order > max {
			max = c.Order
		}
	}
	return max + 1
}

// SaveRequest writes the request of a node to its file.
func (w *Workspace) SaveRequest(n *Node) error {
	if n.Kind != KindRequest || n.Req == nil {
		return errors.New("not a request")
	}
	n.Req.Order = n.Order
	return writeYAML(n.Path, n.Req, 0o644)
}

// SaveMeta writes the data of a collection or folder.
func (w *Workspace) SaveMeta(n *Node) error {
	if !n.IsDir() {
		return errors.New("not a collection or a folder")
	}
	n.Meta.Name, n.Meta.Order = n.Name, n.Order
	file := folderFile
	if n.Kind == KindCollection {
		file = collectionFile
	}
	return writeYAML(filepath.Join(n.Path, file), n.Meta, 0o644)
}

// --- rename, duplicate, delete, move ---

// Rename changes the name of a node and renames its file or folder. It returns the new path.
func (w *Workspace) Rename(n *Node, name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", errors.New("the name is empty")
	}
	n.Name = name
	if n.Kind == KindRequest {
		if err := w.renameRequestData(n, name); err != nil {
			return "", err
		}
	} else if err := w.SaveMeta(n); err != nil {
		return "", err
	}
	dir := filepath.Dir(n.Path)
	ext := ""
	if n.Kind == KindRequest {
		ext = ".yaml"
	}
	if strings.EqualFold(slug(name)+ext, filepath.Base(n.Path)) {
		return n.Path, nil
	}
	dst := uniquePath(dir, slug(name), ext)
	if err := os.Rename(n.Path, dst); err != nil {
		return "", err
	}
	return dst, nil
}

func (w *Workspace) renameRequestData(n *Node, name string) error {
	n.Req.Name = name
	return w.SaveRequest(n)
}

// Duplicate copies a request or a folder. The copy is next to the original. It returns the path of the copy.
func (w *Workspace) Duplicate(n *Node) (string, error) {
	if n.Kind == KindCollection {
		return "", errors.New("cannot duplicate a collection")
	}
	dir := filepath.Dir(n.Path)
	name := n.Name + " copy"
	if n.Kind == KindRequest {
		dst := uniquePath(dir, slug(name), ".yaml")
		req := *n.Req
		req.Name = name
		req.Order = n.Order + 1
		return dst, writeYAML(dst, req, 0o644)
	}
	dst := uniquePath(dir, slug(name), "")
	if err := copyDir(n.Path, dst); err != nil {
		return "", err
	}
	var meta core.Meta
	if data, err := os.ReadFile(filepath.Join(dst, folderFile)); err == nil {
		_ = yaml.Unmarshal(data, &meta)
	}
	meta.Name, meta.Order = name, n.Order+1
	return dst, writeYAML(filepath.Join(dst, folderFile), meta, 0o644)
}

// Delete removes a node from the disk. It is not reversible: ask the user first.
func (w *Workspace) Delete(n *Node) error {
	if !w.inside(n.Path) {
		return fmt.Errorf("refusing to delete outside the workspace: %s", n.Path)
	}
	return os.RemoveAll(n.Path)
}

func (w *Workspace) inside(path string) bool {
	rel, err := filepath.Rel(w.Root, path)
	return err == nil && rel != "." && !strings.HasPrefix(rel, "..")
}

// Move puts a request or folder into newParent at the given index among its children.
// It returns the new path.
func (w *Workspace) Move(n *Node, newParent *Node, index int) (string, error) {
	if n.Kind == KindCollection {
		return "", errors.New("cannot move a collection")
	}
	if newParent == nil || !newParent.IsDir() {
		return "", errors.New("the target is not a collection or a folder")
	}
	if n.IsDir() && (samePath(newParent.Path, n.Path) || isUnder(newParent.Path, n.Path)) {
		return "", errors.New("cannot move a folder into itself")
	}
	dst := n.Path
	if !samePath(filepath.Dir(n.Path), newParent.Path) {
		ext := ""
		if n.Kind == KindRequest {
			ext = ".yaml"
		}
		dst = uniquePath(newParent.Path, strings.TrimSuffix(filepath.Base(n.Path), ext), ext)
		if err := os.Rename(n.Path, dst); err != nil {
			return "", err
		}
	}
	var paths []string
	for _, c := range newParent.Children {
		if !samePath(c.Path, n.Path) {
			paths = append(paths, c.Path)
		}
	}
	index = min(max(index, 0), len(paths))
	paths = append(paths[:index], append([]string{dst}, paths[index:]...)...)
	return dst, w.reorder(paths)
}

// Shift moves a node up (delta -1) or down (delta 1) among its siblings.
// It returns false when the node is already at the edge.
func (w *Workspace) Shift(n *Node, delta int) (bool, error) {
	if n.Parent == nil {
		return false, nil
	}
	sibs := n.Parent.Children
	idx := -1
	for i, s := range sibs {
		if s == n {
			idx = i
		}
	}
	to := idx + delta
	if idx < 0 || to < 0 || to >= len(sibs) {
		return false, nil
	}
	paths := make([]string, len(sibs))
	for i, s := range sibs {
		paths[i] = s.Path
	}
	paths[idx], paths[to] = paths[to], paths[idx]
	return true, w.reorder(paths)
}

// reorder writes the order number (1, 2, 3 ...) of each path. A file is written only when its order changes.
func (w *Workspace) reorder(paths []string) error {
	for i, p := range paths {
		order := i + 1
		info, err := os.Stat(p)
		if err != nil {
			return err
		}
		if info.IsDir() {
			file := filepath.Join(p, folderFile)
			var meta core.Meta
			if data, err := os.ReadFile(file); err == nil {
				_ = yaml.Unmarshal(data, &meta)
			}
			if meta.Name == "" {
				meta.Name = filepath.Base(p)
			}
			if meta.Order == order {
				continue
			}
			meta.Order = order
			if err := writeYAML(file, meta, 0o644); err != nil {
				return err
			}
			continue
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		var req core.Request
		if err := yaml.Unmarshal(data, &req); err != nil {
			return fmt.Errorf("%s: %w", p, err)
		}
		if req.Order == order {
			continue
		}
		req.Order = order
		if err := writeYAML(p, req, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// RemapPath returns the new path of a path after oldPrefix was renamed to newPrefix.
func RemapPath(path, oldPrefix, newPrefix string) (string, bool) {
	if samePath(path, oldPrefix) {
		return newPrefix, true
	}
	if isUnder(path, oldPrefix) {
		rel, _ := filepath.Rel(oldPrefix, path)
		return filepath.Join(newPrefix, rel), true
	}
	return path, false
}

// --- change detection ---

// Fingerprint returns a hash of the names, sizes and times of all files of the workspace.
// A different value means that a file changed.
func (w *Workspace) Fingerprint() (string, error) {
	h := sha256.New()
	err := filepath.WalkDir(w.Root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // a file may disappear during the walk
		}
		if d.IsDir() && d.Name() == ".git" {
			return filepath.SkipDir
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		fmt.Fprintf(h, "%s|%d|%d\n", path, info.Size(), info.ModTime().UnixNano())
		return nil
	})
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// --- helpers ---

func slug(name string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(strings.TrimSpace(name)) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '_':
			b.WriteRune(r)
			dash = false
		default:
			if !dash && b.Len() > 0 {
				b.WriteByte('-')
			}
			dash = true
		}
	}
	s := strings.Trim(b.String(), "-")
	if s == "" {
		s = "item"
	}
	return s
}

// uniquePath returns dir/base+ext, or dir/base-2+ext, and so on, for a path that does not exist.
func uniquePath(dir, base, ext string) string {
	p := filepath.Join(dir, base+ext)
	for i := 2; ; i++ {
		if _, err := os.Stat(p); errors.Is(err, fs.ErrNotExist) {
			return p
		}
		p = filepath.Join(dir, fmt.Sprintf("%s-%d%s", base, i, ext))
	}
}

func samePath(a, b string) bool {
	return filepath.Clean(a) == filepath.Clean(b)
}

func isUnder(path, dir string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && rel != "." && !strings.HasPrefix(rel, "..")
}

func copyDir(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return writeFile(target, data, 0o644)
	})
}

func writeYAML(path string, v any, perm os.FileMode) error {
	data, err := yaml.Marshal(v)
	if err != nil {
		return err
	}
	return writeFile(path, data, perm)
}

// writeFile writes to a temporary file and renames it, so a reader never sees a half-written file.
func writeFile(path string, data []byte, perm os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(name)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(name)
		return err
	}
	if err := os.Chmod(name, perm); err != nil {
		os.Remove(name)
		return err
	}
	if err := os.Rename(name, path); err != nil {
		os.Remove(name)
		return err
	}
	return nil
}
