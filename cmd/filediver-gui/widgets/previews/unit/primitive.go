package unit

import (
	"fmt"

	"github.com/go-gl/gl/v4.3-core/gl"
	"github.com/go-gl/mathgl/mgl32"
	preview_mats "github.com/xypwn/filediver/cmd/filediver-gui/widgets/previews/materials"
	"github.com/xypwn/filediver/stingray"
)

type primitive struct {
	vao       uint32   // vertex array object
	ibos      []uint32 // index buffer objects
	vbo       uint32   // vertex buffer object
	imbo      uint32   // instance matrices buffer object
	materials []preview_mats.Material
	wireframe preview_mats.Material
	normalVis preview_mats.Material
	matrix    mgl32.Mat4
	name      stingray.Hash

	numVertices        int32
	numIndices         []int32
	numInstances       int32
	indexType          []uint32
	hasVisibilityMasks int32
}

func (obj *primitive) generate(numIbos int32) {
	gl.GenVertexArrays(1, &obj.vao)
	gl.GenBuffers(1, &obj.vbo)
	if numIbos > 0 {
		obj.ibos = make([]uint32, numIbos)
		obj.numIndices = make([]int32, numIbos)
		gl.GenBuffers(numIbos, &obj.ibos[0])
	}
	gl.GenBuffers(1, &obj.imbo)
	obj.numInstances = -1

	gl.BindVertexArray(obj.vao)
	defer gl.BindVertexArray(0)

	gl.BindBuffer(gl.ARRAY_BUFFER, obj.vbo)
	defer gl.BindBuffer(gl.ARRAY_BUFFER, 0)

	gl.BindBuffer(gl.ARRAY_BUFFER, obj.imbo)
	defer gl.BindBuffer(gl.ARRAY_BUFFER, 0)
}

func (obj *primitive) delete(ml *preview_mats.MaterialManager) {
	gl.DeleteVertexArrays(1, &obj.vao)
	gl.DeleteBuffers(1, &obj.vbo)
	gl.DeleteBuffers(1, &obj.imbo)
	if len(obj.ibos) > 0 {
		gl.DeleteBuffers(int32(len(obj.ibos)), &obj.ibos[0])
	}
	for _, material := range obj.materials {
		ml.DeleteMaterial(material)
	}
	ml.DeleteMaterial(obj.wireframe)
	ml.DeleteMaterial(obj.normalVis)
}

func (obj *primitive) uploadObjectData(positions, normals, bitangents []mgl32.Vec3, uvCoords [][]mgl32.Vec2, tangents, boneWeights []mgl32.Vec4, boneIndices [][][4]uint8) {
	obj.numVertices = int32(len(positions))

	gl.BindVertexArray(obj.vao)

	positionsSize := len(positions) * 3 * 4
	normalsSize := len(normals) * 3 * 4
	uvsSize := 0
	if len(uvCoords) > 0 {
		uvsSize = len(uvCoords[0]) * 2 * 4
	}
	tangentsSize := len(tangents) * 4 * 4
	bitangentsSize := len(bitangents) * 3 * 4
	boneIndicesSize := 0
	if len(boneIndices) > 0 {
		boneIndicesSize = len(boneIndices[0]) * 4
	}
	boneWeightsSize := len(boneWeights) * 4 * 4

	gl.BindBuffer(gl.ARRAY_BUFFER, obj.vbo)
	gl.BufferData(gl.ARRAY_BUFFER, positionsSize+normalsSize+uvsSize*min(len(uvCoords), 3)+tangentsSize+bitangentsSize+boneIndicesSize+boneWeightsSize, nil, gl.STATIC_DRAW)
	offset := 0
	//
	gl.BufferSubData(gl.ARRAY_BUFFER, offset, positionsSize, gl.Ptr(positions))
	gl.VertexAttribPointerWithOffset(0, 3, gl.FLOAT, false, 3*4, uintptr(offset))
	gl.EnableVertexAttribArray(0)
	offset += positionsSize

	if normalsSize > 0 {
		gl.BufferSubData(gl.ARRAY_BUFFER, offset, normalsSize, gl.Ptr(normals))
		gl.VertexAttribPointerWithOffset(1, 3, gl.FLOAT, true, 3*4, uintptr(offset))
		gl.EnableVertexAttribArray(1)
		offset += normalsSize
	}

	if tangentsSize > 0 {
		gl.BufferSubData(gl.ARRAY_BUFFER, offset, tangentsSize, gl.Ptr(tangents))
		gl.VertexAttribPointerWithOffset(2, 3, gl.FLOAT, true, 4*4, uintptr(offset))
		gl.EnableVertexAttribArray(2)
		offset += tangentsSize
	}

	if bitangentsSize > 0 {
		gl.BufferSubData(gl.ARRAY_BUFFER, offset, bitangentsSize, gl.Ptr(bitangents))
		gl.VertexAttribPointerWithOffset(3, 3, gl.FLOAT, true, 3*4, uintptr(offset))
		gl.EnableVertexAttribArray(3)
		offset += bitangentsSize
	}

	for layer, uvcoords := range uvCoords[:min(len(uvCoords), 3)] {
		index := uint32(4 + layer)
		uvsSize := len(uvcoords) * 2 * 4
		fmt.Printf("size %v offset %v index %v\n", uvsSize, offset, index)
		gl.BufferSubData(gl.ARRAY_BUFFER, offset, uvsSize, gl.Ptr(uvcoords))
		gl.VertexAttribPointerWithOffset(index, 2, gl.FLOAT, false, 2*4, uintptr(offset))
		gl.EnableVertexAttribArray(index)
		offset += uvsSize
	}

	if boneIndicesSize > 0 {
		gl.BufferSubData(gl.ARRAY_BUFFER, offset, boneIndicesSize, gl.Ptr(boneIndices[0]))
		gl.VertexAttribIPointerWithOffset(14, 4, gl.UNSIGNED_BYTE, 4, uintptr(offset))
		gl.EnableVertexAttribArray(14)
		offset += boneIndicesSize

		gl.BufferSubData(gl.ARRAY_BUFFER, offset, boneWeightsSize, gl.Ptr(boneWeights))
		gl.VertexAttribPointerWithOffset(15, 4, gl.FLOAT, false, 4*4, uintptr(offset))
		gl.EnableVertexAttribArray(15)
		offset += boneWeightsSize
	}
}

