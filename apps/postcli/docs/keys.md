# Key bindings

Each action has a name. A key binding connects keys to an action. Change bindings in the `keys` section of the configuration. See [configuration.md](configuration.md).

## Syntax

- A key is a name such as `ctrl+s`, `alt+left`, `f2`, `enter`, `space`, `tab`, `esc`, or a single character such as `n`. A single character keeps its case: `n` and `N` are different keys.
- A scope limits a key to one place: `sidebar:n`. Scopes: `sidebar`, `doctabs`, `method`, `url`, `send`, `reqtabs`, `kind`, `content`, `content2`, `resptabs`, `respbody`, `nontext` (no text field has the focus), `global` (default).
- A text field uses only global keys and keys with its own scope. It does not use `nontext` keys.
- A chord has several keys: `ctrl+x ctrl+s`.
- An action list replaces the default keys of the action. Two actions cannot use the same key in the same scope.

## Presets

Set `ui.keymap` to one of these values. The `keys` section is applied after the preset.

- `default`: the keys below.
- `vim`: adds `ctrl+d`, `ctrl+f` and `ctrl+u` for page movement and `Z Z` to quit (outside text fields).
- `emacs`: adds `ctrl+p`, `ctrl+n`, `ctrl+v` and `alt+v` for movement (outside text fields), and the chords `ctrl+x ctrl+s` (save), `ctrl+x ctrl+c` (quit) and `ctrl+x k` (close tab).

## Actions

The table is generated from the default bindings. A test checks that it is up to date.

<!-- actions:start -->
| Action | Keys | Description |
|---|---|---|
| `quit` | `ctrl+q` `ctrl+c` | quit |
| `focus_next` | `tab` | next field |
| `focus_prev` | `shift+tab` | previous field |
| `focus_sidebar` | `alt+1` | focus sidebar |
| `focus_request` | `alt+2` | focus request |
| `focus_response` | `alt+3` | focus response |
| `toggle_sidebar` | `ctrl+b` | toggle sidebar |
| `grow_sidebar` | `ctrl+right` | wider sidebar |
| `shrink_sidebar` | `ctrl+left` | narrower sidebar |
| `grow_request` | `ctrl+down` | taller request pane |
| `shrink_request` | `ctrl+up` | shorter request pane |
| `send` | `ctrl+r` `ctrl+enter` `url:enter` `send:enter` | send request |
| `cancel` | `esc` | cancel request |
| `save` | `ctrl+s` | save request |
| `copy_response` | `alt+c` `respbody:y` | copy response |
| `save_response` | `alt+o` `respbody:w` | save response to file |
| `new_request` | `ctrl+n` | new request |
| `close_doc` | `ctrl+w` | close tab |
| `next_doc` | `alt+.` | next tab |
| `prev_doc` | `alt+,` | previous tab |
| `pin_doc` | `alt+p` | pin or unpin tab |
| `move_doc_left` | `doctabs:shift+left` | move tab left |
| `move_doc_right` | `doctabs:shift+right` | move tab right |
| `search` | `ctrl+k` `nontext:/` | search requests |
| `switch_env` | `ctrl+e` | switch environment |
| `edit_env` | `alt+e` | edit variables |
| `context_menu` | `sidebar:m` `doctabs:m` `alt+m` | context menu |
| `select_method` | `method:enter` `method:space` | choose method |
| `next_req_tab` | `alt+right` | next request tab |
| `prev_req_tab` | `alt+left` | previous request tab |
| `settings` | `ctrl+,` `f10` | open the settings screen |
| `zen` | `alt+z` | zen mode |
| `insert_tab` | `content:ctrl+t` `content2:ctrl+t` | insert spaces for a tab |
| `edit_external` | `content:ctrl+o` `content2:ctrl+o` | edit the text in the external editor |
| `open_pager` | `respbody:v` | view the response in the pager |
| `nav_up` | `nontext:up` `nontext:k` | up |
| `nav_down` | `nontext:down` `nontext:j` | down |
| `nav_left` | `nontext:left` `nontext:h` | left |
| `nav_right` | `nontext:right` `nontext:l` | right |
| `nav_page_up` | `nontext:pgup` | page up |
| `nav_page_down` | `nontext:pgdown` | page down |
| `nav_home` | `nontext:home` `nontext:g` | top |
| `nav_end` | `nontext:end` `nontext:G` | bottom |
| `nav_select` | `nontext:enter` `nontext:space` | select |
| `tree_new_request` | `sidebar:n` | new request |
| `tree_new_folder` | `sidebar:N` | new folder |
| `tree_new_collection` | `sidebar:C` | new collection |
| `tree_rename` | `sidebar:f2` `sidebar:r` | rename |
| `tree_duplicate` | `sidebar:D` | duplicate |
| `tree_delete` | `sidebar:delete` `sidebar:x` | delete |
| `tree_move_up` | `sidebar:alt+up` | move up |
| `tree_move_down` | `sidebar:alt+down` | move down |
| `tree_move_out` | `sidebar:alt+left` | move out of folder |
| `tree_move_in` | `sidebar:alt+right` | move into folder |
<!-- actions:end -->
