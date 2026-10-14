package systemops

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

type CleanupPackageID struct {
	Name         string `json:"name"`
	Architecture string `json:"architecture"`
}

type CleanupSelection struct {
	Services []string           `json:"services"`
	Packages []CleanupPackageID `json:"packages"`
}

type CleanupRequest struct {
	CleanupSelection
	Snapshot string `json:"snapshot"`
}

type CleanupPackage struct {
	Name         string `json:"name"`
	Architecture string `json:"architecture"`
	Version      string `json:"version"`
	Status       string `json:"status"`
}

type CleanupService struct {
	ID             string          `json:"id"`
	LoadState      *string         `json:"load_state"`
	ActiveState    *string         `json:"active_state"`
	SubState       *string         `json:"sub_state"`
	MainPID        *int            `json:"main_pid"`
	Result         *string         `json:"result"`
	UnitFileState  *string         `json:"unit_file_state"`
	FragmentPath   *string         `json:"fragment_path"`
	UnitFileExists *bool           `json:"unit_file_exists"`
	ProvidedBy     *CleanupPackage `json:"provided_by"`
	StopTargets    []string        `json:"stop_targets"`
}

type CleanupAction struct {
	Action       string `json:"action"`
	Name         string `json:"name"`
	Architecture string `json:"architecture"`
	Version      string `json:"version"`
}

type CleanupObservation struct {
	ObservedAt time.Time        `json:"observed_at"`
	Source     string           `json:"source"`
	Complete   bool             `json:"complete"`
	Services   []CleanupService `json:"services"`
	Packages   []CleanupPackage `json:"packages"`
}

type CleanupPlan struct {
	NodeID     string              `json:"node_id"`
	Selection  CleanupSelection    `json:"selection"`
	Status     string              `json:"status"`
	Reasons    []string            `json:"reasons"`
	Before     *CleanupObservation `json:"before"`
	AptActions []CleanupAction     `json:"apt_actions"`
	Snapshot   *string             `json:"snapshot"`
}

var cleanupServiceID = regexp.MustCompile(`^[A-Za-z0-9_.@-]+\.service$`)
var cleanupPackageName = regexp.MustCompile(`^[a-z0-9][a-z0-9+.-]+$`)
var cleanupArchitecture = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)
var cleanupVersion = regexp.MustCompile(`^[A-Za-z0-9.+:~_-]+$`)
var cleanupSnapshot = regexp.MustCompile(`^[a-f0-9]{64}$`)

func (selection CleanupSelection) Valid() bool {
	if selection.Services == nil || selection.Packages == nil || len(selection.Services) > 16 || len(selection.Packages) > 16 || len(selection.Services)+len(selection.Packages) == 0 {
		return false
	}
	seen := make(map[string]bool)
	for _, id := range selection.Services {
		stem := strings.TrimSuffix(id, ".service")
		if !cleanupServiceID.MatchString(id) || stem == "" || strings.Count(stem, "@") > 1 || strings.HasSuffix(stem, "@") || strings.HasPrefix(stem, "@") || seen[id] {
			return false
		}
		seen[id] = true
	}
	for _, p := range selection.Packages {
		key := p.Name + ":" + p.Architecture
		if !cleanupPackageName.MatchString(p.Name) || !cleanupArchitecture.MatchString(p.Architecture) || seen[key] {
			return false
		}
		seen[key] = true
	}
	return true
}

func (request CleanupRequest) Valid() bool {
	return request.CleanupSelection.Valid() && cleanupSnapshot.MatchString(request.Snapshot)
}

func cleanupQuote(value string) string           { return "'" + strings.ReplaceAll(value, "'", "'\\''") + "'" }
func cleanupPackageKey(name, arch string) string { return name + ":" + arch }

// Metadata is read from dpkg itself. Only selected packages and actual APT
// actions leave this read boundary; the inventory is not a discovery API.
type cleanupPackageMetadata struct {
	CleanupPackage
	Essential string
	Protected string
	Priority  string
}

