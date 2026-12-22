package app

import (
	"os"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"handler-one/apps/postcli/internal/store"
)

func clearText(h *harness, n int) {
	for i := 0; i < n; i++ {
		h.key("backspace")
	}
}

func TestCreateRequestKeyboard(t *testing.T) {
	h := newHarness(t)
	h.selectRow("Users")
	h.key("n")
	h.mustContain("New request in Users", "[ OK ]", "[ Cancel ]")
	clearText(h, len("New request"))
	h.typeText("get one")
	h.key("enter")
	if h.m.modal != nil {
		t.Fatalf("the dialog is still open: %q", h.m.modal.Err)
	}
	if !h.exists("API", "Users", "get one") {
		t.Fatal("the request file was not created")
	}
	if d := h.m.curDoc(); d == nil || d.node.Name != "get one" {
		t.Error("the new request must open")
	}
	if h.m.focus != fURL {
		t.Errorf("focus = %q, want the URL", h.m.focus)
	}
	n := h.node("API", "Users", "get one")
	if !strings.HasSuffix(n.Path, "get-one.yaml") {
		t.Errorf("path = %s", n.Path)
	}
	h.mustContain("get one")
}

func TestCreateRequestMouseOnly(t *testing.T) {
	h := newHarness(t)
	h.clickRow("Users")      // select the folder
	h.clickZone("side:plus") // the + button opens the menu
	h.mustContain("New request", "New folder", "Settings: headers")
	h.clickText("New request") // choose with the mouse
	h.mustContain("New request in Users")
	h.clickText("[ OK ]") // accept with the mouse
	if h.m.modal != nil {
		t.Fatalf("dialog still open: %q", h.m.modal.Err)
	}
	if !h.exists("API", "Users", "New request") {
		t.Error("request not created")
	}
}

func TestPromptCancelAndErrors(t *testing.T) {
	h := newHarness(t)
	h.key("n")
	clearText(h, 20)
	h.key("enter") // empty name
	if h.m.modal == nil || !strings.Contains(h.m.modal.Err, "empty") {
		t.Fatalf("an empty name must show an error, got %+v", h.m.modal)
	}
	h.mustContain("the name is empty")
	h.key("esc")
	if h.m.modal != nil {
		t.Error("esc must cancel")
	}
	h.key("n")
	h.clickText("[ Cancel ]")
	if h.m.modal != nil {
		t.Error("the Cancel button must close the dialog")
	}
	h.key("n")
	h.click(0, 0) // click outside
	if h.m.modal != nil {
		t.Error("a click outside must close the dialog")
	}
}

func TestCreateFolderAndCollection(t *testing.T) {
	h := newHarness(t)
	h.selectRow("API")
	h.key("N")
	clearText(h, len("New folder"))
	h.typeText("Orders")
	h.key("enter")
	if !h.exists("API", "Orders") {
		t.Error("folder not created")
	}
	h.m.setFocus(fSidebar)
	h.key("C")
	clearText(h, len("My collection"))
	h.typeText("Shop")
	h.key("enter")
	if !h.exists("Shop") {
		t.Error("collection not created")
	}
	h.mustContain("Shop")
	if h.m.side.selected().Name != "Shop" {
		t.Errorf("selected = %q", h.m.side.selected().Name)
	}
}

func TestRename(t *testing.T) {
	h := newHarness(t)
	d := h.open("API", "health")
	h.m.setFocus(fSidebar)
	h.selectRow("health")
	h.key("f2")
	h.mustContain("Rename health")
	clearText(h, 6)
	h.typeText("status")
	h.key("enter")
	if h.exists("API", "health") || !h.exists("API", "status") {
		t.Fatal("rename failed")
	}
	if d.node.Name != "status" || d.path != h.node("API", "status").Path {
		t.Errorf("the open tab must follow the rename: %q %q", d.node.Name, d.path)
	}
	if len(h.m.docs) != 1 {
		t.Errorf("docs = %d", len(h.m.docs))
	}
	// Rename a folder with an open request in it.
	h.open("API", "Users", "list")
	h.m.setFocus(fSidebar)
	h.selectRow("Users")
	h.key("r")
	clearText(h, 5)
	h.typeText("People")
	h.key("enter")
	if !h.exists("API", "People", "list") {
		t.Fatal("folder rename failed")
	}
	found := false
	for _, dd := range h.m.docs {
		if dd.node.Name == "list" && strings.Contains(dd.path, "people") {
			found = true
		}
	}
	if !found {
		t.Error("the open request in the folder must follow the rename")
	}
}

func TestDuplicate(t *testing.T) {
	h := newHarness(t)
	h.selectRow("health")
	h.key("D")
	if !h.exists("API", "health copy") {
		t.Fatal("duplicate failed")
	}
	if h.m.side.selected().Name != "health copy" {
		t.Errorf("selected = %q", h.m.side.selected().Name)
	}
	h.selectRow("Users")
	h.key("D")
	if !h.exists("API", "Users copy", "list") {
		t.Error("folder duplicate must copy the content")
	}
}

