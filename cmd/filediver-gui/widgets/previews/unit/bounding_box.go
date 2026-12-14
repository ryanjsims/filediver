package unit

import (
	"github.com/go-gl/mathgl/mgl32"
	preview_mats "github.com/xypwn/filediver/cmd/filediver-gui/widgets/previews/materials"
)

type boundingBox struct {
	primitive primitive
	extents   [2]mgl32.Vec3
	matrix    mgl32.Mat4
}

func (u *boundingBox) delete(ml *preview_mats.MaterialManager) {
	u.primitive.delete(ml)
	u.matrix = mgl32.Ident4()
	clear(u.extents[:])
}

var aabbIndices = [12 * 3]uint32{
	1, 2, 0,
	1, 3, 2,
	0, 6, 4,
	0, 2, 6,
	4, 7, 5,
	4, 6, 7,
	5, 3, 1,
	5, 7, 3,
	2, 3, 7,
	2, 7, 6,
	0, 4, 5,
	0, 5, 1,
}

func (u *boundingBox) vertices() [8]mgl32.Vec3 {
	return [8]mgl32.Vec3{
		{u.extents[0][0], u.extents[0][1], u.extents[0][2]},
		{u.extents[0][0], u.extents[0][1], u.extents[1][2]},
		{u.extents[0][0], u.extents[1][1], u.extents[0][2]},
		{u.extents[0][0], u.extents[1][1], u.extents[1][2]},
		{u.extents[1][0], u.extents[0][1], u.extents[0][2]},
		{u.extents[1][0], u.extents[0][1], u.extents[1][2]},
		{u.extents[1][0], u.extents[1][1], u.extents[0][2]},
		{u.extents[1][0], u.extents[1][1], u.extents[1][2]},
	}
}
