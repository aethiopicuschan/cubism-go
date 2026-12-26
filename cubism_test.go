//go:build darwin || freebsd || linux

package cubism_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"testing/fstest"

	"github.com/aethiopicuschan/cubism-go"
	"github.com/stretchr/testify/require"
)

const testModelJSON = `{
	"Version": 3,
	"FileReferences": {
		"Moc": "model.moc3",
		"Textures": ["model.2048/texture_00.png"]
	}
}`

func newTestCubism(t *testing.T) cubism.Cubism {
	t.Helper()
	cc, err := exec.LookPath("cc")
	if err != nil {
		t.Skip("native binding tests require a C compiler")
	}
	lib := filepath.Join(t.TempDir(), "core.so")
	args := []string{"-shared", "-fPIC"}
	if runtime.GOOS == "darwin" {
		args = []string{"-dynamiclib"}
	}
	args = append(args, "-DCORE_MAJOR=5", "-DOFFSCREEN_COUNT=0", "internal/core/testdata/core.c", "-o", lib)
	output, err := exec.Command(cc, args...).CombinedOutput()
	require.NoError(t, err, "%s", output)
	c, err := cubism.NewCubism(lib)
	require.NoError(t, err)
	return c
}

func TestLoadModelFS(t *testing.T) {
	c := newTestCubism(t)
	fsys := fstest.MapFS{
		"models/a/a.model3.json": {Data: []byte(testModelJSON)},
		"models/a/model.moc3":    {Data: []byte{1}},
	}
	m, err := c.LoadModelFS(fsys, "models/a/a.model3.json")
	require.NoError(t, err)
	require.Equal(t, []string{"models/a/model.2048/texture_00.png"}, m.GetTextures())
	require.Equal(t, fsys, m.GetFS())
	require.Len(t, m.GetDrawables(), 2)

	_, err = c.LoadModelFS(fsys, "models/missing/a.model3.json")
	require.Error(t, err)
}

func TestLoadModelUsesOSPaths(t *testing.T) {
	c := newTestCubism(t)
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "a.model3.json"), []byte(testModelJSON), 0600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "model.moc3"), []byte{1}, 0600))
	m, err := c.LoadModel(filepath.Join(dir, "a.model3.json"))
	require.NoError(t, err)
	require.Equal(t, []string{filepath.Join(dir, "model.2048", "texture_00.png")}, m.GetTextures())
	require.Nil(t, m.GetFS())
}
