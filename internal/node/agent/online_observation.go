//go:build linux

package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"time"

	catalog "github.com/wcyws/xui/internal/contracts/coreversions"
	"github.com/wcyws/xui/internal/node/deploy"
	"github.com/wcyws/xui/internal/node/metrics"
	"github.com/wcyws/xui/internal/node/xray"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type onlineCall struct {
	ctx    context.Context
	result chan onlineResult
}
type onlineResult struct {
	value metrics.XrayOnline
	err   error
}

// onlineGeneration holds only installation provenance. It has no quota,
// confirmation, allowed-user, or Complete condition and is never persisted.
type onlineGeneration struct {
	source deploy.CurrentBundleConfig
	boot   string
	file   []byte
}

func (o *trafficRuntime) CollectXrayOnline(ctx context.Context) (metrics.XrayOnline, error) {
	call := onlineCall{ctx: ctx, result: make(chan onlineResult, 1)}
	select {
	case o.onlineCalls <- call:
	case <-ctx.Done():
		return metrics.XrayOnline{}, onlineError("read_failed", ctx.Err())
	case <-o.done:
		return metrics.XrayOnline{}, onlineError("source_unavailable", context.Canceled)
	}
	result := <-call.result
	return result.value, result.err
}
func onlineError(reason string, cause error) error {
	return &metrics.XrayOnlineError{Reason: reason, Cause: cause}
}

// rememberOnlineInstall is called only by existing mutation paths, after their
// real start result. Failed enforcement does not erase installation evidence.
func (o *trafficRuntime) rememberOnlineInstall(ctx context.Context, source deploy.CurrentBundleConfig, install deploy.EffectiveInstallResult) {
	if install.RebuiltStatus.PID <= 0 || !install.ConfigReplaced || install.RevisionID != source.RevisionID || install.Core != source.Core {
		return
	}
	boot, err := o.runtime.GetXrayBootID(ctx)
	if err != nil || !strings.HasPrefix(boot, strconv.Itoa(install.RebuiltStatus.PID)+":") {
		return
	}
	o.onlineGeneration = &onlineGeneration{source: source, boot: boot, file: append([]byte(nil), install.EffectiveConfig...)}
}

func (o *trafficRuntime) observeOnline(ctx context.Context) (metrics.XrayOnline, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	fail := func(reason string, err error) (metrics.XrayOnline, error) {
		return metrics.XrayOnline{}, onlineError(reason, err)
	}
	g := o.onlineGeneration
	if g == nil {
		return fail("source_unavailable", errors.New("no owner installation evidence"))
	}
	source, policy, err := o.pairedSource(ctx)
	if err != nil {
		return fail("source_unavailable", err)
	}
	release, supported := catalog.Lookup(catalog.Xray, source.CoreVersion)
	if source.CoreType != catalog.Xray || !supported {
		return fail("unsupported", errors.New("unsupported Core"))
	}
	if source.Core != g.source.Core || source.RevisionID != g.source.RevisionID || !bytes.Equal(source.CompleteConfig, g.source.CompleteConfig) || !bytes.Equal(source.TrafficPolicyJSON, g.source.TrafficPolicyJSON) {
		return fail("source_unavailable", errors.New("installation source changed"))
	}
	check := func() error {
		loaded, err := o.runtime.GetLoadedCore(ctx)
		if err != nil {
			return err
		}
		if loaded != source.Core {
			return errors.New("loaded Core changed")
		}
		boot, err := o.runtime.GetXrayBootID(ctx)
		if err != nil {
			return err
		}
		if boot != g.boot {
			return errors.New("Core generation changed")
		}
		active, err := os.ReadFile(loaded.ConfigPath)
		if err != nil {
			return err
		}
		if !bytes.Equal(active, g.file) {
			return errors.New("effective config changed")
		}
		return nil
	}
	if err := check(); err != nil {
		return fail("generation_changed", err)
	}
	// /proc/exe is the running image, rather than a possibly replaced binary path.
	pid, _, _ := strings.Cut(g.boot, ":")
	version, err := exec.CommandContext(ctx, "/proc/"+pid+"/exe", "version").Output()
	if err != nil {
		return fail("read_failed", err)
	}
	if !bytes.Contains(version, []byte("Xray "+source.CoreVersion+" ")) || !bytes.Contains(version, []byte(release.SourceCommit[:7])) {
		return fail("unsupported", errors.New("running Core version differs"))
	}
	if err := onlineCapability(g.file); err != nil {
		return fail("not_enabled", err)
	}
	identities := make(map[string]string, len(policy.ClientIdentities))
	for _, identity := range policy.ClientIdentities {
		identities["user>>>"+identity.XrayUserStatIdentity+">>>online"] = identity.ClientID
	}
	services := map[string]bool{}
	for _, v := range policy.ServiceIdentities {
		services["user>>>"+v.XrayUserStatIdentity+">>>online"] = true
	}
	keys, err := xray.NewStatsProvider(o.cfg.Core.APIAddress).GetAllOnlineUsers(ctx)
	if err != nil {
		if status.Code(err) == codes.Unimplemented {
			return fail("unsupported", err)
		}
		return fail("read_failed", err)
	}
	if err := check(); err != nil {
		return fail("generation_changed", err)
	}
	ids := map[string]bool{}
	for _, key := range keys {
		if services[key] {
			continue
		}
		id, ok := identities[key]
		if !ok {
			return fail("identity_unknown", fmt.Errorf("online key has no paired identity"))
		}
		ids[id] = true
	}
	clients := make([]string, 0, len(ids))
	for id := range ids {
		clients = append(clients, id)
	}
	sort.Strings(clients)
	return metrics.XrayOnline{NodeID: o.nodeID, Source: metrics.XrayOnlineSource, RevisionID: source.RevisionID, CoreType: source.CoreType, CoreVersion: source.CoreVersion, ObservedAt: time.Now().UTC(), ClientIDs: clients}, nil
}

func onlineCapability(raw []byte) error {
	var root struct {
		Policy struct {
			Levels map[uint32]*struct {
				Online bool `json:"statsUserOnline"`
			}
		}
		Inbounds []struct {
			Protocol string
			Settings struct {
				Clients []struct{ Level uint32 }
				Users   []struct{ Level uint32 }
			}
		}
	}
	if err := json.Unmarshal(raw, &root); err != nil {
		return err
	}
	levels := map[uint32]bool{0: true}
	for _, in := range root.Inbounds {
		if in.Protocol != "vless" && in.Protocol != "hysteria" {
			continue
		}
		users := in.Settings.Clients
		if users == nil {
			users = in.Settings.Users
		}
		for _, u := range users {
			levels[u.Level] = true
		}
	}
	for level := range levels {
		if p := root.Policy.Levels[level]; p == nil || !p.Online {
			return fmt.Errorf("online disabled at actual level %d", level)
		}
	}
	return nil
}
