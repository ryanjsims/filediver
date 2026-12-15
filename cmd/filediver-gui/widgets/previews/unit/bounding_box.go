package unit

import (
	"github.com/go-gl/mathgl/mgl32"
	preview_mats "github.com/xypwn/filediver/cmd/filediver-gui/widgets/previews/materials"
)

type boundingBox struct {
	primitive primitive
	extents   [2]mgl32.Vec3
	matrix    mgl32.Mat4
	boneIdx   uint8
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

func (u *boundingBox) generate() {
	u.primitive.generate(1)
	vertices := u.vertices()
	boneIndices := make([][][4]uint8, 1)
	boneWeights := make([]mgl32.Vec4, 0)
	for range 8 {
		boneIndices[0] = append(boneIndices[0], [4]uint8{u.boneIdx, 0, 0, 0})
		boneWeights = append(boneWeights, mgl32.Vec4{1.0, 0.0, 0.0, 0.0})
	}
	u.primitive.uploadObjectData(vertices[:], nil, nil, nil, nil, boneWeights, boneIndices)
	u.primitive.setupInstanceMatrices()
	u.primitive.loadIndices([][]uint32{aabbIndices[:]})
}
