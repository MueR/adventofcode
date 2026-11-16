package scaffold

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/MueR/adventofcode/internal/api"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWrite(t *testing.T) {
	root := t.TempDir()
	d := Day{
		Year: 2025, Day: 3,
		Puzzle: &api.Puzzle{Markdown: "# hi\n", Samples: []string{"a`b\n12\n"}},
		Input:  []byte("1\n2\n"),
	}
	res, err := Write(root, d)
	require.NoError(t, err)
	assert.Len(t, res.Created, 4)

	test, err := os.ReadFile(filepath.Join(root, "2025/day03/main_test.go"))
	require.NoError(t, err)
	assert.Contains(t, string(test), `var example = "a`+"`"+`b\n12"`, "backtick sample is quoted and trimmed")

	// Second run keeps code and input, refreshes the README.
	main := filepath.Join(root, "2025/day03/main.go")
	require.NoError(t, os.WriteFile(main, []byte("mine"), 0o644))
	res, err = Write(root, d)
	require.NoError(t, err)
	assert.Len(t, res.Kept, 3)
	assert.Len(t, res.Updated, 1)
	b, _ := os.ReadFile(main)
	assert.Equal(t, "mine", string(b), "main.go must not be overwritten")

	_, err = Write(root, Day{Year: 2025, Day: 13})
	assert.Error(t, err, "2025 has 12 days")
}

// TestGeneratedCompiles scaffolds a day into a scratch module and vets it,
// proving the templates produce a working package.
func TestGeneratedCompiles(t *testing.T) {
	if testing.Short() {
		t.Skip("runs go vet")
	}
	root := t.TempDir()
	repo, err := filepath.Abs("../..")
	require.NoError(t, err)
	gomod := "module scaffoldtest\n\ngo 1.27\n\nrequire github.com/MueR/adventofcode v0.0.0\n\nreplace github.com/MueR/adventofcode => " + repo + "\n"
	require.NoError(t, os.WriteFile(filepath.Join(root, "go.mod"), []byte(gomod), 0o644))
	gosum, err := os.ReadFile(filepath.Join(repo, "go.sum"))
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(root, "go.sum"), gosum, 0o644))

	_, err = Write(root, Day{Year: 2026, Day: 1, Puzzle: &api.Puzzle{Samples: []string{"1\n2"}}})
	require.NoError(t, err)

	cmd := exec.Command("go", "vet", "-mod=mod", "./2026/day01")
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))
}
