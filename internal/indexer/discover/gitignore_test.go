package discover

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// writeTree writes each file of files under dir. A path that ends in "/"
// is created as a directory.
func writeTree(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for rel, content := range files {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if rel[len(rel)-1] == '/' {
			if err := os.MkdirAll(p, 0o755); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// discoveredPaths returns the RelPath of each file Discover returns for root.
func discoveredPaths(t *testing.T, root string) []string {
	t.Helper()
	files, _, err := Discover(root)
	if err != nil {
		t.Fatalf("Discover(%s): %v", root, err)
	}
	paths := make([]string, 0, len(files))
	for _, f := range files {
		paths = append(paths, f.RelPath)
	}
	return paths
}

func TestGitignoreRules(t *testing.T) {
	tests := []struct {
		name string
		// setup writes the tree under dir and returns the index root.
		setup func(t *testing.T, dir string) string
		skip  []string
		keep  []string
	}{
		{
			name: "ignored build directory",
			setup: func(t *testing.T, dir string) string {
				writeTree(t, dir, map[string]string{".git/": "", ".gitignore": "target/\n", "target/debug/build/out.rs": "fn a() {}\n", "src/lib.rs": "fn b() {}\n"})
				return dir
			},
			skip: []string{"target/debug/build/out.rs"},
			keep: []string{"src/lib.rs"},
		},
		{
			name: "nested gitignore",
			setup: func(t *testing.T, dir string) string {
				writeTree(t, dir, map[string]string{".git/": "", "web/.gitignore": "dist\n", "web/dist/app.js": "a()\n", "web/src/app.js": "b()\n"})
				return dir
			},
			skip: []string{"web/dist/app.js"},
			keep: []string{"web/src/app.js"},
		},
		{
			name: "negated pattern",
			setup: func(t *testing.T, dir string) string {
				writeTree(t, dir, map[string]string{".git/": "", ".gitignore": "gen/*.go\n!gen/keep.go\n", "gen/a.go": "package gen\n", "gen/keep.go": "package gen\n"})
				return dir
			},
			skip: []string{"gen/a.go"},
			keep: []string{"gen/keep.go"},
		},
		{
			name: "pattern in info/exclude",
			setup: func(t *testing.T, dir string) string {
				writeTree(t, dir, map[string]string{".git/info/exclude": "scratch.py\n", "scratch.py": "x = 1\n", "app.py": "y = 2\n"})
				return dir
			},
			skip: []string{"scratch.py"},
			keep: []string{"app.py"},
		},
		{
			name: "pattern in the global excludes file",
			setup: func(t *testing.T, dir string) string {
				home := t.TempDir()
				t.Setenv("HOME", home)
				writeTree(t, home, map[string]string{".gitconfig": "[core]\n\texcludesFile = ~/.global-ignore\n", ".global-ignore": "*.local.ts\n"})
				writeTree(t, dir, map[string]string{".git/": "", "a.local.ts": "let a = 1\n", "a.ts": "let b = 2\n"})
				return dir
			},
			skip: []string{"a.local.ts"},
			keep: []string{"a.ts"},
		},
		{
			name: "index root below the work tree root",
			setup: func(t *testing.T, dir string) string {
				writeTree(t, dir, map[string]string{".git/": "", ".gitignore": "build/\n", "svc/build/gen.go": "package gen\n", "svc/main.go": "package main\n"})
				return filepath.Join(dir, "svc")
			},
			skip: []string{"build/gen.go"},
			keep: []string{"main.go"},
		},
		{
			name: "index root that an ignore rule matches",
			setup: func(t *testing.T, dir string) string {
				writeTree(t, dir, map[string]string{".git/": "", ".gitignore": "build/\n", "build/tool/.gitignore": "out/\n", "build/tool/main.go": "package main\n", "build/tool/out/a.go": "package out\n"})
				return filepath.Join(dir, "build", "tool")
			},
			skip: []string{"out/a.go"},
			keep: []string{"main.go"},
		},
		{
			name: "info/exclude in the common directory of a linked worktree",
			setup: func(t *testing.T, dir string) string {
				gitdir := filepath.Join(dir, "main", ".git", "worktrees", "wt")
				writeTree(t, dir, map[string]string{
					"main/.git/info/exclude":           "scratch.py\n",
					"main/.git/worktrees/wt/commondir": "../..\n",
					"wt/.git":                          "gitdir: " + gitdir + "\n",
					"wt/scratch.py":                    "x = 1\n",
					"wt/app.py":                        "y = 2\n",
				})
				return filepath.Join(dir, "wt")
			},
			skip: []string{"scratch.py"},
			keep: []string{"app.py"},
		},
		{
			name: "gitignore inside a linked worktree",
			setup: func(t *testing.T, dir string) string {
				writeTree(t, dir, map[string]string{
					"wt/.git":       "gitdir: ../main/.git/worktrees/wt\n",
					"wt/.gitignore": "out/\n",
					"wt/out/a.go":   "package out\n",
					"wt/a.go":       "package a\n",
				})
				return filepath.Join(dir, "wt")
			},
			skip: []string{"out/a.go"},
			keep: []string{"a.go"},
		},
		{
			name: "XDG_CONFIG_HOME/git/ignore",
			setup: func(t *testing.T, dir string) string {
				xdg := t.TempDir()
				t.Setenv("HOME", t.TempDir())
				t.Setenv("XDG_CONFIG_HOME", xdg)
				writeTree(t, xdg, map[string]string{"git/ignore": "*.tmp.go\n"})
				writeTree(t, dir, map[string]string{".git/": "", "x.tmp.go": "package x\n", "x.go": "package x\n"})
				return dir
			},
			skip: []string{"x.tmp.go"},
			keep: []string{"x.go"},
		},
		{
			name: "~/.config/git/ignore with XDG_CONFIG_HOME unset",
			setup: func(t *testing.T, dir string) string {
				home := t.TempDir()
				t.Setenv("HOME", home)
				t.Setenv("XDG_CONFIG_HOME", "")
				writeTree(t, home, map[string]string{".config/git/ignore": "*.tmp.go\n"})
				writeTree(t, dir, map[string]string{".git/": "", "x.tmp.go": "package x\n", "x.go": "package x\n"})
				return dir
			},
			skip: []string{"x.tmp.go"},
			keep: []string{"x.go"},
		},
		{
			name: "core.excludesFile set, so the XDG file is not read",
			setup: func(t *testing.T, dir string) string {
				home := t.TempDir()
				xdg := t.TempDir()
				t.Setenv("HOME", home)
				t.Setenv("XDG_CONFIG_HOME", xdg)
				writeTree(t, home, map[string]string{".gitconfig": "[core]\n\texcludesfile = ~/ex\n", "ex": "*.a.go\n"})
				writeTree(t, xdg, map[string]string{"git/ignore": "*.b.go\n"})
				writeTree(t, dir, map[string]string{".git/": "", "x.a.go": "package x\n", "x.b.go": "package x\n"})
				return dir
			},
			skip: []string{"x.a.go"},
			keep: []string{"x.b.go"},
		},
		{
			name: "unreadable info/exclude adds no rule and no error",
			setup: func(t *testing.T, dir string) string {
				writeTree(t, dir, map[string]string{".git/info/exclude": "app.py\n", ".gitignore": "scratch.py\n", "scratch.py": "x = 1\n", "app.py": "y = 2\n"})
				exclude := filepath.Join(dir, ".git", "info", "exclude")
				if err := os.Chmod(exclude, 0o000); err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { _ = os.Chmod(exclude, 0o644) })
				if f, err := os.Open(exclude); err == nil {
					f.Close()
					t.Skip("the test runs with permission to read a mode 0000 file")
				}
				return dir
			},
			skip: []string{"scratch.py"},
			keep: []string{"app.py"},
		},
		{
			name: "root-level name that starts with two dots",
			setup: func(t *testing.T, dir string) string {
				writeTree(t, dir, map[string]string{".git/": "", ".gitignore": "..scratch.py\n", "..scratch.py": "x = 1\n", "app.py": "y = 2\n"})
				return dir
			},
			skip: []string{"..scratch.py"},
			keep: []string{"app.py"},
		},
		{
			name: "gitignore with CRLF line ends",
			setup: func(t *testing.T, dir string) string {
				writeTree(t, dir, map[string]string{".git/": "", ".gitignore": "# build output\r\ntarget/\r\n", "target/a.rs": "fn a() {}\n", "src/lib.rs": "fn b() {}\n"})
				return dir
			},
			skip: []string{"target/a.rs"},
			keep: []string{"src/lib.rs"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := tt.setup(t, t.TempDir())
			got := discoveredPaths(t, root)
			for _, p := range tt.skip {
				if slices.Contains(got, p) {
					t.Errorf("Discover returned %s, want it skipped (got %v)", p, got)
				}
			}
			for _, p := range tt.keep {
				if !slices.Contains(got, p) {
					t.Errorf("Discover did not return %s (got %v)", p, got)
				}
			}
		})
	}
}

func TestNoWorkTreeAppliesNameRulesOnly(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{".gitignore": "out/\n", "out/a.go": "package out\n", "vendor/v.go": "package v\n"})
	if f, err := NewDirFilter(root); err != nil {
		t.Fatal(err)
	} else if f.ignore != nil {
		t.Skip("the temporary directory is inside a git work tree")
	}
	got := discoveredPaths(t, root)
	if !slices.Contains(got, "out/a.go") {
		t.Errorf("Discover did not return out/a.go (got %v)", got)
	}
	if slices.Contains(got, "vendor/v.go") {
		t.Errorf("Discover returned vendor/v.go, want the name rule to skip it (got %v)", got)
	}
}
