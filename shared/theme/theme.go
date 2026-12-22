// Package theme holds the color themes that all applications share. Each application maps the
// slots of a palette to the parts of its interface.
package theme

import "slices"

// Default is the name of the theme without own settings.
const Default = "default"

// names lists the themes in display order.
var names = []string{Default, "nord", "dracula", "gruvbox", "solarized",
	"tokyonight", "catppuccin", "rosepine", "everforest", "kanagawa", "onedark", "blossom-pink", "pollen-gold", "spring-sky"}

// Palette holds the base colors of a theme as "#rrggbb". BG1 and BG2 are background colors.
// A palette has no color for normal text: use the color of the terminal.
type Palette struct {
	BG1, BG2, Muted, Red, Green, Blue, Cyan, Yellow, Magenta, Orange, Border string
}

// Names returns the theme names in display order.
func Names() []string { return slices.Clone(names) }

// Valid reports whether name is a theme.
func Valid(name string) bool { return slices.Contains(names, name) }

// Get returns the palette of a theme for a dark or a light background.
func Get(name string, dark bool) (Palette, bool) {
	p, ok := palettes[name]
	if !ok {
		return Palette{}, false
	}
	if dark {
		return p[1], true
	}
	return p[0], true
}

// palettes holds the light and the dark palette of each theme. The slots are in the order of
// the fields of Palette.
var palettes = map[string][2]Palette{
	Default: {
		{"#d7d7ff", "#5f5fd7", "#767676", "#d70000", "#008700", "#5f5fd7", "#008787", "#af8700", "#8700af", "#af5f00", "#a8a8a8"},
		{"#303060", "#5f5fd7", "#808080", "#ff5f5f", "#5fd75f", "#8787ff", "#5fd7d7", "#d7af5f", "#d787ff", "#ffaf5f", "#585858"},
	},
	"nord": {
		{"#d8dee9", "#81a1c1", "#6c7a96", "#a5424c", "#5a7d3f", "#5e81ac", "#3b7f93", "#9a7a1f", "#8a5b84", "#b0562f", "#aeb7c7"},
		{"#434c5e", "#5e81ac", "#7b88a1", "#bf616a", "#a3be8c", "#81a1c1", "#88c0d0", "#ebcb8b", "#b48ead", "#d08770", "#4c566a"},
	},
	"dracula": {
		{"#ddd8e8", "#9a8fd0", "#6b6f8a", "#cb3a3a", "#1f8a3a", "#6a4fc7", "#1a7f96", "#8a7a00", "#b83a86", "#b5611a", "#b9b3cc"},
		{"#44475a", "#6272a4", "#7c85b0", "#ff5555", "#50fa7b", "#bd93f9", "#8be9fd", "#f1fa8c", "#ff79c6", "#ffb86c", "#44475a"},
	},
	"gruvbox": {
		{"#ebdbb2", "#83a598", "#7c6f64", "#9d0006", "#79740e", "#076678", "#427b58", "#b57614", "#8f3f71", "#af3a03", "#bdae93"},
		{"#504945", "#458588", "#928374", "#fb4934", "#b8bb26", "#83a598", "#8ec07c", "#fabd2f", "#d3869b", "#fe8019", "#665c54"},
	},
	"solarized": {
		{"#eee8d5", "#268bd2", "#839496", "#dc322f", "#859900", "#268bd2", "#2aa198", "#b58900", "#d33682", "#cb4b16", "#93a1a1"},
		{"#073642", "#268bd2", "#657b83", "#dc322f", "#859900", "#268bd2", "#2aa198", "#b58900", "#d33682", "#cb4b16", "#586e75"},
	},
	"tokyonight": {
		{"#c4c8da", "#2e7de9", "#6c7086", "#c64363", "#587539", "#2e7de9", "#007197", "#8c6c3e", "#9854f1", "#b15c00", "#a8aecb"},
		{"#283457", "#3d59a1", "#737aa2", "#f7768e", "#9ece6a", "#7aa2f7", "#7dcfff", "#e0af68", "#bb9af7", "#ff9e64", "#3b4261"},
	},
	"catppuccin": {
		{"#ccd0da", "#8839ef", "#6c6f85", "#d20f39", "#40a02b", "#1e66f5", "#179299", "#b87514", "#cc58aa", "#e0590b", "#acb0be"},
		{"#45475a", "#7f5fc4", "#7f849c", "#f38ba8", "#a6e3a1", "#89b4fa", "#94e2d5", "#f9e2af", "#cba6f7", "#fab387", "#585b70"},
	},
	"rosepine": {
		{"#dfdad9", "#907aa9", "#797593", "#b4637a", "#4f7d5c", "#286983", "#3e7f8c", "#b06f12", "#907aa9", "#c0605a", "#cecacd"},
		{"#403d52", "#6e5a93", "#908caa", "#eb6f92", "#95b1a0", "#3e8fb0", "#9ccfd8", "#f6c177", "#c4a7e7", "#ebbcba", "#524f67"},
	},
	"everforest": {
		{"#e6e2cc", "#5c6a72", "#829181", "#d9413f", "#6f8a01", "#2f7fb0", "#2b8f69", "#b08500", "#c55a9c", "#d4651a", "#bdc3af"},
		{"#475258", "#5f7a52", "#859289", "#e67e80", "#a7c080", "#7fbbb3", "#83c092", "#dbbc7f", "#d699b6", "#e69875", "#4f585e"},
	},
	"kanagawa": {
		{"#d5cea3", "#4d699b", "#716e61", "#c84053", "#5a7a3a", "#4d699b", "#4e7a72", "#836f1f", "#b35b79", "#c25c00", "#a09f95"},
		{"#2d4f67", "#658594", "#727169", "#e46876", "#98bb6c", "#7e9cd8", "#7aa89f", "#e6c384", "#957fb8", "#ffa066", "#54546d"},
	},
	"onedark": {
		{"#e5e5e6", "#4078f2", "#7c7d84", "#e45649", "#3d8a3c", "#4078f2", "#0184bc", "#986801", "#a626a4", "#c25e00", "#c2c2c3"},
		{"#3e4451", "#4a6fb5", "#7f848e", "#e06c75", "#98c379", "#61afef", "#56b6c2", "#e5c07b", "#c678dd", "#d19a66", "#4b5263"},
	},
	"blossom-pink": {
		{"#f7dce6", "#c2517a", "#8c6f7c", "#a8323f", "#4f7a45", "#c2517a", "#2f6f8a", "#96690f", "#8a4f9e", "#a83a63", "#e3bccb"},
		{"#4a3444", "#a84f74", "#9a808e", "#e0707a", "#a8c99a", "#f2a7c3", "#9cc4d8", "#e9c58f", "#c9a0dc", "#e8799f", "#5e4456"},
	},
	"pollen-gold": {
		{"#f6e7b8", "#96690f", "#86775a", "#b03a2e", "#5c7a29", "#a87400", "#2f7268", "#8a6d00", "#94527a", "#b45309", "#ddcb98"},
		{"#453a22", "#8a6a14", "#968a6e", "#e5786d", "#b5c96a", "#e9b949", "#8fc9ae", "#f5d67b", "#d9a0c0", "#f0964b", "#5c4f30"},
	},
	"spring-sky": {
		{"#d6ebf7", "#2f7fae", "#687d8c", "#b8404f", "#3d7d55", "#1f78b4", "#137f86", "#8f6a10", "#7a5cad", "#b85c28", "#b7d3e3"},
		{"#24435a", "#3a7ca5", "#7c93a3", "#ee7f8b", "#9fd3a8", "#7cc6f2", "#86dcd9", "#f0d58c", "#b9a5e8", "#f2a97a", "#35566e"},
	},
}