const cleanupPackagesCommand = "LC_ALL=C dpkg-query -W -f='${Package}\\t${Architecture}\\t${Version}\\t${db:Status-Status}\\t${Essential}\\t${Protected}\\t${Priority}\\n'"
const cleanupServiceProperties = "Id,Names,LoadState,ActiveState,SubState,MainPID,Result,UnitFileState,FragmentPath,KillMode,RefuseManualStop,RequiredBy,RequisiteOf,BoundBy,ConsistsOf,PropagatesStopTo,Wants,Requires,Requisite,BindsTo,Upholds,StopWhenUnneeded"
const cleanupAptOptions = " -o APT::Update=false -o APT::Get::AutomaticRemove=false -o APT::Get::AutomaticRemove::Kernels=false -o APT::Get::Purge=false -o APT::Get::Force-Yes=false -o APT::Get::allow-downgrades=false -o APT::Get::allow-change-held-packages=false -o APT::Get::allow-remove-essential=false -o APT::Get::AllowUnauthenticated=false -o APT::Ignore-Hold=false -o APT::Cmd::Pattern-Only=true"

func cleanupPackageArgs(selection CleanupSelection) string {
	var args strings.Builder
	for _, p := range selection.Packages {
		args.WriteByte(' ')
		args.WriteString(cleanupQuote(cleanupPackageKey(p.Name, p.Architecture)))
	}
	return args.String()
}

func parseCleanupPackages(raw []byte) (map[string]cleanupPackageMetadata, error) {
	if !utf8.Valid(raw) || len(raw) == 0 || raw[len(raw)-1] != '\n' {
		return nil, errors.New("dpkg observation is incomplete")
	}
	packages := make(map[string]cleanupPackageMetadata)
	for _, line := range strings.Split(string(raw[:len(raw)-1]), "\n") {
		f := strings.Split(line, "\t")
		if len(f) != 7 || !cleanupPackageName.MatchString(f[0]) || f[3] == "" || f[3] == "installed" && (!cleanupArchitecture.MatchString(f[1]) || !cleanupVersion.MatchString(f[2])) {
			return nil, errors.New("dpkg observation has invalid fields")
		}
		key := cleanupPackageKey(f[0], f[1])
		if _, exists := packages[key]; exists {
			return nil, errors.New("dpkg observation has duplicate identities")
		}
		packages[key] = cleanupPackageMetadata{CleanupPackage{f[0], f[1], f[2], f[3]}, f[4], f[5], f[6]}
	}
	return packages, nil
}

func selectedCleanupPackages(selection CleanupSelection, all map[string]cleanupPackageMetadata) []CleanupPackage {
	result := make([]CleanupPackage, 0, len(selection.Packages))
	for _, p := range selection.Packages {
		if actual, found := all[cleanupPackageKey(p.Name, p.Architecture)]; found {
			result = append(result, actual.CleanupPackage)
		} else {
			// Absence is confirmed by the complete, successful dpkg inventory.
			result = append(result, CleanupPackage{p.Name, p.Architecture, "", "not-installed"})
		}
	}
	return result
}

func cleanupProtected(name string) bool {
	name = strings.ToLower(strings.TrimSuffix(name, ".service"))
	if at := strings.IndexByte(name, '@'); at >= 0 {
		name = name[:at]
	}
	for _, prefix := range []string{"xui", "x-ui", "xray", "xnode", "xpanel", "ssh", "sshd", "openssh", "systemd", "udev", "dbus", "network", "networkmanager", "networking", "netplan", "connman", "resolv", "resolvconf", "ifupdown", "dhcp", "dhcpcd", "dhclient", "wpa_supplicant", "iptables", "nftables", "ufw", "firewalld", "linux-", "kernel", "grub", "shim", "initramfs", "apt", "dpkg", "sudo"} {
		if name == prefix || strings.HasPrefix(name, prefix+"-") || strings.HasPrefix(name, prefix+".") || strings.HasSuffix(prefix, "-") && strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}

type cleanupUnitRead struct {
	service CleanupService
	fields  map[string]string
}

func parseCleanupUnit(raw []byte, id string) (cleanupUnitRead, error) {
	if !utf8.Valid(raw) || len(raw) == 0 || raw[len(raw)-1] != '\n' {
		return cleanupUnitRead{}, errors.New("systemctl observation is incomplete")
	}
	f := make(map[string]string)
	for _, line := range strings.Split(string(raw), "\n") {
		if line == "" {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return cleanupUnitRead{}, errors.New("systemctl observation has invalid fields")
		}
		if _, exists := f[key]; exists {
			return cleanupUnitRead{}, errors.New("systemctl observation has duplicate fields")
		}
		f[key] = value
	}
	if f["Id"] == "" || f["LoadState"] == "" {
		return cleanupUnitRead{}, errors.New("systemctl identity is missing")
	}
	value := func(key string) *string {
		if f[key] == "" {
			return nil
		}
		v := f[key]
		return &v
	}
	s := CleanupService{ID: id, LoadState: value("LoadState"), ActiveState: value("ActiveState"), SubState: value("SubState"), Result: value("Result"), UnitFileState: value("UnitFileState"), FragmentPath: value("FragmentPath"), StopTargets: []string{}}
	if v, found := f["MainPID"]; found {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			return cleanupUnitRead{}, errors.New("systemctl MainPID is invalid")
		}
		s.MainPID = &n
	}
	return cleanupUnitRead{s, f}, nil
}

