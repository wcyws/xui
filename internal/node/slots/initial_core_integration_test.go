package slots_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/wcyws/xui/internal/node/slots"
	"github.com/wcyws/xui/internal/node/xray"
	"github.com/wcyws/xui/internal/xraymodel"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
	"github.com/wcyws/xui/internal/xraymodel/ir"
)

var errStopBeforeService = errors.New("test stops at service start boundary")

type stopBeforeService struct{}

func (stopBeforeService) StartConfiguredCore(context.Context, xray.ConfiguredCore) (xray.RuntimeStatus, error) {
	return xray.RuntimeStatus{}, errStopBeforeService
}
func TestInitialCoreOfficialConfigCheck(t *testing.T) {
	binary := os.Getenv("XRAY_BINARY")
	if binary == "" {
		t.Skip("XRAY_BINARY required")
	}
	node, err := xraymodel.BuildNodeIR(xraymodel.NodeBuildInput{Draft: ir.NodeDraft{NodeID: "initial-provider"}})
	if err != nil {
		t.Fatal(err)
	}
	compiled, err := compiler.CompileNode(compiler.CompileInput{Node: node, CoreType: "xray", TargetVersion: "26.7.28", APIAddress: "127.0.0.1:19585"})
	if err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(t.TempDir(), "config.json")
	out, err := slots.InstallInitialCore(context.Background(), stopBeforeService{}, slots.InitialCoreInput{CoreType: "xray", Core: xray.ConfiguredCore{Binary: binary, ConfigPath: target}, Config: compiled.JSON})
	if !errors.Is(err, errStopBeforeService) || out.FailurePhase != "core-start" || !out.ConfigPublished || out.Check.ExitCode != 0 {
		t.Fatalf("official checker did not reach service boundary: %+v %v", out, err)
	}
	data, err := os.ReadFile(target)
	if err != nil || string(data) != string(compiled.JSON) {
		t.Fatalf("published config differs: %v", err)
	}
}