func TestDeleteAsksFirstAndEnterCancels(t *testing.T) {
	h := newHarness(t)
	h.open("API", "health")
	h.m.setFocus(fSidebar)
	h.selectRow("health")
	h.key("x")
	h.mustContain("Delete the request \"health\"", "[ Cancel ]", "[ Delete ]")
	h.key("enter") // the default button is Cancel
	if !h.exists("API", "health") {
		t.Fatal("enter must not delete")
	}
	h.key("x")
	h.key("esc")
	if !h.exists("API", "health") {
		t.Fatal("esc must not delete")
	}
	h.key("x")
	h.key("d") // the hotkey of the Delete button
	if h.exists("API", "health") {
		t.Fatal("the file must be deleted")
	}
	if len(h.m.docs) != 0 {
		t.Error("the open tab of a deleted request must close")
	}
	if h.m.side.selected() == nil {
		t.Error("a row must stay selected")
	}
}

func TestDeleteMouse(t *testing.T) {
	h := newHarness(t)
	h.rightClickRow("health") // context menu with the mouse
	h.mustContain("Open", "Rename", "Duplicate", "Delete")
	h.clickText("Delete")
	h.clickText("[ Delete ]")
	if h.exists("API", "health") {
		t.Error("request not deleted")
	}
}

func TestDeleteFolderClosesTabsInside(t *testing.T) {
	h := newHarness(t)
	h.open("API", "Users", "list")
	h.open("API", "health")
	h.m.setFocus(fSidebar)
	h.selectRow("Users")
	h.key("delete")
	h.key("d")
	if h.exists("API", "Users") {
		t.Fatal("folder not deleted")
	}
	if len(h.m.docs) != 1 || h.m.docs[0].node.Name != "health" {
		t.Errorf("docs = %d", len(h.m.docs))
	}
}

func TestOrderKeyboard(t *testing.T) {
	h := newHarness(t)
	h.clickRow("Users")
	h.selectRow("create")
	h.key("alt+up")
	users := h.node("API", "Users")
	if users.Children[0].Name != "create" {
		t.Errorf("order = %s, %s", users.Children[0].Name, users.Children[1].Name)
	}
	if h.m.side.selected().Name != "create" {
		t.Errorf("the selection must follow the node: %q", h.m.side.selected().Name)
	}
	h.key("alt+up") // edge
	h.mustContain("Already at the edge")
	h.key("alt+down")
	users = h.node("API", "Users")
	if users.Children[0].Name != "list" {
		t.Error("alt+down must move it back")
	}
}

func TestMoveIntoAndOutOfFolderKeyboard(t *testing.T) {
	h := newHarness(t)
	h.selectRow("health")
	h.key("alt+right") // the node above is the folder Users
	if !h.exists("API", "Users", "health") {
		t.Fatal("alt+right must move into the folder above")
	}
	h.mustContain("health")
	h.key("alt+left")
	if !h.exists("API", "health") || h.exists("API", "Users", "health") {
		t.Fatal("alt+left must move out of the folder")
	}
	// A request at the top of the collection cannot go out.
	h.key("alt+left")
	h.mustContain("Already at the top")
	// Nothing to move into when the item above is a request.
	h.selectRow("Users")
	h.key("alt+right")
	h.mustContain("no folder above")
}

func TestMoveFollowsOpenTab(t *testing.T) {
	h := newHarness(t)
	d := h.open("API", "health")
	h.m.setFocus(fSidebar)
	h.selectRow("health")
	h.key("alt+right")
	if d.path != h.node("API", "Users", "health").Path {
		t.Errorf("tab path = %s", d.path)
	}
}

func TestDragAndDropMouse(t *testing.T) {
	h := newHarness(t)
	h.clickRow("Users") // expand
	r := h.m.side.rect
	rowY := func(name string) int { return r.Y + h.rowOf(name) - h.m.side.top }
	// Drag "health" onto the folder: it moves into it.
	h.press(r.X+5, rowY("health"))
	h.motion(r.X+5, rowY("Users"))
	if h.m.dropRow != h.rowOf("Users") {
		t.Errorf("dropRow = %d", h.m.dropRow)
	}
	h.release(r.X+5, rowY("Users"))
	if !h.exists("API", "Users", "health") {
		t.Fatal("the drop must move the request into the folder")
	}
	h.mustContain("health")
	// Drag it onto the request "list": it goes before it.
	h.view()
	h.press(r.X+5, rowY("health"))
	h.motion(r.X+5, rowY("list"))
	h.release(r.X+5, rowY("list"))
	users := h.node("API", "Users")
	if users.Children[0].Name != "health" {
		t.Errorf("order = %v", []string{users.Children[0].Name, users.Children[1].Name, users.Children[2].Name})
	}
	// A click without motion does not move anything.
	h.press(r.X+5, rowY("create"))
	h.release(r.X+5, rowY("create"))
	if !h.exists("API", "Users", "create") {
		t.Error("click must not move")
	}
	// A collection cannot be dragged.
	h.press(r.X+5, rowY("API"))
	h.motion(r.X+5, rowY("health"))
	h.release(r.X+5, rowY("health"))
	if !h.exists("API", "Users", "health") {
		t.Error("collection drag must do nothing")
	}
}

