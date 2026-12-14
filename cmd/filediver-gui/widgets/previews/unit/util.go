package unit

import (
	"bytes"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/xypwn/filediver/cmd/filediver-gui/widgets/previews/common"
	datalib "github.com/xypwn/filediver/datalibrary"
	"github.com/xypwn/filediver/datalibrary/enum"
	"github.com/xypwn/filediver/stingray"
	"github.com/xypwn/filediver/stingray/unit/material"
)

const filediverSkeleton = "filediver_skeleton"

var armorCamos = []enum.CamouflageType{
	enum.CamouflageType_Default,
	enum.CamouflageType_Arctic,
	enum.CamouflageType_Desert,
	enum.CamouflageType_Forest,
	enum.CamouflageType_Crimson,
}

// stingray coords to OpenGL coords
var stingrayToGLCoords = mgl32.Mat4FromRows(
	mgl32.Vec4{1, 0, 0, 0},
	mgl32.Vec4{0, 0, 1, 0},
	mgl32.Vec4{0, -1, 0, 0},
	mgl32.Vec4{0, 0, 0, 1},
)

var objectRegex = regexp.MustCompile(`^(g_)?(\w*?)_?(cull|shadow|rubble|rubble_shadow|debris|shadowmesh|c)?_?(\d*)?_?(LOD\d|lod\d|simple)?(_backpack|_partial)?$`)

// These hashes aren't actually known, so I'm shimming them so previews work
var vistaMeshes = map[stingray.ThinHash]string{
	{Value: 0xe199ef6a}: "g_slice_nne",
	{Value: 0xc3a99d14}: "g_slice_ne",
	{Value: 0x2673e969}: "g_slice_e",
	{Value: 0x3eb222e4}: "g_slice_se",
	{Value: 0x20996a53}: "g_slice_sse",
	{Value: 0x19885480}: "g_slice_ssw",
	{Value: 0x386d808c}: "g_slice_sw",
	{Value: 0xec717099}: "g_slice_w",
	{Value: 0x0157da28}: "g_slice_nw",
	{Value: 0x4101fd70}: "g_slice_nnw",
}

// There are some collision meshes which don't have their name separated by underscores,
// so we can use a regex instead
var collisionRegex = regexp.MustCompile(`(?i)(colli(s{1,2}ion|dable)|^coll$)`)

var UNIT = stingray.Sum("unit")
var SPEEDTREE = stingray.Sum("speedtree")
var PREFAB = stingray.Sum("prefab")
var LEVEL = stingray.Sum("level")
var MATERIAL = stingray.Sum("material")
var ANIMATION = stingray.Sum("animation")
var STATEMACHINE = stingray.Sum("state_machine")

func cmpHashStringsGenerator(lookupHash func(stingray.Hash) string, nodes map[stingray.Hash]hierarchyNode) func(a, b stingray.FileID) int {
	return func(a, b stingray.FileID) int {
		aString := lookupHash(a.Name)
		bString := lookupHash(b.Name)
		if nodes != nil {
			aString = nodes[a.Name].name
			bString = nodes[b.Name].name
		}
		return strings.Compare(aString, bString)
	}
}

func sum(s []int32) (result int32) {
	result = 0
	for _, val := range s {
		result += val
	}
	return
}

func materialShown(slot string) bool {
	return !strings.Contains(slot, "gibs") && slot != "transparent"
}

func meshShown(object string) bool {
	chunks := strings.Split(strings.ToLower(object), "_")
	return (strings.HasPrefix(object, "0x") ||
		!(strings.Contains(object, "shadow") || // There are no (known) mesh names containing "shadow" that should be displayed
			strings.HasPrefix(object, "c_") ||
			strings.HasSuffix(object, "_c") ||
			slices.Contains(chunks, "cull") ||
			slices.Contains(chunks, "culling") ||
			collisionRegex.MatchString(object) ||
			(strings.HasSuffix(object, "rubble") && !slices.Contains(chunks, "rock")) ||
			(strings.HasSuffix(object, "rubble") && !slices.Contains(chunks, "cave")) ||
			(strings.HasSuffix(object, "rubble") && !slices.Contains(chunks, "ice")) ||
			(strings.HasPrefix(object, "rubble") && !slices.Contains(chunks, "rock")) ||
			strings.HasSuffix(object, "debris") ||
			object == "ai_blocker" ||
			object == "v" ||
			strings.HasPrefix(object, "v_") ||
			object == "navigation"))
}

