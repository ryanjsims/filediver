package unit

import (
	"github.com/go-gl/mathgl/mgl32"
	preview_mats "github.com/xypwn/filediver/cmd/filediver-gui/widgets/previews/materials"
)

type object struct {
	instanceMatrices []float32
	primitive        primitive
	boundingBox      boundingBox
	shown            bool
	shownDefault     bool
	selected         bool

	positions []mgl32.Vec3
	normals   []mgl32.Vec3

	name string
}

func (u *object) initDrawList() {
	if u.instanceMatrices == nil {
		u.instanceMatrices = make([]float32, 0)
	}
}

func (u *object) clearDrawList() {
	if u.instanceMatrices == nil {
		u.instanceMatrices = make([]float32, 0)
	} else {
		u.instanceMatrices = u.instanceMatrices[:0]
	}
}

func (u *object) delete(ml *preview_mats.MaterialManager) {
	u.primitive.delete(ml)
	u.boundingBox.delete(ml)
	u.instanceMatrices = u.instanceMatrices[:0]
	u.positions = u.positions[:0]
	u.normals = u.normals[:0]
}