func TestDragFolderIntoItselfIsRejected(t *testing.T) {
	h := newHarness(t)
	h.clickRow("Users")
	r := h.m.side.rect
	rowY := func(name string) int { return r.Y + h.rowOf(name) - h.m.side.top }
	h.press(r.X+5, rowY("Users"))
	h.motion(r.X+5, rowY("list"))
	h.release(r.X+5, rowY("list"))
	if !h.exists("API", "Users", "list") {
		t.Error("the folder must stay")
	}
}

func TestContextMenuKeyboard(t *testing.T) {
	h := newHarness(t)
	h.selectRow("Users")
	h.key("m")
	h.mustContain("Settings: headers", "New request", "Duplicate")
	h.key("esc")
	h.m.setFocus(fSidebar)
	// Menu: choose "Duplicate" with the keyboard.
	h.key("m")
	for h.m.modal.Count() > 0 {
		if it, _ := h.m.modal.Chosen(); it.Label == "Duplicate" {
			break
		}
		h.key("down")
	}
	h.key("enter")
	if !h.exists("API", "Users copy") {
		t.Error("menu action did not run")
	}
}

func TestExternalChangeReloadsTree(t *testing.T) {
	h := newHarness(t)
	h.open("API", "health")
	d := h.doc()
	n := h.node("API", "health")
	// Another program changes the file.
	h.writeFile(n.Path, "name: health\nmethod: POST\nurl: https://changed.test\n")
	h.writeFile(strings.TrimSuffix(n.Path, "health.yaml")+"extra.yaml", "name: extra\nmethod: GET\nurl: x\n")
	h.m.Update(fpMsg{fp: "first"}) // the first value is only the baseline
	h.m.Update(fpMsg{fp: "changed"})
	h.view()
	if !h.exists("API", "extra") {
		t.Fatal("test setup")
	}
	h.mustContain("extra", "Reloaded from disk")
	if d.url.Text() != "https://changed.test" || d.req.Method != "POST" || d.dirty {
		t.Errorf("an open, unchanged request must follow the disk: url=%q method=%q", d.url.Text(), d.req.Method)
	}
}

func TestExternalChangeKeepsUnsavedEdits(t *testing.T) {
	h := newHarness(t)
	h.open("API", "health")
	d := h.doc()
	h.typeText("my edit")
	if !d.dirty {
		t.Fatal("must be dirty")
	}
	n := h.node("API", "health")
	h.writeFile(n.Path, "name: health\nmethod: GET\nurl: https://disk.test\n")
	h.m.Update(fpMsg{fp: "x"})
	h.m.Update(fpMsg{fp: "y"})
	if d.url.Text() != "my edit" {
		t.Errorf("unsaved edits lost: %q", d.url.Text())
	}
	h.mustContain("changed on disk")
}

func TestExternalDeleteMarksTab(t *testing.T) {
	h := newHarness(t)
	h.open("API", "health")
	d := h.doc()
	n := h.node("API", "health")
	if err := os.Remove(n.Path); err != nil {
		t.Fatal(err)
	}
	h.m.Update(fpMsg{fp: "a"})
	h.m.Update(fpMsg{fp: "b"})
	if !d.gone {
		t.Error("the tab must be marked as gone")
	}
	// The user can still save it: the file comes back.
	h.typeText("x")
	h.key("ctrl+s")
	if !h.exists("API", "health") {
		t.Error("save must write the file again")
	}
}

func TestWatcherTickProducesFingerprintCommand(t *testing.T) {
	h := newHarness(t)
	_, cmd := h.m.Update(tickMsg{})
	if cmd == nil {
		t.Fatal("a tick must start a fingerprint check")
	}
	msg, ok := cmd().(fpMsg)
	if !ok || msg.fp == "" {
		t.Fatalf("got %#v", msg)
	}
	// The first fingerprint only sets the baseline.
	if _, cmd := h.m.Update(msg); cmd != nil {
		t.Error("with NoWatch the loop must stop")
	}
	if h.m.fp != msg.fp {
		t.Error("fingerprint not stored")
	}
	// A real change is detected.
	h.writeFile(h.node("API").Path+"/new.yaml", "name: new\nmethod: GET\nurl: x\n")
	_, cmd = h.m.Update(tickMsg{})
	h.m.Update(cmd())
	if !h.exists("API", "new") {
		t.Fatal("setup")
	}
	h.mustContain("new")
	if m, _ := New(Options{Workspace: h.ws}); m != nil {
		if m.Init() == nil {
			t.Error("the watcher must start by default")
		}
	}
}

var (
	_ = store.KindRequest
	_ = tea.KeyPressMsg{}
)
