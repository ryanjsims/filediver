package unit

import (
	"github.com/go-gl/mathgl/mgl32"
	"github.com/xypwn/filediver/stingray"
)

type hierarchyNode struct {
	name     string
	shown    bool
	matrix   mgl32.Mat4
	children []stingray.FileID
	parent   stingray.Hash
}