func (obj *primitive) loadIndices(indices [][]uint32) {
	obj.numIndices = make([]int32, len(indices))
	obj.indexType = make([]uint32, len(indices))
	for group := range indices {
		gl.BindBuffer(gl.ELEMENT_ARRAY_BUFFER, obj.ibos[group])
		gl.BufferData(gl.ELEMENT_ARRAY_BUFFER, len(indices[group])*4, gl.Ptr(indices[group]), gl.STATIC_DRAW)
		obj.numIndices[group] = int32(len(indices[group]))
		obj.indexType[group] = gl.UNSIGNED_INT
	}

	//gl.BindBuffer(gl.ELEMENT_ARRAY_BUFFER, 0)
}

func (obj *primitive) setupInstanceMatrices() {
	// Setup instance model/normal matrix attributes
	gl.BindBuffer(gl.ARRAY_BUFFER, obj.imbo)
	defer gl.BindBuffer(gl.ARRAY_BUFFER, 0)

	gl.EnableVertexAttribArray(7)
	gl.VertexAttribPointerWithOffset(7, 4, gl.FLOAT, false, 7*16, uintptr(0*16))
	gl.VertexAttribDivisor(7, 1)

	gl.EnableVertexAttribArray(8)
	gl.VertexAttribPointerWithOffset(8, 4, gl.FLOAT, false, 7*16, uintptr(1*16))
	gl.VertexAttribDivisor(8, 1)

	gl.EnableVertexAttribArray(9)
	gl.VertexAttribPointerWithOffset(9, 4, gl.FLOAT, false, 7*16, uintptr(2*16))
	gl.VertexAttribDivisor(9, 1)

	gl.EnableVertexAttribArray(10)
	gl.VertexAttribPointerWithOffset(10, 4, gl.FLOAT, false, 7*16, uintptr(3*16))
	gl.VertexAttribDivisor(10, 1)

	gl.EnableVertexAttribArray(11)
	gl.VertexAttribPointerWithOffset(11, 3, gl.FLOAT, false, 7*16, uintptr(4*16))
	gl.VertexAttribDivisor(11, 1)

	gl.EnableVertexAttribArray(12)
	gl.VertexAttribPointerWithOffset(12, 3, gl.FLOAT, false, 7*16, uintptr(5*16))
	gl.VertexAttribDivisor(12, 1)

	gl.EnableVertexAttribArray(13)
	gl.VertexAttribPointerWithOffset(13, 3, gl.FLOAT, false, 7*16, uintptr(6*16))
	gl.VertexAttribDivisor(13, 1)
}
