package bootstrap

import (
	"github.com/wcyws/xui/internal/xraymodel"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
	"github.com/wcyws/xui/internal/xraymodel/ir"
)

// compileInitialCore uses the sole typed compiler to create a management-only
// configuration. It does not create a persisted Draft, policy or revision.
func compileInitialCore(nodeID, coreType, version, apiAddress string) (compiler.CompiledNode, error) {
	node, err := xraymodel.BuildNodeIR(xraymodel.NodeBuildInput{Draft: ir.NodeDraft{NodeID: nodeID}})
	if err != nil {
		return compiler.CompiledNode{}, err
	}
	return compiler.CompileNode(compiler.CompileInput{Node: node, CoreType: coreType, TargetVersion: version, APIAddress: apiAddress})
}
