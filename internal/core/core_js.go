//go:build js && wasm

package core

import (
	"fmt"
	"syscall/js"
	"unsafe"

	"github.com/aethiopicuschan/cubism-go/internal/core/drawable"
	"github.com/aethiopicuschan/cubism-go/internal/core/moc"
	"github.com/aethiopicuschan/cubism-go/internal/core/parameter"
	"github.com/aethiopicuschan/cubism-go/internal/utils"
)

// jsCore binds Cubism Core for Web (live2dcubismcore.js), which the page
// has to load, and finish initializing, before NewCore is called.
type jsCore struct {
	csm    js.Value
	models map[uintptr]*jsModel
	nextID uintptr
}

// jsModel caches what does not change after a model is created. The typed
// arrays are views into the Core's heap, which the Core does not grow.
type jsModel struct {
	moc, model js.Value

	paramIDs    []string
	paramIndex  map[string]int
	paramValues js.Value
	partIDs     []string
	partIndex   map[string]int
	partOpacity js.Value

	drawables       js.Value
	drawableCount   int
	vertexPositions [][]drawable.Vector2
	positionViews   []js.Value
	opacities       []float32
	dynamicFlags    []byte
	renderOrders    []int32
}

// NewCore binds the global object named lib, Live2DCubismCore if lib is "".
func NewCore(lib string) (c Core, err error) {
	if lib == "" {
		lib = "Live2DCubismCore"
	}
	csm := js.Global().Get(lib)
	if csm.IsUndefined() || csm.IsNull() {
		return nil, fmt.Errorf("%s is not loaded", lib)
	}
	return &jsCore{csm: csm, models: map[uintptr]*jsModel{}}, nil
}

func (c *jsCore) GetVersion() string {
	return utils.ParseVersion(uint32(c.csm.Get("Version").Call("csmGetVersion").Int()))
}

func (c *jsCore) LoadMoc(buf []byte) (m moc.Moc, err error) {
	if len(buf) == 0 {
		err = fmt.Errorf("moc3 is empty")
		return
	}
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("failed to load moc3: %v", r)
		}
	}()
	u8 := js.Global().Get("Uint8Array").New(len(buf))
	js.CopyBytesToJS(u8, buf)
	ab := u8.Get("buffer")
	jsMoc := c.csm.Get("Moc").Call("fromArrayBuffer", ab)
	if jsMoc.IsNull() || jsMoc.IsUndefined() {
		err = fmt.Errorf("failed to revive moc3")
		return
	}
	if jsMoc.Call("hasMocConsistency", ab).Int() != 1 {
		jsMoc.Call("_release")
		err = fmt.Errorf("moc3 is not consistent")
		return
	}
	jsModelValue := c.csm.Get("Model").Call("fromMoc", jsMoc)
	if jsModelValue.IsNull() || jsModelValue.IsUndefined() {
		jsMoc.Call("_release")
		err = fmt.Errorf("failed to initialize model")
		return
	}
	jm := newJSModel(jsMoc, jsModelValue)
	c.nextID++
	c.models[c.nextID] = jm
	m.MocPtr = c.nextID
	m.ModelPtr = c.nextID
	return
}

func newJSModel(jsMoc, model js.Value) *jsModel {
	jm := &jsModel{moc: jsMoc, model: model}
	params := model.Get("parameters")
	jm.paramIDs = stringArray(params.Get("ids"))
	jm.paramIndex = indexOf(jm.paramIDs)
	jm.paramValues = params.Get("values")
	parts := model.Get("parts")
	jm.partIDs = stringArray(parts.Get("ids"))
	jm.partIndex = indexOf(jm.partIDs)
	jm.partOpacity = parts.Get("opacities")

	jm.drawables = model.Get("drawables")
	jm.drawableCount = jm.drawables.Get("count").Int()
	positions := jm.drawables.Get("vertexPositions")
	counts := jm.drawables.Get("vertexCounts")
	for i := range jm.drawableCount {
		jm.vertexPositions = append(jm.vertexPositions, make([]drawable.Vector2, counts.Index(i).Int()))
		jm.positionViews = append(jm.positionViews, byteView(positions.Index(i)))
	}
	jm.opacities = make([]float32, jm.drawableCount)
	jm.dynamicFlags = make([]byte, jm.drawableCount)
	jm.renderOrders = make([]int32, jm.drawableCount)
	return jm
}

func (c *jsCore) model(modelPtr uintptr) *jsModel {
	m, ok := c.models[modelPtr]
	if !ok {
		panic(fmt.Sprintf("cubism: unknown model %d", modelPtr))
	}
	return m
}

func (c *jsCore) GetDynamicFlags(modelPtr uintptr) (rs []drawable.DynamicFlag) {
	m := c.model(modelPtr)
	copyTyped(m.dynamicFlags, m.drawables.Get("dynamicFlags"))
	for _, f := range m.dynamicFlags {
		rs = append(rs, drawable.ParseDynamicFlag(f))
	}
	return
}

func (c *jsCore) GetOpacities(modelPtr uintptr) []float32 {
	m := c.model(modelPtr)
	copyTyped(m.opacities, m.drawables.Get("opacities"))
	return m.opacities
}

// GetVertexPositions returns buffers owned by the model, refreshed on every
// call, as the native Core returns views of its own memory.
func (c *jsCore) GetVertexPositions(modelPtr uintptr) [][]drawable.Vector2 {
	m := c.model(modelPtr)
	for i, v := range m.positionViews {
		copyBytes(m.vertexPositions[i], v)
	}
	return m.vertexPositions
}

