package modulefiles

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Source is where a module's files are read from: the working tree, or the
// tree of one commit.
type Source interface {
	// Tracked lists the git-tracked files under path, repository-relative,
	// with forward slashes.
	Tracked(path string) ([]string, error)
	// Read returns a tracked file's content by its repository-relative path.
	Read(path string) ([]byte, error)
}

// WorkingTree reads the files git tracks in the checkout at root, as they are
// on disk now.
func WorkingTree(root string) Source {
	return workingTree{root: root}
}

// AtCommit reads the files of commit rev in the repository at root, as that
// commit recorded them, whatever the working tree holds.
func AtCommit(root, rev string) Source {
	return atCommit{root: root, rev: rev}
}

type workingTree struct{ root string }

func (w workingTree) Tracked(path string) ([]string, error) {
	return gitLines(w.root, "ls-files", "-z", "--", path)
}

func (w workingTree) Read(path string) ([]byte, error) {
	return os.ReadFile(filepath.Join(w.root, filepath.FromSlash(path)))
}

type atCommit struct{ root, rev string }

func (c atCommit) Tracked(path string) ([]string, error) {
	return gitLines(c.root, "ls-tree", "-r", "-z", "--name-only", c.rev, "--", path)
}

func (c atCommit) Read(path string) ([]byte, error) {
	return git(c.root, "show", c.rev+":"+path)
}

func gitLines(root string, args ...string) ([]string, error) {
	out, err := git(root, args...)
	if err != nil {
		return nil, err
	}
	var lines []string
	for _, line := range strings.Split(string(out), "\x00") {
		if line != "" {
			lines = append(lines, line)
		}
	}
	return lines, nil
}

func git(root string, args ...string) ([]byte, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = root
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}