func cleanupServiceFieldsComplete(s CleanupService) bool {
	return s.LoadState != nil && s.ActiveState != nil && s.SubState != nil && s.MainPID != nil && s.Result != nil && s.UnitFileState != nil && s.FragmentPath != nil && s.UnitFileExists != nil
}

func cleanupActive(unit cleanupUnitRead) bool {
	return unit.fields["ActiveState"] != "inactive" && unit.fields["ActiveState"] != "failed"
}

func (s *ProviderCleanupService) readCleanupUnit(ctx context.Context, nodeID, id string, packages map[string]cleanupPackageMetadata, selection CleanupSelection, old *CleanupService) (cleanupUnitRead, *int, error) {
	r, err := s.commands.Run(ctx, nodeID, "LC_ALL=C systemctl show --all --property="+cleanupServiceProperties+" -- "+cleanupQuote(id), nil)
	exit := actualGRUBExit(r, err)
	if err != nil || exit == nil || *exit != 0 {
		return cleanupUnitRead{}, exit, errors.Join(err, errors.New("systemctl observation failed"))
	}
	u, err := parseCleanupUnit(r.Stdout, id)
	if err != nil {
		return u, exit, err
	}
	fragment := u.fields["FragmentPath"]
	if fragment == "" && old != nil && old.FragmentPath != nil {
		fragment = *old.FragmentPath
	}
	if fragment != "" {
		r, err = s.commands.Run(ctx, nodeID, "LC_ALL=C sh -c "+cleanupQuote("if [ -e "+cleanupQuote(fragment)+" ]; then printf 'present\\n'; elif [ -L "+cleanupQuote(fragment)+" ]; then printf 'absent\\n'; elif [ -x "+cleanupQuote(path.Dir(fragment))+" ]; then printf 'absent\\n'; else exit 73; fi"), nil)
		exit = actualGRUBExit(r, err)
		if err != nil || exit == nil || *exit != 0 {
			return u, exit, errors.Join(err, errors.New("unit file observation failed"))
		}
		if string(r.Stdout) != "present\n" && string(r.Stdout) != "absent\n" {
			return u, exit, errors.New("unit file observation is incomplete")
		}
		exists := string(r.Stdout) == "present\n"
		u.service.UnitFileExists = &exists
		if old != nil {
			u.service.ProvidedBy = old.ProvidedBy
		} else if exists {
			r, err = s.commands.Run(ctx, nodeID, "LC_ALL=C dpkg-query -S -- "+cleanupQuote(fragment), nil)
			exit = actualGRUBExit(r, err)
			if exit == nil || *exit != 0 && (*exit != 1 || !strings.Contains(string(r.Stderr), "no path found matching pattern")) {
				return u, exit, errors.Join(err, errors.New("dpkg unit ownership observation failed"))
			}
			if *exit == 0 {
				for _, line := range strings.Split(string(r.Stdout), "\n") {
					owner, path, found := strings.Cut(line, ": ")
					if !found || path != fragment {
						continue
					}
					for _, p := range selection.Packages {
						actual, exists := packages[cleanupPackageKey(p.Name, p.Architecture)]
						if exists && (owner == p.Name || owner == cleanupPackageKey(p.Name, p.Architecture)) {
							copy := actual.CleanupPackage
							u.service.ProvidedBy = &copy
						}
					}
					if cleanupProtected(strings.Split(owner, ":")[0]) {
						u.fields["protected_owner"] = owner
					}
					for _, meta := range packages {
						if (owner == meta.Name || owner == cleanupPackageKey(meta.Name, meta.Architecture)) && (meta.Essential == "yes" || meta.Protected == "yes" || meta.Priority == "required" || meta.Priority == "important") {
							u.fields["protected_owner"] = owner
						}
					}
				}
			}
		}
	}
	return u, exit, nil
}

