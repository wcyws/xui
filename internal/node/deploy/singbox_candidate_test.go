package deploy

import (
	"context"
	"errors"
	"testing"

	"github.com/wcyws/xui/internal/contracts/bundle"
)

func TestSingBoxManagedObservationTargetWithoutDeploymentQualification(t *testing.T) {
	candidate := bundle.NewBundle(bundle.Manifest{CoreType: "sing-box", CoreVersion: "1.14.6", RevisionID: "revision"})
	stages, phase, err := (&ApplyService{}).checkSingBoxCandidate(context.Background(), *candidate, MatchedBundleInstallInput{})
	if !errors.Is(err, ErrBundleCoreUnsupported) || phase != "input" || len(stages) != 0 {
		t.Fatalf("unqualified target reached deployment: phase %q, stages %v, error %v", phase, stages, err)
	}
}
