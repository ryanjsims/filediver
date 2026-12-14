package unit

import (
	"github.com/AllenDang/cimgui-go/imgui"
	fnt "github.com/xypwn/filediver/cmd/filediver-gui/fonts"
	"github.com/xypwn/filediver/cmd/filediver-gui/imutils"
	"github.com/xypwn/filediver/cmd/filediver-gui/widgets/previews/common"
	preview_mats "github.com/xypwn/filediver/cmd/filediver-gui/widgets/previews/materials"
	datalib "github.com/xypwn/filediver/datalibrary"
	"github.com/xypwn/filediver/datalibrary/enum"
	"github.com/xypwn/filediver/stingray"
	"github.com/xypwn/filediver/stingray/unit/material"
)

type model struct {
	override     stingray.FileID
	stateMachine stingray.FileID
	skeleton     skeleton

	objects        []object
	namesToObjects map[string]int
}

func (u *model) drawMaterialSettings(flags imgui.TreeNodeFlags) {
	for idx := range u.objects {
		color := imgui.StyleColorVec4(imgui.ColText)
		if !u.objects[idx].shown {
			color = imgui.StyleColorVec4(imgui.ColTextDisabled)
		}
		if !imutils.TreeNodeExcf(*color, flags, "%s %s", fnt.I.DeployedCode, u.objects[idx].name) {
			continue
		}

		var icon string
		if u.objects[idx].shown {
			icon = fnt.I.Visibility
		} else {
			icon = fnt.I.VisibilityOff
		}
		rootPos := imgui.CursorScreenPos()
		size := imgui.NewVec2(imgui.ContentRegionAvail().X, imgui.FontSize())
		imutils.Textcf(*color, "%v Toggle Visibility", icon)
		imgui.SetCursorScreenPos(rootPos)
		imgui.SetNextItemAllowOverlap()
		if imgui.InvisibleButton("btnMesh", size) {
			u.objects[idx].shown = !u.objects[idx].shown
		}
		for matIdx := range u.objects[idx].primitive.materials {
			u.objects[idx].primitive.materials[matIdx].DrawTree(flags, color, u.objects[idx].shown)
		}
		imgui.TreePop()
	}
}

func (u *model) reinit(defaultShown map[string]bool, ml *preview_mats.MaterialManager) {
	if u.objects == nil {
		u.objects = make([]object, 0)
		u.namesToObjects = make(map[string]int)
	}
	// If a user has hidden a mesh, don't unhide it when we update the asset overrides
	// but also make sure the correct mesh names are being used
	contained := make(map[string]int)
	remove := make([]int, 0)
	for idx := range u.objects {
		if _, contains := defaultShown[u.objects[idx].name]; !contains {
			u.objects[idx].delete(ml)
			remove = append(remove, idx)
			continue
		}
		contained[u.objects[idx].name] = idx
	}
	for name, shown := range defaultShown {
		if _, contains := contained[name]; !contains {
			u.objects = append(u.objects, object{
				shown:        shown,
				shownDefault: shown,
				selected:     shown,
				name:         name,
			})
		}
	}
	if len(remove) != 0 {
		offset := 0
		var newObjects []object
		for _, idx := range remove {
			newObjects = append(newObjects, u.objects[offset:idx]...)
			offset = idx
		}
		newObjects = append(newObjects, u.objects[offset:]...)
		u.objects = newObjects
	}
	for idx, object := range u.objects {
		u.namesToObjects[object.name] = idx
	}
}

func (u *model) init(defaultShown map[string]bool) {
	if u.objects == nil {
		u.objects = make([]object, 0)
		u.namesToObjects = make(map[string]int)
	}
	for name, shown := range defaultShown {
		u.namesToObjects[name] = len(u.objects)
		u.objects = append(u.objects, object{
			shown:        shown,
			shownDefault: shown,
			selected:     shown,
			name:         name,
		})
	}
}

func (u *model) deleteObjects(ml *preview_mats.MaterialManager) {
	for name := range u.objects {
		u.objects[name].primitive.delete(ml)
		u.objects[name].boundingBox.delete(ml)
	}
	u.skeleton.delete(ml)
}

func (u *model) delete(ml *preview_mats.MaterialManager) {
	u.deleteObjects(ml)
	u.override.Name.Value = 0
	u.stateMachine.Name.Value = 0
}

func (u *model) updateMaterials(fileID stingray.FileID, getResource common.GetResourceFunc, getOverride func(stingray.FileID) stingray.FileID, ml *preview_mats.MaterialManager, armorInfo *datalib.UnitData, selectedCamo enum.CamouflageType) {
	for mesh := range u.objects {
		object := u.objects[mesh]
		materials := object.primitive.materials
		for group := range materials {
			var mat *material.Material
			materialID := materials[group].ID()
			materialOverrideID := getOverride(materialID)
			if materialOverrideID != materials[group].GetOverride() {
				mat, _ = loadMaterialInfo(getResource, materialID)
				overrideLUTMaterial(mat, armorInfo, selectedCamo)
				name := materials[group].Name()
				shown := materials[group].Shown()

				material := ml.LoadMaterial(materialID, name, shown, mat, materials[group], fileID)
				override := materialID
				if getOverride != nil {
					override = getOverride(materialID)
				}
				material.SetOverride(override)
				materials[group] = material
			} else {
				mat, _ = loadMaterialInfo(getResource, materialOverrideID)
				ml.ReloadTextures(materials[group], mat)
			}
		}
		object.primitive.materials = materials
		u.objects[mesh] = object
	}
}

func (u *model) finalizeMaterials(ml *preview_mats.MaterialManager) error {
	for mesh := range u.objects {
		for group := range u.objects[mesh].primitive.materials {
			material := u.objects[mesh].primitive.materials[group]
			if err := ml.FinalizeMaterialTextures(material); err != nil {
				return err
			}
			u.objects[mesh].primitive.materials[group] = material
		}
	}
	return nil
}
