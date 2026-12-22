# Screens

These are text captures of the real views. The program renders them to text in a test, at a fixed terminal size. Colors are not shown. The demo repositories are small and made for this page.

### History view

```text
 gitlane  ~/demo  main
╭─ Branches & tags ──╮╭─ Commits (9) ────────────────────────────────────╮╭─ Commit ─────────────────────────╮
│* main              ││44c68d6 ●     [main] Change the greeti… 2026-12-14││44c68d60dfa6f47be64c6d50bcfbba9aa…│
│  feature/login     ││4fad46e ●─╮   [v0.1.0] Merge branch 'f… 2026-12-14││Test User <test@example.com>      │
│  fix/typo          ││9c67c0b │ ●   [feature/login] Return a… 2026-12-14││2026-12-14 10:57:52               │
│  v0.1.0            ││d8d4a1b │ ●   Add login form            2026-12-14││parents: 4fad46e                  │
│                    ││d2c312d ●─┼─╮ Merge branch 'fix/typo'   2026-12-14││                                  │
│                    ││2ba6050 │ │ ● [fix/typo] Fix the README 2026-12-14│╰──────────────────────────────────╯
│                    ││f9ea1d7 ●─┼─╯ Print a greeting          2026-12-14│╭─ Files (1) ──────────────────────╮
│                    ││716cac8 ●─╯   Add main package          2026-12-14││M main.go                         │
│                    ││587cb9d ●     Initial commit            2026-12-14││                                  │
│                    ││                                                  ││                                  │
│                    ││                                                  ││                                  │
│                    ││                                                  ││                                  │
╰────────────────────╯╰──────────────────────────────────────────────────╯╰──────────────────────────────────╯
╭─ Diff · main.go ───────────────────────────────────────────────────────────────────────────────────────────╮
│diff --git a/main.go b/main.go                                                                              │
│index 721e27b..99974d9 100644                                                                               │
│--- a/main.go                                                                                               │
│+++ b/main.go                                                                                               │
│@@ -2,4 +2,4 @@ package main                                                                                │
│                                                                                                            │
│ import "fmt"                                                                                               │
│                                                                                                            │
│-func main() { fmt.Println("hi") }                                                                          │
│+func main() { fmt.Println("hello") }                                                                       │
╰────────────────────────────────────────────────────────────────────────────────────────────────────────────╯
tab pane  ↓/j down  ↑/k up  o checkout  f fetch  F pull  P push  / search  w history/changes  ctrl+p commands…
```

### Changes view

```text
 gitlane  ~/demo  main
╭─ Unstaged (1) ───────────────────────────╮╭─ Diff · unstaged · notes.txt ──────────────────────────────────╮
│? notes.txt                               ││diff --git a/notes.txt b/notes.txt                              │
│                                          ││new file mode 100644                                            │
│                                          ││--- /dev/null                                                   │
│                                          ││+++ b/notes.txt                                                 │
│                                          ││@@ -0,0 +1,1 @@                                                 │
│                                          ││+todo                                                           │
│                                          ││                                                                │
╰──────────────────────────────────────────╯│                                                                │
╭─ Staged (1) ─────────────────────────────╮│                                                                │
│M main.go                                 ││                                                                │
│                                          ││                                                                │
│                                          ││                                                                │
│                                          ││                                                                │
│                                          ││                                                                │
│                                          ││                                                                │
│                                          ││                                                                │
╰──────────────────────────────────────────╯│                                                                │
╭─ Stashes (0) ────────────────────────────╮│                                                                │
│No stashes                                ││                                                                │
│                                          ││                                                                │
│                                          ││                                                                │
│                                          ││                                                                │
│                                          ││                                                                │
│                                          ││                                                                │
╰──────────────────────────────────────────╯╰────────────────────────────────────────────────────────────────╯
stage main.go: done
```

### Interactive rebase editor

```text
 gitlane  ~/demo  main
╭─ Interactive rebase after 97b5d3d Initial commit (4) ────────────────────────────────────────────╮
│pick   717ae4c Add package a                                                                      │
│fixup  38b815d Add package c                                                                      │
│pick   e9be10e Add package b                                                                      │
│pick   ca9102e Fix typo in b                                                                      │
│                                                                                                  │
│                                                                                                  │
│                                                                                                  │
│                                                                                                  │
│                                                                                                  │
│                                                                                                  │
│                                                                                                  │
│                                                                                                  │
╰──────────────────────────────────────────────────────────────────────────────────────────────────╯
p pick  s squash  f fixup  e edit  d drop  shift+↑↓ move  enter: start  esc cancel
```

### Conflict view

```text
 gitlane  ~/demo  main  MERGE IN PROGRESS (X: continue, x: abort)
╭─ greeting.txt · ours: HEAD · conflict 1 of 1, 0 resolved ────────────────────────────────────────╮
│Earth                                                                                             │
│                                                                                                  │
│                                                                                                  │
│                                                                                                  │
╰──────────────────────────────────────────────────────────────────────────────────────────────────╯
╭─ theirs: feature ────────────────────────────────────────────────────────────────────────────────╮
│Brave new world                                                                                   │
│                                                                                                  │
│                                                                                                  │
│                                                                                                  │
╰──────────────────────────────────────────────────────────────────────────────────────────────────╯
╭─ result: not chosen ─────────────────────────────────────────────────────────────────────────────╮
│Press o, t or b.                                                                                  │
│                                                                                                  │
│                                                                                                  │
│                                                                                                  │
╰──────────────────────────────────────────────────────────────────────────────────────────────────╯
o ours  t theirs  b both  ↑↓ conflict  enter: save and stage  esc cancel
```

