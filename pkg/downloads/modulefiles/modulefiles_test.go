package modulefiles

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func fixtureRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	write := func(path, content string) {
		full := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	run := func(args ...string) {
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com",
			"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	write("LICENSE", "license")
	write("NOTICE", "notice")
	write("catalog/aws/awsvpc/iac/tf/main.tf", "resource {}")
	write("catalog/aws/awsvpc/iac/tf/README.md", "docs")
	run("init", "-q")
	run("add", ".")
	run("commit", "-q", "-m", "first")
	return root
}

func TestADigestIgnoresDocumentationAndUntrackedFiles(t *testing.T) {
	root := fixtureRepo(t)
	dir := "catalog/aws/awsvpc/iac/tf"
	before, err := TerraformDigest(WorkingTree(root), dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, dir, "README.md"), []byte("new docs"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, dir, "terraform.tfstate"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	after, err := TerraformDigest(WorkingTree(root), dir)
	if err != nil {
		t.Fatal(err)
	}
	if before != after {
		t.Fatal("a README edit or an untracked file moved the module's digest")
	}
}

func TestACommitAndItsCheckoutShareOneDigest(t *testing.T) {
	root := fixtureRepo(t)
	dir := "catalog/aws/awsvpc/iac/tf"
	tree, err := TerraformDigest(WorkingTree(root), dir)
	if err != nil {
		t.Fatal(err)
	}
	commit, err := TerraformDigest(AtCommit(root, "HEAD"), dir)
	if err != nil {
		t.Fatal(err)
	}
	if tree != commit {
		t.Fatalf("working tree digest %s, commit digest %s", tree, commit)
	}
	if err := os.WriteFile(filepath.Join(root, dir, "main.tf"), []byte("resource { changed }"), 0o644); err != nil {
		t.Fatal(err)
	}
	moved, err := TerraformDigest(WorkingTree(root), dir)
	if err != nil {
		t.Fatal(err)
	}
	if moved == commit {
		t.Fatal("changing a module file left its digest unchanged")
	}
	still, err := TerraformDigest(AtCommit(root, "HEAD"), dir)
	if err != nil {
		t.Fatal(err)
	}
	if still != commit {
		t.Fatal("a commit's digest moved with the working tree")
	}
}