func (c *jsCore) GetDrawables(modelPtr uintptr) (ds []drawable.Drawable) {
	m := c.model(modelPtr)
	d := m.drawables
	ids := stringArray(d.Get("ids"))
	constantFlags := make([]byte, m.drawableCount)
	copyTyped(constantFlags, d.Get("constantFlags"))
	textureIndices := make([]int32, m.drawableCount)
	copyTyped(textureIndices, d.Get("textureIndices"))
	dynamicFlags := c.GetDynamicFlags(modelPtr)
	opacities := c.GetOpacities(modelPtr)
	positions := c.GetVertexPositions(modelPtr)
	uvs := d.Get("vertexUvs")
	indices := d.Get("indices")
	masks := d.Get("masks")
	for i := range m.drawableCount {
		uv := make([]drawable.Vector2, len(positions[i]))
		copyTyped(uv, uvs.Index(i))
		idx := make([]uint16, indices.Index(i).Get("length").Int())
		copyTyped(idx, indices.Index(i))
		mask := make([]int32, masks.Index(i).Get("length").Int())
		copyTyped(mask, masks.Index(i))
		ds = append(ds, drawable.Drawable{
			Id:              ids[i],
			Texture:         textureIndices[i],
			VertexPositions: positions[i],
			VertexUvs:       uv,
			VertexIndices:   idx,
			ConstantFlag:    drawable.ParseConstantFlag(constantFlags[i]),
			DynamicFlag:     dynamicFlags[i],
			Opacity:         opacities[i],
			Masks:           mask,
		})
	}
	return
}

func (c *jsCore) GetParameters(modelPtr uintptr) (ps []parameter.Parameter) {
	m := c.model(modelPtr)
	params := m.model.Get("parameters")
	n := len(m.paramIDs)
	mins, maxs := make([]float32, n), make([]float32, n)
	defs, vals := make([]float32, n), make([]float32, n)
	copyTyped(mins, params.Get("minimumValues"))
	copyTyped(maxs, params.Get("maximumValues"))
	copyTyped(defs, params.Get("defaultValues"))
	copyTyped(vals, m.paramValues)
	for i, id := range m.paramIDs {
		ps = append(ps, parameter.Parameter{Id: id, Minimum: mins[i], Maximum: maxs[i], Default: defs[i], Current: vals[i]})
	}
	return
}

func (c *jsCore) GetParameterValue(modelPtr uintptr, id string) float32 {
	m := c.model(modelPtr)
	i, ok := m.paramIndex[id]
	if !ok {
		return 0
	}
	return float32(m.paramValues.Index(i).Float())
}

func (c *jsCore) SetParameterValue(modelPtr uintptr, id string, value float32) {
	m := c.model(modelPtr)
	if i, ok := m.paramIndex[id]; ok {
		m.paramValues.SetIndex(i, value)
	}
}

func (c *jsCore) GetPartIds(modelPtr uintptr) []string {
	return append([]string(nil), c.model(modelPtr).partIDs...)
}

func (c *jsCore) SetPartOpacity(modelPtr uintptr, id string, value float32) {
	m := c.model(modelPtr)
	if i, ok := m.partIndex[id]; ok {
		m.partOpacity.SetIndex(i, value)
	}
}

func (c *jsCore) GetSortedDrawableIndices(modelPtr uintptr) []int {
	m := c.model(modelPtr)
	copyTyped(m.renderOrders, m.drawables.Get("renderOrders"))
	rs := make([]int, len(m.renderOrders))
	for i, order := range m.renderOrders {
		rs[order] = i
	}
	return rs
}

func (c *jsCore) GetCanvasInfo(modelPtr uintptr) (size, origin drawable.Vector2, pixelsPerUnit float32) {
	info := c.model(modelPtr).model.Get("canvasinfo")
	size = drawable.Vector2{X: float32(info.Get("CanvasWidth").Float()), Y: float32(info.Get("CanvasHeight").Float())}
	origin = drawable.Vector2{X: float32(info.Get("CanvasOriginX").Float()), Y: float32(info.Get("CanvasOriginY").Float())}
	pixelsPerUnit = float32(info.Get("PixelsPerUnit").Float())
	return
}

func (c *jsCore) Update(modelPtr uintptr) {
	m := c.model(modelPtr)
	m.drawables.Call("resetDynamicFlags")
	m.model.Call("update")
}

func stringArray(v js.Value) []string {
	out := make([]string, v.Length())
	for i := range out {
		out[i] = v.Index(i).String()
	}
	return out
}

func indexOf(ids []string) map[string]int {
	m := make(map[string]int, len(ids))
	for i, id := range ids {
		m[id] = i
	}
	return m
}

// byteView returns a Uint8Array over the same memory as the typed array v,
// which is what js.CopyBytesToGo accepts.
func byteView(v js.Value) js.Value {
	return js.Global().Get("Uint8Array").New(v.Get("buffer"), v.Get("byteOffset"), v.Get("byteLength"))
}

// copyTyped copies the typed array src into dst, whose element type must
// have the same size and layout as src's (wasm and JS are little-endian).
func copyTyped[T any](dst []T, src js.Value) {
	copyBytes(dst, byteView(src))
}

func copyBytes[T any](dst []T, view js.Value) {
	if len(dst) == 0 {
		return
	}
	var zero T
	b := unsafe.Slice((*byte)(unsafe.Pointer(&dst[0])), len(dst)*int(unsafe.Sizeof(zero)))
	js.CopyBytesToGo(b, view)
}
