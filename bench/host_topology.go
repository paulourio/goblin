package bench

import (
	"context"
	"fmt"
	"math"
	"os/exec"
	"runtime"
	"slices"
	"strconv"
	"strings"
)

// HostCPUEntry holds one row parsed from `lscpu -e=CPU,CORE,ONLINE,MAXMHZ`.
type HostCPUEntry struct {
	CPU    int     `json:"cpu"`
	Core   int     `json:"core"`
	Online bool    `json:"online"`
	MaxMHz float64 `json:"max_mhz,omitzero"`
}

// HostTopology holds the host CPU layout and pinned-core SMT sibling from `lscpu -e`.
// The benchmark guide in `docs/benchmarks.md` renders its hardware bullets from these fields:
// model name, architecture, online thread count, per-CPU rows, and sibling status.
type HostTopology struct {
	CPUModel      string         `json:"cpu_model"`
	Arch          string         `json:"arch"`
	OnlineCPUs    int            `json:"online_cpus"`
	CPUs          []HostCPUEntry `json:"cpus"`
	PinnedSibling string         `json:"pinned_sibling,omitempty"`
}

// ParseLSCPUTopology reads `lscpu -e=CPU,CORE,ONLINE,MAXMHZ` rows, counts online CPUs,
// and resolves the SMT sibling of `affinity` when pinned to one logical CPU.
func ParseLSCPUTopology(raw, cpuModel, arch, affinity string) *HostTopology {
	var cpus []HostCPUEntry
	onlineCount := 0
	for line := range strings.SplitSeq(raw, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}
		cpuID, err := strconv.Atoi(fields[0])
		if err != nil {
			continue
		}
		coreID := -1
		if fields[1] != "-" {
			if c, errC := strconv.Atoi(fields[1]); errC == nil {
				coreID = c
			}
		}
		online := strings.EqualFold(fields[2], "yes") || fields[2] == "1"
		if online {
			onlineCount++
		}
		maxMHz := 0.0
		if len(fields) >= 4 && fields[3] != "-" {
			if v, errM := strconv.ParseFloat(fields[3], 64); errM == nil && !math.IsNaN(v) && !math.IsInf(v, 0) && v > 0 {
				maxMHz = math.Round(v)
			}
		}
		cpus = append(cpus, HostCPUEntry{
			CPU:    cpuID,
			Core:   coreID,
			Online: online,
			MaxMHz: maxMHz,
		})
	}
	if len(cpus) == 0 {
		return nil
	}
	slices.SortFunc(cpus, func(a, b HostCPUEntry) int { return a.CPU - b.CPU })
	return &HostTopology{
		CPUModel:      strings.TrimSpace(cpuModel),
		Arch:          strings.TrimSpace(arch),
		OnlineCPUs:    onlineCount,
		CPUs:          cpus,
		PinnedSibling: resolvePinnedSibling(cpus, affinity),
	}
}

// resolvePinnedSibling returns the online SMT sibling ID for a single pinned CPU,
// `"offline"` when offline CPUs exist and no sibling is online, or `"none"` otherwise.
func resolvePinnedSibling(cpus []HostCPUEntry, affinity string) string {
	pinnedCPU, err := strconv.Atoi(strings.TrimSpace(affinity))
	if err != nil {
		return ""
	}
	pinnedCore := -1
	hasOffline := false
	for _, c := range cpus {
		if !c.Online {
			hasOffline = true
		}
		if c.CPU == pinnedCPU && c.Online {
			pinnedCore = c.Core
		}
	}
	if pinnedCore < 0 {
		return "unknown"
	}
	var siblings []string
	for _, c := range cpus {
		if c.Online && c.Core == pinnedCore && c.CPU != pinnedCPU {
			siblings = append(siblings, strconv.Itoa(c.CPU))
		}
	}
	if len(siblings) > 0 {
		return strings.Join(siblings, ",")
	}
	if hasOffline {
		return "offline"
	}
	return "none"
}

// CollectHostTopology executes `lscpu -e=CPU,CORE,ONLINE,MAXMHZ` and `uname -m` on Linux
// and builds a structured snapshot for JSON telemetry. Returns nil when `lscpu` fails.
func CollectHostTopology(ctx context.Context, cpuModel, affinity string) *HostTopology {
	arch := runtime.GOARCH
	if out, err := exec.CommandContext(ctx, "uname", "-m").Output(); err == nil {
		if trimmed := strings.TrimSpace(string(out)); trimmed != "" {
			arch = trimmed
		}
	}
	out, err := exec.CommandContext(ctx, "lscpu", "-e=CPU,CORE,ONLINE,MAXMHZ").Output()
	if err != nil {
		return nil
	}
	return ParseLSCPUTopology(string(out), cpuModel, arch, affinity)
}

