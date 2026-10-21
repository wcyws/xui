package deployment

import (
	"encoding/json"
	"github.com/wcyws/xui/internal/contracts/bundle"
	"testing"
)

func TestReceiptRequiresSameActualTrustedPairAtCheckAndApply(t *testing.T) {
	for _, v := range []string{"26.7.28", "26.9.9"} {
		plan := DeploymentPlan{Manifest: bundle.Manifest{NodeID: "node-a", RevisionID: "revision-a", CoreType: "xray", CoreVersion: v}, APIAddress: "127.0.0.1:19085"}
		receipt := feedbackMatchedReceipt(plan)
		if v == "26.9.9" {
			for i := range receipt.Data.Apply.Stages {
				if receipt.Data.Apply.Stages[i].Name == bundle.StageCheckConfig || receipt.Data.Apply.Stages[i].Name == bundle.StageApplyConfig {
					receipt.Data.Apply.Stages[i].Detail["binary_sha256"] = "c4ae6798c38e0e5343b192406746333cd0ba7ff3eb984f8c4b9939dcb68c3f8a"
				}
			}
		}
		if !successfulReceipt(plan, receipt) {
			t.Fatal("valid pair rejected", v)
		}
		for _, field := range []string{"core_version", "binary_path", "binary_sha256"} {
			raw, _ := json.Marshal(receipt)
			var bad ApplyReceipt
			json.Unmarshal(raw, &bad)
			bad.Data.Apply.Stages[1].Detail[field] = "different"
			if successfulReceipt(plan, bad) {
				t.Fatal("check mismatch accepted", field)
			}
			json.Unmarshal(raw, &bad)
			bad.Data.Apply.Stages[2].Detail[field] = "different"
			if successfulReceipt(plan, bad) {
				t.Fatal("apply mismatch accepted", field)
			}
		}
	}
}
