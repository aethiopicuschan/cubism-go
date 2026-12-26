package cubism

import (
	"encoding/json"
	"io/fs"
	"os"
	pathpkg "path"
	"path/filepath"

	"github.com/aethiopicuschan/cubism-go/internal/core"
	"github.com/aethiopicuschan/cubism-go/internal/model"
	"github.com/aethiopicuschan/cubism-go/internal/motion"
	"github.com/aethiopicuschan/cubism-go/sound"
	"github.com/aethiopicuschan/cubism-go/sound/disabled"
)

/*
The main body of cubism-go
*/
type Cubism struct {
	core core.Core
	// A function to load audio files
	LoadSound func(fp string) (s sound.Sound, err error)
	// A function to load audio files for models loaded with LoadModelFS
	LoadSoundFS func(fsys fs.FS, fp string) (s sound.Sound, err error)
}

// Constructor for the [Cubism] struct
func NewCubism(lib string) (c Cubism, err error) {
	c.core, err = core.NewCore(lib)
	return
}

// Load a model from model3.json
func (c *Cubism) LoadModel(path string) (m *Model, err error) {
	// Get the absolute path
	absPath, err := filepath.Abs(path)
	if err != nil {
		return
	}
	// Get the directory
	dir := filepath.Dir(absPath)
	src := modelSource{
		path: func(name string) string { return filepath.Join(dir, name) },
		readFile: func(p string) ([]byte, error) {
			return os.ReadFile(p)
		},
		loadSound: c.LoadSound,
	}
	return c.loadModel(src, filepath.Base(absPath))
}

// Load a model from model3.json in fsys, for example on js/wasm, where there
// is no OS filesystem. path and the paths in model3.json are slash-separated,
// and the paths the model returns (see [Model.GetTextures]) are paths in fsys.
// Motion sounds are loaded with LoadSoundFS.
func (c *Cubism) LoadModelFS(fsys fs.FS, path string) (m *Model, err error) {
	dir := pathpkg.Dir(path)
	src := modelSource{
		fsys: fsys,
		path: func(name string) string { return pathpkg.Join(dir, name) },
		readFile: func(p string) ([]byte, error) {
			return fs.ReadFile(fsys, p)
		},
	}
	if c.LoadSoundFS != nil {
		src.loadSound = func(fp string) (sound.Sound, error) {
			return c.LoadSoundFS(fsys, fp)
		}
	}
	return c.loadModel(src, pathpkg.Base(path))
}

// modelSource is where loadModel reads a model's files from.
type modelSource struct {
	// fsys is nil when the files are read from the OS filesystem.
	fsys fs.FS
	// path resolves a path written in model3.json.
	path      func(name string) string
	readFile  func(path string) ([]byte, error)
	loadSound func(fp string) (sound.Sound, error)
}

func (c *Cubism) loadModel(src modelSource, jsonName string) (m *Model, err error) {
	m = &Model{
		core:    c.core,
		opacity: 1.0,
		fsys:    src.fsys,
	}

	// Read model3.json
	buf, err := src.readFile(src.path(jsonName))
	if err != nil {
		return
	}
	// Convert to a structure compatible with version 3
	var mj model.ModelJson
	if err = json.Unmarshal(buf, &mj); err != nil {
		return
	}

	// Get the version information
	m.version = mj.Version
	// Resolve the paths of the texture images
	m.textures = mj.FileReferences.Textures
	for i := range m.textures {
		m.textures[i] = src.path(m.textures[i])
	}

	m.groups = mj.Groups
	m.hitAreas = mj.HitAreas

	// Load the moc3 file
	mocBuf, err := src.readFile(src.path(mj.FileReferences.Moc))
	if err != nil {
		return
	}
	m.moc, err = c.core.LoadMoc(mocBuf)
	if err != nil {
		return
	}
	// Get the Drawables
	ds := c.core.GetDrawables(m.moc.ModelPtr)
	for _, d := range ds {
		m.drawables = append(m.drawables, Drawable{
			Id:              d.Id,
			Texture:         m.textures[d.Texture],
			VertexPositions: d.VertexPositions,
			VertexUvs:       d.VertexUvs,
			VertexIndices:   d.VertexIndices,
			ConstantFlag:    d.ConstantFlag,
			DynamicFlag:     d.DynamicFlag,
			Opacity:         d.Opacity,
			Masks:           d.Masks,
		})
	}
	// Create map of Drawables
	m.drawablesMap = map[string]Drawable{}
	for _, d := range m.drawables {
		m.drawablesMap[d.Id] = d
	}
	// Get the sorted indices
	m.sortedIndices = c.core.GetSortedDrawableIndices(m.moc.ModelPtr)

	// Load the physics settings if they exist
	if mj.FileReferences.Physics != "" {
		buf, err = src.readFile(src.path(mj.FileReferences.Physics))
		if err != nil {
			return
		}
		if err = json.Unmarshal(buf, &m.physics); err != nil {
			return
		}
	}

	// Load the pose settings if they exist
	if mj.FileReferences.Pose != "" {
		buf, err = src.readFile(src.path(mj.FileReferences.Pose))
		if err != nil {
			return
		}
		if err = json.Unmarshal(buf, &m.pose); err != nil {
			return
		}
	}

	// Load the display info settings if they exist
	if mj.FileReferences.DisplayInfo != "" {
		buf, err = src.readFile(src.path(mj.FileReferences.DisplayInfo))
		if err != nil {
			return
		}
		if err = json.Unmarshal(buf, &m.cdi); err != nil {
			return
		}
	}

	// Load the expressions
	for _, exp := range mj.FileReferences.Expressions {
		buf, err = src.readFile(src.path(exp.File))
		if err != nil {
			return
		}
		var e model.ExpJson
		if err = json.Unmarshal(buf, &e); err != nil {
			return
		}
		e.Name = exp.Name
		m.exps = append(m.exps, e)
	}

	// Load the motion settings
	m.motions = map[string][]motion.Motion{}
	for name, motions := range mj.FileReferences.Motions {
		m.motions[name] = []motion.Motion{}
		for _, motion := range motions {
			buf, err = src.readFile(src.path(motion.File))
			if err != nil {
				return
			}
			var mtnJson model.MotionJson
			if err = json.Unmarshal(buf, &mtnJson); err != nil {
				return
			}
			fp := filepath.Base(motion.File)
			motion := mtnJson.ToMotion(fp, motion.FadeInTime, motion.FadeOutTime, motion.Sound)
			if motion.Sound != "" {
				soundPath := src.path(motion.Sound)
				// If no sound loader is set, don't play the sound
				if src.loadSound == nil {
					motion.LoadedSound, err = disabled.LoadSound(soundPath)
				} else {
					motion.LoadedSound, err = src.loadSound(soundPath)
				}
				if err != nil {
					return
				}
			}
			m.motions[name] = append(m.motions[name], motion)
		}
	}

	// Load user data if it exists
	if mj.FileReferences.UserData != "" {
		buf, err = src.readFile(src.path(mj.FileReferences.UserData))
		if err != nil {
			return
		}
		if err = json.Unmarshal(buf, &m.userdata); err != nil {
			return
		}
	}

	return
}