var cleanupSimulationAction = regexp.MustCompile(`^(Remv|Inst|Conf) ([^ ]+) (.*)$`)
var cleanupSimulationArch = regexp.MustCompile(`\[([a-z0-9-]+)\]\)`)

func parseCleanupActions(raw []byte, packages map[string]cleanupPackageMetadata) ([]CleanupAction, error) {
	if !utf8.Valid(raw) || len(raw) == 0 || raw[len(raw)-1] != '\n' {
		return nil, errors.New("APT simulation is incomplete")
	}
	actions := make([]CleanupAction, 0)
	for _, line := range strings.Split(string(raw), "\n") {
		m := cleanupSimulationAction.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		name, arch, _ := strings.Cut(m[2], ":")
		version, action := "", ""
		if m[1] == "Remv" {
			action = "remove"
			if strings.HasPrefix(m[3], "[") {
				version, _, _ = strings.Cut(m[3][1:], "]")
			}
		} else {
			if m[1] == "Inst" {
				action = "install"
			} else {
				action = "configure"
			}
			if start := strings.IndexByte(m[3], '('); start >= 0 {
				fields := strings.Fields(m[3][start+1:])
				if len(fields) == 0 {
					return nil, errors.New("APT action version is missing")
				}
				version = fields[0]
				version = strings.TrimSuffix(version, ")")
			}
			if match := cleanupSimulationArch.FindStringSubmatch(m[3]); match != nil {
				arch = match[1]
			}
		}
		if arch == "" {
			for _, p := range packages {
				if p.Name == name && p.Version == version && p.Status == "installed" {
					if arch != "" {
						return nil, errors.New("APT action architecture is ambiguous")
					}
					arch = p.Architecture
				}
			}
		}
		if !cleanupPackageName.MatchString(name) || !cleanupArchitecture.MatchString(arch) || !cleanupVersion.MatchString(version) {
			return nil, errors.New("APT action identity is incomplete")
		}
		actions = append(actions, CleanupAction{action, name, arch, version})
	}
	sortCleanupActions(actions)
	return actions, nil
}

func sortCleanupActions(actions []CleanupAction) {
	sort.Slice(actions, func(i, j int) bool {
		a, b := actions[i], actions[j]
		return a.Action+"\x00"+a.Name+"\x00"+a.Architecture+"\x00"+a.Version < b.Action+"\x00"+b.Name+"\x00"+b.Architecture+"\x00"+b.Version
	})
}