// HostTopologyEqual reports whether two snapshots describe the same machine layout
// (ignoring `PinnedSibling`, which varies with each process's `taskset` CPU mask).
func HostTopologyEqual(a, b *HostTopology) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.CPUModel == b.CPUModel &&
		a.Arch == b.Arch &&
		a.OnlineCPUs == b.OnlineCPUs &&
		slices.Equal(a.CPUs, b.CPUs)
}

func compressCPUList(ids []int) string {
	if len(ids) == 0 {
		return "none"
	}
	sorted := slices.Clone(ids)
	slices.Sort(sorted)
	var parts []string
	start := sorted[0]
	prev := sorted[0]
	flush := func(a, b int) {
		if a == b {
			parts = append(parts, strconv.Itoa(a))
		} else {
			parts = append(parts, fmt.Sprintf("%d-%d", a, b))
		}
	}
	for _, id := range sorted[1:] {
		if id != prev+1 {
			flush(start, prev)
			start = id
		}
		prev = id
	}
	flush(start, prev)
	return strings.Join(parts, ", ")
}

// FormatHostCPUHeader formats the CPU hardware bullet from recorded `lscpu -e` data.
func FormatHostCPUHeader(topo *HostTopology, simdTier string) string {
	if topo == nil {
		return "- **CPU**: unrecorded."
	}
	detail := fmt.Sprintf("`%s`, %d online logical CPUs exposed by `lscpu`", topo.Arch, topo.OnlineCPUs)
	if tier := strings.TrimSpace(simdTier); tier != "" {
		detail += ", " + tier
	}
	return fmt.Sprintf("- **CPU**: `%s` (%s).", topo.CPUModel, detail)
}

// FormatHostTopologyBullet renders the pinned-execution bullet from `lscpu -e` rows:
// frequency tiers (`GHz`), offline CPU IDs, active SMT sibling pairs, and pinned-core status.
func FormatHostTopologyBullet(topo *HostTopology, affinity string) string {
	if topo == nil {
		return "- **Single-threaded, sequential, pinned execution**: host CPU topology not recorded in telemetry."
	}
	byMHz := make(map[int][]int)
	byCore := make(map[int][]int)
	var offline []int
	for _, c := range topo.CPUs {
		if !c.Online {
			offline = append(offline, c.CPU)
			continue
		}
		mhz := int(math.Round(c.MaxMHz))
		byMHz[mhz] = append(byMHz[mhz], c.CPU)
		if c.Core >= 0 {
			byCore[c.Core] = append(byCore[c.Core], c.CPU)
		}
	}

	var tiers []int
	for mhz := range byMHz {
		tiers = append(tiers, mhz)
	}
	slices.SortFunc(tiers, func(a, b int) int { return b - a })

	var tierParts []string
	for _, mhz := range tiers {
		if mhz > 0 {
			tierParts = append(tierParts, fmt.Sprintf("%.1f GHz on CPUs %s", float64(mhz)/1000.0, compressCPUList(byMHz[mhz])))
		} else {
			tierParts = append(tierParts, "CPUs "+compressCPUList(byMHz[mhz]))
		}
	}

	var coreIDs []int
	for cid := range byCore {
		coreIDs = append(coreIDs, cid)
	}
	slices.Sort(coreIDs)
	var siblingPairs []string
	for _, cid := range coreIDs {
		members := byCore[cid]
		if len(members) > 1 {
			slices.Sort(members)
			strs := make([]string, len(members))
			for i, m := range members {
				strs[i] = strconv.Itoa(m)
			}
			siblingPairs = append(siblingPairs, strings.Join(strs, "/"))
		}
	}

	var b strings.Builder
	b.WriteString("- **Single-threaded, sequential, pinned execution**: every solve runs single-threaded (`threads=1` in CBC, one goroutine in `gb.SolveCompiled`), all harnesses run with `workers=1` on the same Linux kernel, and each harness is pinned with `taskset` to the same core recorded above. ")
	fmt.Fprintf(&b, "Recorded `lscpu -e` telemetry lists %d online logical CPUs (%s)", topo.OnlineCPUs, strings.Join(tierParts, "; "))
	if len(offline) > 0 {
		fmt.Fprintf(&b, " and offline CPUs %s", compressCPUList(offline))
	}
	b.WriteString(". ")
	if len(siblingPairs) > 0 {
		fmt.Fprintf(&b, "Active hyperthread sibling pairs are %s, so pinned runs also require an idle sibling", strings.Join(siblingPairs, ", "))
	} else {
		b.WriteString("No active hyperthread sibling pairs are online")
	}
	if aff := strings.TrimSpace(affinity); aff != "" {
		sib := topo.PinnedSibling
		if sib == "" {
			sib = resolvePinnedSibling(topo.CPUs, aff)
		}
		fmt.Fprintf(&b, "; the recorded pinned CPU `%s` has sibling status `%s`.", aff, sib)
	} else {
		b.WriteString(".")
	}
	return b.String()
}
