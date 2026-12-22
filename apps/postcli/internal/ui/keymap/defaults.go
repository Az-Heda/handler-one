package keymap

// Action names.
const (
	Quit          Action = "quit"
	FocusNext     Action = "focus_next"
	FocusPrev     Action = "focus_prev"
	FocusSidebar  Action = "focus_sidebar"
	FocusRequest  Action = "focus_request"
	FocusResponse Action = "focus_response"
	ToggleSidebar Action = "toggle_sidebar"
	GrowSidebar   Action = "grow_sidebar"
	ShrinkSidebar Action = "shrink_sidebar"
	GrowRequest   Action = "grow_request"
	ShrinkRequest Action = "shrink_request"

	Send         Action = "send"
	Cancel       Action = "cancel"
	Save         Action = "save"
	CopyResponse Action = "copy_response"
	SaveResponse Action = "save_response"
	NewRequest   Action = "new_request"
	CloseDoc     Action = "close_doc"
	NextDoc      Action = "next_doc"
	PrevDoc      Action = "prev_doc"
	PinDoc       Action = "pin_doc"
	MoveDocLeft  Action = "move_doc_left"
	MoveDocRight Action = "move_doc_right"
	Search       Action = "search"
	SwitchEnv    Action = "switch_env"
	EditEnv      Action = "edit_env"
	ContextMenu  Action = "context_menu"
	SelectMethod Action = "select_method"
	NextReqTab   Action = "next_req_tab"
	PrevReqTab   Action = "prev_req_tab"
	Settings     Action = "settings"
	Zen          Action = "zen"
	InsertTab    Action = "insert_tab"
	EditExternal Action = "edit_external"
	OpenPager    Action = "open_pager"

	NavUp     Action = "nav_up"
	NavDown   Action = "nav_down"
	NavLeft   Action = "nav_left"
	NavRight  Action = "nav_right"
	NavPgUp   Action = "nav_page_up"
	NavPgDown Action = "nav_page_down"
	NavHome   Action = "nav_home"
	NavEnd    Action = "nav_end"
	NavSelect Action = "nav_select"

	TreeNewRequest    Action = "tree_new_request"
	TreeNewFolder     Action = "tree_new_folder"
	TreeNewCollection Action = "tree_new_collection"
	TreeRename        Action = "tree_rename"
	TreeDuplicate     Action = "tree_duplicate"
	TreeDelete        Action = "tree_delete"
	TreeMoveUp        Action = "tree_move_up"
	TreeMoveDown      Action = "tree_move_down"
	TreeMoveOut       Action = "tree_move_out"
	TreeMoveIn        Action = "tree_move_in"
)

// defaults is the ordered list of default bindings.
var defaults = []struct {
	Action Action
	Keys   []string
	Desc   string
}{
	{Quit, []string{"ctrl+q", "ctrl+c"}, "quit"},
	{FocusNext, []string{"tab"}, "next field"},
	{FocusPrev, []string{"shift+tab"}, "previous field"},
	{FocusSidebar, []string{"alt+1"}, "focus sidebar"},
	{FocusRequest, []string{"alt+2"}, "focus request"},
	{FocusResponse, []string{"alt+3"}, "focus response"},
	{ToggleSidebar, []string{"ctrl+b"}, "toggle sidebar"},
	{GrowSidebar, []string{"ctrl+right"}, "wider sidebar"},
	{ShrinkSidebar, []string{"ctrl+left"}, "narrower sidebar"},
	{GrowRequest, []string{"ctrl+down"}, "taller request pane"},
	{ShrinkRequest, []string{"ctrl+up"}, "shorter request pane"},

	{Send, []string{"ctrl+r", "ctrl+enter", "url:enter", "send:enter"}, "send request"},
	{Cancel, []string{"esc"}, "cancel request"},
	{Save, []string{"ctrl+s"}, "save request"},
	{CopyResponse, []string{"alt+c", "respbody:y"}, "copy response"},
	{SaveResponse, []string{"alt+o", "respbody:w"}, "save response to file"},
	{NewRequest, []string{"ctrl+n"}, "new request"},
	{CloseDoc, []string{"ctrl+w"}, "close tab"},
	{NextDoc, []string{"alt+."}, "next tab"},
	{PrevDoc, []string{"alt+,"}, "previous tab"},
	{PinDoc, []string{"alt+p"}, "pin or unpin tab"},
	{MoveDocLeft, []string{"doctabs:shift+left"}, "move tab left"},
	{MoveDocRight, []string{"doctabs:shift+right"}, "move tab right"},
	{Search, []string{"ctrl+k", "nontext:/"}, "search requests"},
	{SwitchEnv, []string{"ctrl+e"}, "switch environment"},
	{EditEnv, []string{"alt+e"}, "edit variables"},
	{ContextMenu, []string{"sidebar:m", "doctabs:m", "alt+m"}, "context menu"},
	{SelectMethod, []string{"method:enter", "method:space"}, "choose method"},
	{NextReqTab, []string{"alt+right"}, "next request tab"},
	{PrevReqTab, []string{"alt+left"}, "previous request tab"},
	{Settings, []string{"ctrl+,", "f10"}, "open the settings screen"},
	{Zen, []string{"alt+z"}, "zen mode"},
	{InsertTab, []string{"content:ctrl+t", "content2:ctrl+t"}, "insert spaces for a tab"},
	{EditExternal, []string{"content:ctrl+o", "content2:ctrl+o"}, "edit the text in the external editor"},
	{OpenPager, []string{"respbody:v"}, "view the response in the pager"},

	{NavUp, []string{"nontext:up", "nontext:k"}, "up"},
	{NavDown, []string{"nontext:down", "nontext:j"}, "down"},
	{NavLeft, []string{"nontext:left", "nontext:h"}, "left"},
	{NavRight, []string{"nontext:right", "nontext:l"}, "right"},
	{NavPgUp, []string{"nontext:pgup"}, "page up"},
	{NavPgDown, []string{"nontext:pgdown"}, "page down"},
	{NavHome, []string{"nontext:home", "nontext:g"}, "top"},
	{NavEnd, []string{"nontext:end", "nontext:G"}, "bottom"},
	{NavSelect, []string{"nontext:enter", "nontext:space"}, "select"},

	{TreeNewRequest, []string{"sidebar:n"}, "new request"},
	{TreeNewFolder, []string{"sidebar:N"}, "new folder"},
	{TreeNewCollection, []string{"sidebar:C"}, "new collection"},
	{TreeRename, []string{"sidebar:f2", "sidebar:r"}, "rename"},
	{TreeDuplicate, []string{"sidebar:D"}, "duplicate"},
	{TreeDelete, []string{"sidebar:delete", "sidebar:x"}, "delete"},
	{TreeMoveUp, []string{"sidebar:alt+up"}, "move up"},
	{TreeMoveDown, []string{"sidebar:alt+down"}, "move down"},
	{TreeMoveOut, []string{"sidebar:alt+left"}, "move out of folder"},
	{TreeMoveIn, []string{"sidebar:alt+right"}, "move into folder"},
}
