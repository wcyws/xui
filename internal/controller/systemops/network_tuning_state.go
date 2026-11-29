package systemops

import (
	"encoding/base64"
	"strings"
	"time"
	"unicode/utf8"
)

const NetworkTuningPreset = "bbr-fq-tfo"
const NetworkTuningPersistencePath = "/etc/sysctl.d/99-xui-network-tuning.conf"
const networkTuningMarker = "# XUI network tuning (managed)"
const networkTuningContent = networkTuningMarker + "\nnet.core.default_qdisc = fq\nnet.ipv4.tcp_congestion_control = bbr\nnet.ipv4.tcp_fastopen = 3\n"

type TuningValues map[string]*string

var networkTuningKeys = [...]string{"net.core.default_qdisc", "net.ipv4.tcp_congestion_control", "net.ipv4.tcp_fastopen"}

func tuningSettings() TuningValues {
	qdisc, congestion, fastopen := "fq", "bbr", "3"
	return TuningValues{"net.core.default_qdisc": &qdisc, "net.ipv4.tcp_congestion_control": &congestion, "net.ipv4.tcp_fastopen": &fastopen}
}

type TuningObservation struct {
	ObservedAt    time.Time    `json:"observed_at"`
	Source        string       `json:"source"`
	KernelRelease *string      `json:"kernel_release"`
	Values        TuningValues `json:"values"`
	Complete      bool         `json:"complete"`
}

type TuningPersistence struct {
	Path          string  `json:"path"`
	Status        string  `json:"status"`
	BeforeContent *string `json:"before_content"`
	AfterContent  *string `json:"after_content"`
}

type TuningStage struct {
	Name     string `json:"name"`
	ExitCode *int   `json:"exit_code"`
}

type TuningPayload struct {
	NodeID      string             `json:"node_id"`
	Preset      string             `json:"preset"`
	Settings    TuningValues       `json:"settings"`
	Outcome     string             `json:"outcome"`
	ExitCode    *int               `json:"exit_code"`
	Before      *TuningObservation `json:"before"`
	After       *TuningObservation `json:"after"`
	Persistence TuningPersistence  `json:"persistence"`
	Stages      []TuningStage      `json:"stages"`
	ErrorCode   string             `json:"error_code,omitempty"`
}

func queuedTuning(nodeID string) TuningPayload {
	return TuningPayload{NodeID: nodeID, Preset: NetworkTuningPreset, Settings: tuningSettings(), Outcome: "queued",
		Persistence: TuningPersistence{Path: NetworkTuningPersistencePath, Status: "not_attempted"}, Stages: []TuningStage{}}
}

func tuningObservation(raw []byte, exit *int) *TuningObservation {
	return tuningObservationFor(raw, exit, networkTuningKeys[:])
}

func tuningObservationFor(raw []byte, exit *int, keys []string) *TuningObservation {
	if !utf8.Valid(raw) {
		return nil
	}
	observation := &TuningObservation{ObservedAt: time.Now().UTC(), Source: "sysctl", Values: make(TuningValues, len(keys))}
	for _, key := range keys {
		observation.Values[key] = nil
	}
	for _, line := range strings.Split(string(raw), "\n") {
		if kernel, ok := strings.CutPrefix(line, "kernel_release="); ok && kernel != "" {
			observation.KernelRelease = &kernel
			continue
		}
		key, value, ok := strings.Cut(line, " = ")
		if _, expected := observation.Values[key]; ok && expected && value != "" {
			observation.Values[key] = &value
		}
	}
	if observation.KernelRelease == nil {
		allMissing := true
		for _, value := range observation.Values {
			allMissing = allMissing && value == nil
		}
		if allMissing {
			return nil
		}
	}
	observation.Complete = exit != nil && *exit == 0 && observation.KernelRelease != nil
	for _, value := range observation.Values {
		observation.Complete = observation.Complete && value != nil
	}
	return observation
}

func tuningBeforeFile(raw []byte) (state string, content *string) {
	for _, line := range strings.Split(string(raw), "\n") {
		if value, ok := strings.CutPrefix(line, "persistence_before="); ok {
			state = value
		}
		if value, ok := strings.CutPrefix(line, "persistence_content_base64="); ok {
			bytes, err := base64.StdEncoding.DecodeString(value)
			if err == nil && utf8.Valid(bytes) {
				text := string(bytes)
				content = &text
			}
		}
	}
	return state, content
}

func tuningMatches(observation *TuningObservation) bool {
	if observation == nil || !observation.Complete {
		return false
	}
	for key, target := range tuningSettings() {
		value := observation.Values[key]
		if value == nil || *value != *target {
			return false
		}
	}
	return true
}

func tuningChanged(before, after *TuningObservation) bool {
	if before == nil || after == nil {
		return false
	}
	for key, value := range before.Values {
		if observed := after.Values[key]; value != nil && observed != nil && *value != *observed {
			return true
		}
	}
	return false
}
