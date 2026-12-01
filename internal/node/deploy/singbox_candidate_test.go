package deploy

import (
	"context"
	"errors"
	"testing"

	"github.com/wcyws/xui/internal/contracts/bundle"
)

func TestSingBoxDeploymentCandidateChecksPolicyForQualifiedVersions(t *testing.T) {
	for _, version := range []string{"1.14.4", "1.14.5", "1.14.6"} {
		t.Run(version, func(t *testing.T) {
			candidate := bundle.NewBundle(bundle.Manifest{CoreType: "sing-box", CoreVersion: version, RevisionID: "revision"})
			stages, phase, err := (&ApplyService{}).checkSingBoxCandidate(context.Background(), *candidate, MatchedBundleInstallInput{})
			if err == nil || errors.Is(err, ErrBundleCoreUnsupported) || phase != "policy" || len(stages) != 0 {
				t.Fatalf("qualified target did not reach policy validation: phase %q, stages %v, error %v", phase, stages, err)
			}
		})
	}
}

func TestSingBoxInstallOnlyTargetDoesNotQualifyForDeployment(t *testing.T) {
	for _, version := range []string{"1.14.3", "v1.14.6"} {
		candidate := bundle.NewBundle(bundle.Manifest{CoreType: "sing-box", CoreVersion: version, RevisionID: "revision"})
		stages, phase, err := (&ApplyService{}).checkSingBoxCandidate(context.Background(), *candidate, MatchedBundleInstallInput{})
		if !errors.Is(err, ErrBundleCoreUnsupported) || phase != "input" || len(stages) != 0 {
			t.Fatalf("unqualified target %s reached deployment: phase %q, stages %v, error %v", version, phase, stages, err)
		}
	}
}