### Blame

```text
 gitlane  ~/demo  main
╭─ Blame two.txt @ 175a77e (1) ────────────────────────────────────────────────────────────────────╮
│175a77e Test User    2026-12-14    1 │ two                                                        │
│                                                                                                  │
│                                                                                                  │
│                                                                                                  │
│                                                                                                  │
│                                                                                                  │
│                                                                                                  │
│                                                                                                  │
│                                                                                                  │
│                                                                                                  │
│                                                                                                  │
│                                                                                                  │
│                                                                                                  │
│                                                                                                  │
╰──────────────────────────────────────────────────────────────────────────────────────────────────╯
↑↓ move  enter: show in history  /: search  esc close
```

### Reflog

```text
 gitlane  ~/demo  main
╭─ Reflog (13) ──────────────────────────────────────────────────────────────────────────────────────────────╮
│HEAD@{0}   44c68d6 2026-12-14 10:57 commit: Change the greeting                                             │
│HEAD@{1}   4fad46e 2026-12-14 10:57 merge feature/login: Merge made by the 'ort' strategy.                  │
│HEAD@{2}   d2c312d 2026-12-14 10:57 merge fix/typo: Merge made by the 'ort' strategy.                       │
│HEAD@{3}   f9ea1d7 2026-12-14 10:57 checkout: moving from fix/typo to main                                  │
│HEAD@{4}   2ba6050 2026-12-14 10:57 commit: Fix the README                                                  │
│HEAD@{5}   f9ea1d7 2026-12-14 10:57 checkout: moving from main to fix/typo                                  │
│HEAD@{6}   f9ea1d7 2026-12-14 10:57 commit: Print a greeting                                                │
│HEAD@{7}   716cac8 2026-12-14 10:57 checkout: moving from feature/login to main                             │
│HEAD@{8}   9c67c0b 2026-12-14 10:57 commit: Return a result from login                                      │
╰────────────────────────────────────────────────────────────────────────────────────────────────────────────╯
╭─ Diff ─────────────────────────────────────────────────────────────────────────────────────────────────────╮
│diff --git a/main.go b/main.go                                                                              │
│index 721e27b..99974d9 100644                                                                               │
│--- a/main.go                                                                                               │
│+++ b/main.go                                                                                               │
│@@ -2,4 +2,4 @@ package main                                                                                │
│                                                                                                            │
│ import "fmt"                                                                                               │
│                                                                                                            │
│-func main() { fmt.Println("hi") }                                                                          │
│+func main() { fmt.Println("hello") }                                                                       │
│                                                                                                            │
│                                                                                                            │
│                                                                                                            │
╰────────────────────────────────────────────────────────────────────────────────────────────────────────────╯
↑↓ move  enter: branch here  e: reset here  o: checkout  tab: diff  esc close
```

### Command palette

```text
 gitlane  ~/demo  main
            ╭─ Command palette ────────────────────────────────────────────────────────╮
            │> re                                                                      │
            │                                                                          │
            │ r            reload                                                      │
            │ N/[          previous hunk                                               │
            │ S            stage / unstage current hunk                                │
            │ b            new branch here (and switch to it)                          │
            │ R            rename local branch                                         │
            │ m            merge into the current branch                               │
            │ u            set remote branch as upstream                               │
            │ v            revert this commit                                          │
            │ e            reset the current branch to this commit                     │
            │ B            rebase the current branch onto this branch or commit        │
            │                                                                          │
            │↑↓ choose    enter: run    esc: close                                     │
            ╰──────────────────────────────────────────────────────────────────────────╯
tab pane  ↓/j down  ↑/k up  o checkout  f fetch  F pull  P push  / search  w history/changes  ctrl+…
```

### Settings

```text
 gitlane  ~/demo  main
╭─ Settings (saved at once) ───────────────────────────────────────────────────────────────────────╮
│Behavior  Mouse (click and wheel)              off                                                │
│Behavior  Status refresh (ms, 0 = off)         2000                                               │
│View      Date format                          2006-01-02                                         │
│View      Tab width in diffs                   4                                                  │
│Layout    Commit list height (%)               55                                                 │
│Colors    added               light #008700       dark #5fd75f                                    │
│Colors    branch              light #008700       dark #87d787                                    │
╰──────────────────────────────────────────────────────────────────────────────────────────────────╯
↑↓ move  enter/→ change  ← back  colors: enter pick, tab light/dark, x reset  esc close
```

Short extract. The color rows show a color swatch before each value.

### Color picker

```text
╭─ Pick a color · Tailwind palette ────────────────────────────────────────────────────────────────╮
│          50  100 200 300 400 500 600 700 800 900 950                                             │
│blue           ◆   (each cell has the color of the shade as background)                           │
│                                                                                                  │
│ branch (dark): now #87d787   choose blue-100        #dbeafe                                      │
│ arrows: choose   enter: use   #: type a hex color   tab: light / dark   esc: back                │
╰──────────────────────────────────────────────────────────────────────────────────────────────────╯
```