func (s *ProviderCleanupService) prepareCleanup(ctx context.Context, nodeID string, selection CleanupSelection) (CleanupPlan, *int, error) {
	plan := CleanupPlan{NodeID: nodeID, Selection: selection, Status: "blocked", Reasons: []string{}, AptActions: []CleanupAction{}}
	r, err := s.commands.Run(ctx, nodeID, "cat /etc/os-release", nil)
	exit := actualGRUBExit(r, err)
	if err != nil || exit == nil || *exit != 0 {
		return plan, exit, errors.Join(err, errors.New("OS observation failed"))
	}
	os, version := "", ""
	for _, line := range strings.Split(string(r.Stdout), "\n") {
		key, value, _ := strings.Cut(line, "=")
		if key == "ID" {
			os = strings.Trim(value, "\"'")
		}
		if key == "VERSION_ID" {
			version = strings.Trim(value, "\"'")
		}
	}
	if os != "debian" || version != "12" && version != "13" {
		plan.Status = "unsupported"
		plan.Reasons = append(plan.Reasons, "Only Debian 12/13 with systemd, APT and dpkg is supported.")
		return plan, exit, nil
	}
	r, err = s.commands.Run(ctx, nodeID, "LC_ALL=C sh -c 'for tool in systemctl apt-get dpkg-query awk mktemp; do command -v \"$tool\" >/dev/null || exit 69; done; systemctl --version; apt-get --version; dpkg-query --version'", nil)
	exit = actualGRUBExit(r, err)
	if exit != nil && *exit == 69 {
		plan.Status = "unsupported"
		plan.Reasons = append(plan.Reasons, "Required systemd/APT/dpkg tools are unavailable.")
		return plan, exit, nil
	}
	if err != nil || exit == nil || *exit != 0 {
		return plan, exit, errors.Join(err, errors.New("tool observation failed"))
	}
	r, err = s.commands.Run(ctx, nodeID, cleanupPackagesCommand, nil)
	exit = actualGRUBExit(r, err)
	if err != nil || exit == nil || *exit != 0 {
		return plan, exit, errors.Join(err, errors.New("dpkg observation failed"))
	}
	packages, err := parseCleanupPackages(r.Stdout)
	if err != nil {
		return plan, exit, err
	}
	observation := CleanupObservation{ObservedAt: time.Now().UTC(), Source: "systemctl/dpkg-query", Services: []CleanupService{}, Packages: selectedCleanupPackages(selection, packages)}
	plan.Before = &observation
	for _, p := range observation.Packages {
		meta := packages[cleanupPackageKey(p.Name, p.Architecture)]
		if p.Status != "installed" {
			plan.Reasons = append(plan.Reasons, "Package is not installed with the exact architecture: "+cleanupPackageKey(p.Name, p.Architecture))
		}
		if cleanupProtected(p.Name) || meta.Essential == "yes" || meta.Protected == "yes" || meta.Priority == "required" || meta.Priority == "important" {
			plan.Reasons = append(plan.Reasons, "Management/base package is protected: "+cleanupPackageKey(p.Name, p.Architecture))
		}
	}
	units := make(map[string]cleanupUnitRead)
	getUnit := func(id string) (cleanupUnitRead, error) {
		if u, exists := units[id]; exists {
			return u, nil
		}
		u, code, e := s.readCleanupUnit(ctx, nodeID, id, packages, selection, nil)
		exit = code
		if e == nil {
			units[id] = u
		}
		return u, e
	}
	selected := make(map[string]bool)
	for _, id := range selection.Services {
		selected[id] = true
	}
	for _, id := range selection.Services {
		u, e := getUnit(id)
		if e != nil {
			return plan, exit, e
		}
		if u.fields["Id"] != id || u.fields["LoadState"] != "loaded" {
			plan.Reasons = append(plan.Reasons, "Service must be a loaded canonical ID: "+id)
		}
		if u.fields["LoadState"] != "loaded" {
			observation.Services = append(observation.Services, u.service)
			continue
		}
		if !cleanupServiceFieldsComplete(u.service) {
			return plan, exit, errors.New("required service observation is incomplete")
		}
		for _, key := range []string{"Names", "KillMode", "RefuseManualStop"} {
			if _, ok := u.fields[key]; !ok {
				return plan, exit, errors.New("service protection observation is incomplete")
			}
		}
		for _, name := range strings.Fields(u.fields["Names"]) {
			if cleanupProtected(name) {
				plan.Reasons = append(plan.Reasons, "Management/base service is protected: "+name)
			}
		}
		if cleanupProtected(id) || u.fields["protected_owner"] != "" {
			plan.Reasons = append(plan.Reasons, "Management/base service is protected: "+id)
		}
		if cleanupActive(u) && (u.fields["KillMode"] == "process" || u.fields["KillMode"] == "none") {
			plan.Reasons = append(plan.Reasons, "Service KillMode cannot confirm the whole service stopped: "+id)
		}
		if u.fields["RefuseManualStop"] == "yes" {
			plan.Reasons = append(plan.Reasons, "Service refuses manual stop: "+id)
		}
		queue := []string{id}
		seen := map[string]bool{id: true}
		targets := []string{}
		for len(queue) > 0 {
			current := queue[0]
			queue = queue[1:]
			source, e := getUnit(current)
			if e != nil {
				return plan, exit, e
			}
			propagates := []string{}
			for _, key := range []string{"RequiredBy", "RequisiteOf", "BoundBy", "ConsistsOf", "PropagatesStopTo"} {
				if _, ok := source.fields[key]; !ok {
					return plan, exit, errors.New("stop relationship observation is incomplete")
				}
				propagates = append(propagates, strings.Fields(source.fields[key])...)
			}
			for _, key := range []string{"Wants", "Requires", "Requisite", "BindsTo", "Upholds"} {
				if _, ok := source.fields[key]; !ok {
					return plan, exit, errors.New("forward relationship observation is incomplete")
				}
				for _, dep := range strings.Fields(source.fields[key]) {
					v, e := getUnit(dep)
					if e != nil {
						return plan, exit, e
					}
					if _, ok := v.fields["StopWhenUnneeded"]; !ok {
						return plan, exit, errors.New("forward stop impact observation is incomplete")
					}
					if v.fields["StopWhenUnneeded"] == "yes" && cleanupActive(v) {
						propagates = append(propagates, dep)
					}
				}
			}
			for _, target := range propagates {
				if seen[target] {
					continue
				}
				seen[target] = true
				targets = append(targets, target)
				queue = append(queue, target)
				v, e := getUnit(target)
				if e != nil {
					return plan, exit, e
				}
				if cleanupActive(v) && !selected[target] {
					plan.Reasons = append(plan.Reasons, "Stop may affect an unselected active unit: "+target)
				}
			}
		}
		sort.Strings(targets)
		u.service.StopTargets = targets
		units[id] = u
		observation.Services = append(observation.Services, u.service)
	}
	observation.Complete = true
	if len(selection.Packages) > 0 {
		r, err = s.commands.Run(ctx, nodeID, "LC_ALL=C apt-get -s -q=1 -y"+cleanupAptOptions+" remove --"+cleanupPackageArgs(selection), nil)
		exit = actualGRUBExit(r, err)
		if exit == nil {
			return plan, exit, err
		}
		if len(r.Stdout) > 0 {
			plan.AptActions, err = parseCleanupActions(r.Stdout, packages)
			if err != nil {
				return plan, exit, err
			}
		}
		if *exit != 0 {
			plan.Reasons = append(plan.Reasons, fmt.Sprintf("APT simulation refused the selection (actual exit %d).", *exit))
		}
		chosen := make(map[string]CleanupPackage)
		for _, p := range observation.Packages {
			chosen[cleanupPackageKey(p.Name, p.Architecture)] = p
		}
		removed := make(map[string]bool)
		for _, a := range plan.AptActions {
			key := cleanupPackageKey(a.Name, a.Architecture)
			p, ok := chosen[key]
			if a.Action != "remove" || !ok || p.Status != "installed" || p.Version != a.Version || removed[key] {
				plan.Reasons = append(plan.Reasons, "APT action is outside the confirmed removal selection: "+a.Action+" "+key+" "+a.Version)
			}
			removed[key] = true
		}
		for key := range chosen {
			if !removed[key] {
				plan.Reasons = append(plan.Reasons, "APT did not plan the selected removal: "+key)
			}
		}
	}
	if len(plan.Reasons) > 0 {
		return plan, exit, nil
	}
	plan.Status = "ready"
	stable := observation
	stable.ObservedAt = time.Time{}
	// The exact canonical state/relations and package identities are included;
	// collection time is excluded from confirmation identity.
	raw, err := json.Marshal(struct {
		NodeID    string
		Selection CleanupSelection
		Before    CleanupObservation
		Actions   []CleanupAction
	}{nodeID, selection, stable, plan.AptActions})
	if err != nil {
		return plan, exit, err
	}
	digest := sha256.Sum256(raw)
	snapshot := hex.EncodeToString(digest[:])
	plan.Snapshot = &snapshot
	return plan, exit, nil
}

func (s *ProviderCleanupService) PrepareProviderCleanup(ctx context.Context, nodeID string, selection CleanupSelection) (CleanupPlan, error) {
	if !selection.Valid() {
		return CleanupPlan{}, derrors.New(derrors.CodeInvalid, "cleanup requires exact, distinct service/package identities")
	}
	if s == nil || s.nodes == nil || s.commands == nil {
		return CleanupPlan{}, derrors.New(derrors.CodeUnavailable, "provider cleanup read runtime is unavailable")
	}
	if _, err := s.nodes.Get(ctx, nodeID); err != nil {
		return CleanupPlan{}, err
	}
	plan, _, err := s.prepareCleanup(ctx, nodeID, selection)
	return plan, err
}
