package systemops

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestProviderCleanupExactSelectionAndActualActions(t *testing.T) {
	valid := CleanupSelection{Services: []string{"fixture@one.service"}, Packages: []CleanupPackageID{{"fixture-main", "all"}}}
	if !valid.Valid() {
		t.Fatal("exact identities rejected")
	}
	for _, id := range []string{"fixture@.service", "fixture*.service", "/tmp/fixture.service", "fixture.service;true", "fixture\\x2eservice"} {
		s := valid
		s.Services = []string{id}
		if s.Valid() {
			t.Fatal(id)
		}
	}
	packages, err := parseCleanupPackages([]byte("fixture-main\tall\t3.1.0\tinstalled\tno\tno\toptional\nfixture-dependent\tall\t3.1.0\tinstalled\tno\tno\toptional\n"))
	if err != nil {
		t.Fatal(err)
	}
	actions, err := parseCleanupActions([]byte("Reading package lists...\nRemv fixture-dependent [3.1.0]\nRemv fixture-main [3.1.0]\n"), packages)
	if err != nil || len(actions) != 2 || actions[0].Name != "fixture-dependent" || actions[1].Architecture != "all" {
		t.Fatal(actions, err)
	}
	if _, err := parseCleanupPackages([]byte("fixture-main\tall\t3.1.0\tinstalled\tno\tno\toptional")); err == nil {
		t.Fatal("incomplete dpkg accepted")
	}
	for _, id := range []string{"ssh.service", "sshd.service", "x-ui.service", "xnode-agent.service", "systemd-resolved.service", "NetworkManager.service", "nftables.service", "linux-image-6.1"} {
		if !cleanupProtected(id) {
			t.Fatal("unprotected management target", id)
		}
	}
}

func TestProviderCleanupRemovedUnitUsesPackageAndFileFacts(t *testing.T) {
	str := func(v string) *string { return &v }
	num := 0
	yes, no := true, false
	p := CleanupPackage{"fixture-main", "all", "3.1.0", "installed"}
	b := CleanupService{ID: "fixture.service", LoadState: str("loaded"), ActiveState: str("active"), SubState: str("running"), MainPID: &num, Result: str("success"), UnitFileState: str("enabled"), FragmentPath: str("/lib/systemd/system/fixture.service"), UnitFileExists: &yes, ProvidedBy: &p, StopTargets: []string{}}
	stopped := b
	stopped.ActiveState = str("inactive")
	stopped.SubState = str("dead")
	removed := CleanupService{ID: b.ID, LoadState: str("not-found"), ActiveState: str("inactive"), MainPID: &num, UnitFileExists: &no, ProvidedBy: &p, StopTargets: []string{}}
	r := CleanupPayload{Selection: CleanupSelection{Services: []string{b.ID}, Packages: []CleanupPackageID{{p.Name, p.Architecture}}}, Before: &CleanupObservation{Complete: true, Services: []CleanupService{b}, Packages: []CleanupPackage{p}}, AfterStop: &CleanupObservation{Complete: true, Services: []CleanupService{stopped}, Packages: []CleanupPackage{p}}, After: &CleanupObservation{Complete: true, Services: []CleanupService{removed}, Packages: []CleanupPackage{{p.Name, p.Architecture, p.Version, "config-files"}}}}
	if !cleanupCompleted(&r) {
		t.Fatal("confirmed package/unit removal misclassified")
	}
	r.After.Services[0].UnitFileExists = nil
	if cleanupCompleted(&r) {
		t.Fatal("missing file observation accepted")
	}
	r.After.Services[0] = stopped
	r.AfterStop.Services[0].Result = str("exit-code")
	if cleanupCompleted(&r) {
		t.Fatal("failed ExecStop hidden by exit0")
	}
}

func TestProviderCleanupV3HookRejectsChangedActions(t *testing.T) {
	dir := t.TempDir()
	hook := filepath.Join(dir, "check")
	approved := filepath.Join(dir, "approved")
	if err := os.WriteFile(hook, []byte(cleanupHook), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(approved, []byte("fixture-main all 3.1.0\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name, actions string
		ok            bool
	}{
		{"exact", "fixture-main 3.1.0 all none > - - none **REMOVE**\n", true},
		{"extra", "fixture-main 3.1.0 all none > - - none **REMOVE**\nfixture-extra 3.1.0 all none > - - none **REMOVE**\n", false},
		{"different-version", "fixture-main 3.2.0 all none > - - none **REMOVE**\n", false},
		{"configure", "fixture-main 3.1.0 all none = 3.1.0 all none **CONFIGURE**\n", false},
		{"missing", "", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			receipt := filepath.Join(dir, test.name+"-receipt")
			cmd := exec.Command(hook, approved, receipt)
			cmd.Env = append(os.Environ(), "APT_HOOK_INFO_FD=0")
			cmd.Stdin = strings.NewReader("VERSION 3\nSensitive::Config=must-not-appear\n\n" + test.actions)
			out, err := cmd.CombinedOutput()
			if (err == nil) != test.ok || strings.Contains(string(out), "Sensitive") || len(out) != 0 {
				t.Fatal(string(out), err)
			}
			_, statErr := os.Stat(receipt)
			if (statErr == nil) != test.ok {
				t.Fatal("false approval receipt", statErr)
			}
		})
	}
}