func loadMaterialInfo(getResource common.GetResourceFunc, materialID stingray.FileID) (*material.Material, error) {
	if materialID.Name.Value == 0x0 {
		return nil, fmt.Errorf("nil material")
	}
	matData, ok, err := getResource(materialID, stingray.DataMain)
	if err != nil {
		return nil, fmt.Errorf("load material %v.material: %w", materialID.Name, err)
	}
	if !ok {
		return nil, fmt.Errorf("load material %v.material does not exist", materialID.Name)
	}
	return material.LoadMain(bytes.NewReader(matData))
}

func overrideLUTMaterial(mat *material.Material, armorInfo *datalib.UnitData, camo enum.CamouflageType) {
	if mat == nil || mat.Textures == nil || armorInfo == nil {
		return
	}
	material_lut := stingray.Sum("material_lut").Thin()
	pattern_lut := stingray.Sum("pattern_lut").Thin()
	cape_lut := stingray.Sum("cape_lut").Thin()
	cape_gradient := stingray.Sum("cape_gradient").Thin()
	cape_nac := stingray.Sum("cape_nac").Thin()
	id_masks_array := stingray.Sum("id_masks_array").Thin()
	decal_scalar_fields := stingray.Sum("decal_scalar_fields").Thin()
	base_data := stingray.Sum("base_data").Thin()
	decal_sheet := stingray.Sum("decal_sheet").Thin()
	if _, contains := mat.Textures[material_lut]; contains && armorInfo.MaterialLut.Value != 0 {
		mat.Textures[material_lut] = armorInfo.MaterialLut
		for _, camoflagePiece := range armorInfo.CamoflagePieces {
			if camo == enum.CamouflageType_None || camo == enum.CamouflageType_Default {
				break
			}
			if camo == camoflagePiece.CamoflageType {
				mat.Textures[material_lut] = camoflagePiece.MaterialLut
				break
			}
		}
	}
	if _, contains := mat.Textures[pattern_lut]; contains && armorInfo.PatternLut.Value != 0 {
		mat.Textures[pattern_lut] = armorInfo.PatternLut
	}
	if _, contains := mat.Textures[cape_lut]; contains && armorInfo.CapeLut.Value != 0 {
		mat.Textures[cape_lut] = armorInfo.CapeLut
	}
	if _, contains := mat.Textures[cape_gradient]; contains && armorInfo.CapeGradient.Value != 0 {
		mat.Textures[cape_gradient] = armorInfo.CapeGradient
	}
	if _, contains := mat.Textures[cape_nac]; contains && armorInfo.CapeNac.Value != 0 {
		mat.Textures[cape_nac] = armorInfo.CapeNac
	}
	if _, contains := mat.Textures[base_data]; contains && armorInfo.BaseData.Value != 0 {
		mat.Textures[base_data] = armorInfo.BaseData
	}
	if _, contains := mat.Textures[decal_sheet]; contains && armorInfo.DecalSheet.Value != 0 {
		mat.Textures[decal_sheet] = armorInfo.DecalSheet
	}

	// id masks and decal scalar fields are the same texture, just named differently for armors and capes
	if _, contains := mat.Textures[id_masks_array]; contains && armorInfo.DecalScalarFields.Value != 0 {
		mat.Textures[id_masks_array] = armorInfo.DecalScalarFields
	}
	if _, contains := mat.Textures[decal_scalar_fields]; contains && armorInfo.DecalScalarFields.Value != 0 {
		mat.Textures[decal_scalar_fields] = armorInfo.DecalScalarFields
	}
}
