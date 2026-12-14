package unit

import (
	"github.com/go-gl/gl/v4.3-core/gl"
	"github.com/go-gl/mathgl/mgl32"
	preview_mats "github.com/xypwn/filediver/cmd/filediver-gui/widgets/previews/materials"
	"github.com/xypwn/filediver/stingray"
	"github.com/xypwn/filediver/stingray/unit"
)

type skeleton struct {
	primitive primitive
	positions []mgl32.Vec3
}

func (s *skeleton) load(info *unit.Info, boneMap map[stingray.ThinHash]uint8) {
	skeletonVertices := make([]mgl32.Vec3, 0)
	skeletonBoneWeights := make([]mgl32.Vec4, 0)
	skeletonBoneIndices := make([][4]uint8, 0)
	skeletonIndices := make([]uint32, 0)
	root := info.Bones[0]
	var recurseSkeleton func(unit.Bone) uint32
	recurseSkeleton = func(curr unit.Bone) uint32 {
		currentVertex := uint32(len(skeletonVertices))
		skeletonVertices = append(skeletonVertices, curr.Matrix.Mul4x1(mgl32.Vec4{0.0, 0.0, 0.0, 1.0}).Vec3())
		if boneIdx, contains := boneMap[curr.NameHash]; contains {
			skeletonBoneWeights = append(skeletonBoneWeights, mgl32.Vec4{1.0, 0.0, 0.0, 0.0})
			skeletonBoneIndices = append(skeletonBoneIndices, [4]uint8{boneIdx})
		} else {
			skeletonBoneWeights = append(skeletonBoneWeights, mgl32.Vec4{1.0, 0.0, 0.0, 0.0})
			skeletonBoneIndices = append(skeletonBoneIndices, [4]uint8{0})
		}
		for _, idx := range curr.Children {
			childVertexIdx := recurseSkeleton(info.Bones[idx])
			skeletonIndices = append(skeletonIndices, currentVertex, childVertexIdx)
		}
		return currentVertex
	}
	recurseSkeleton(root)

	if len(skeletonIndices) > 0 {
		skeletonDataLength := len(skeletonVertices)*3*4 + len(skeletonBoneIndices)*4 + len(skeletonBoneWeights)*4*4
		offset := 0

		skeleton := primitive{}
		skeleton.generate(1)
		gl.BindVertexArray(skeleton.vao)
		gl.BindBuffer(gl.ARRAY_BUFFER, skeleton.vbo)
		gl.BufferData(gl.ARRAY_BUFFER, skeletonDataLength, nil, gl.STATIC_DRAW)

		gl.BufferSubData(gl.ARRAY_BUFFER, offset, len(skeletonVertices)*3*4, gl.Ptr(skeletonVertices))
		gl.VertexAttribPointerWithOffset(0, 3, gl.FLOAT, false, 3*4, uintptr(offset))
		gl.EnableVertexAttribArray(0)
		offset += len(skeletonVertices) * 3 * 4

		if len(skeletonBoneIndices) > 0 {
			gl.BufferSubData(gl.ARRAY_BUFFER, offset, len(skeletonBoneIndices)*4, gl.Ptr(skeletonBoneIndices))
			gl.VertexAttribIPointerWithOffset(14, 4, gl.UNSIGNED_BYTE, 4, uintptr(offset))
			gl.EnableVertexAttribArray(14)
			offset += len(skeletonBoneIndices) * 4

			gl.BufferSubData(gl.ARRAY_BUFFER, offset, len(skeletonBoneWeights)*4*4, gl.Ptr(skeletonBoneWeights))
			gl.VertexAttribPointerWithOffset(15, 4, gl.FLOAT, false, 4*4, uintptr(offset))
			gl.EnableVertexAttribArray(15)
			offset += len(skeletonBoneWeights) * 4 * 4
		}

		skeleton.loadIndices([][]uint32{skeletonIndices})
		skeleton.setupInstanceMatrices()

		skeleton.numVertices = int32(len(skeletonVertices))

		s.positions = skeletonVertices
		s.primitive = skeleton
	}

	gl.BindBuffer(gl.ARRAY_BUFFER, 0)
	gl.BindBuffer(gl.ELEMENT_ARRAY_BUFFER, 0)
	gl.BindVertexArray(0)
}

func (u *skeleton) delete(ml *preview_mats.MaterialManager) {
	u.primitive.delete(ml)
	u.positions = u.positions[:0]
}
