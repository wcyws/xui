package deployment

import (
	"encoding/json"
	"testing"

	"github.com/wcyws/xui/internal/contracts/bundle"
)

func TestReceiptRequiresSameActualTrustedPairAtCheckAndApply(t *testing.T) {
	for v, digest := range map[string]string{
		"26.7.28": "64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d",
		"26.9.9":  "c4ae6798c38e0e5343b192406746333cd0ba7ff3eb984f8c4b9939dcb68c3f8a",
		"26.11.9": "e87bce586acdb9136aa5b1f1d9c8db9f1ea1d145b6d86368c7f6f662f9f6a66d",
	} {
		plan := DeploymentPlan{Manifest: bundle.Manifest{NodeID: "node-a", RevisionID: "revision-a", CoreType: "xray", CoreVersion: v}, APIAddress: "127.0.0.1:19085"}
		receipt := feedbackMatchedReceipt(plan)
		for i := range receipt.Data.Apply.Stages {
			if receipt.Data.Apply.Stages[i].Name == bundle.StageCheckConfig || receipt.Data.Apply.Stages[i].Name == bundle.StageApplyConfig {
				receipt.Data.Apply.Stages[i].Detail["binary_sha256"] = digest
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
		receipt.Data.Apply.Stages[1].Detail["binary_sha256"] = "unregistered-digest"
		receipt.Data.Apply.Stages[2].Detail["binary_sha256"] = "unregistered-digest"
		if successfulReceipt(plan, receipt) {
			t.Fatal("matching untrusted digests accepted", v)
		}
	}
}
