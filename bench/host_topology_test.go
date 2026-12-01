package bench

import (
	"strings"
	"testing"
)

func TestParseAndFormatHostTopology(t *testing.T) {
	const sample = `CPU CORE ONLINE    MAXMHZ
  0    0    yes 5500.0000
  1    0    yes 5500.0000
  2    1    yes 5500.0000
  3    1    yes 5500.0000
  8    4    yes 5800.0000
  9    -     no         -
 16    8    yes 4300.0000
`
	topoOffline := ParseLSCPUTopology(sample, "Test CPU", "x86_64", "8")
	if topoOffline == nil {
		t.Fatal("expected non-nil HostTopology")
	}
	if topoOffline.OnlineCPUs != 6 || topoOffline.PinnedSibling != "offline" {
		t.Fatalf("got online=%d sibling=%q, want 6 and offline", topoOffline.OnlineCPUs, topoOffline.PinnedSibling)
	}

	topoOnline := ParseLSCPUTopology(sample, "Test CPU", "x86_64", "2")
	if topoOnline == nil || topoOnline.PinnedSibling != "3" {
		t.Fatalf("got sibling=%v, want 3", topoOnline)
	}
	if !HostTopologyEqual(topoOffline, topoOnline) {
		t.Fatal("expected HostTopologyEqual to match identical machine layout across different pinned CPUs")
	}

	hdr := FormatHostCPUHeader(topoOffline, "AVX2")
	if !strings.Contains(hdr, "`Test CPU`") || !strings.Contains(hdr, "6 online logical CPUs") || !strings.Contains(hdr, "AVX2") {
		t.Fatalf("unexpected header: %s", hdr)
	}
	bullet := FormatHostTopologyBullet(topoOffline, "8")
	for _, want := range []string{"5.8 GHz on CPUs 8", "5.5 GHz on CPUs 0-3", "4.3 GHz on CPUs 16", "offline CPUs 9", "0/1, 2/3", "pinned CPU `8`", "sibling status `offline`"} {
		if !strings.Contains(bullet, want) {
			t.Fatalf("bullet missing %q:\n%s", want, bullet)
		}
	}
}

func TestSyncMarkdownDetectsHostTopologyDrift(t *testing.T) {
	topo := ParseLSCPUTopology("CPU CORE ONLINE MAXMHZ\n0 0 yes 5500.0\n1 0 yes 5500.0\n", "Mock CPU", "x86_64", "0")
	tb := &TelemetryBundle{
		Python: map[string]PythonBaselineEntry{
			"p1": {GitCommit: "abc", SourceFingerprint: "fp1", UnameRelease: "6.18", CPUAffinity: "0", HostTopology: topo},
		},
		SciPyAssign: map[string]SciPyAssignEntry{
			"a1": {GitCommit: "abc", SourceFingerprint: "fp1", UnameRelease: "6.18", CPUAffinity: "0", HostTopology: topo},
		},
		Scalar: map[string]ProblemBenchResult{
			"p1": {GitCommit: "abc", SourceFingerprint: "fp1", GoVersion: "go1.27.3", UnameRelease: "6.18", CPUAffinity: "0", HostTopology: topo},
		},
		SIMD: map[string]ProblemBenchResult{
			"p1": {GitCommit: "abc", SourceFingerprint: "fp1", GoVersion: "go1.27.3-X:simd", SIMDEnabled: true, SIMDTier: "AVX2", UnameRelease: "6.18", CPUAffinity: "0", HostTopology: topo},
		},
		AssignScalar: map[string]AssignBenchResult{
			"a1": {GitCommit: "abc", SourceFingerprint: "fp1", GoVersion: "go1.27.3", UnameRelease: "6.18", CPUAffinity: "0", HostTopology: topo},
		},
		AssignSIMD: map[string]AssignBenchResult{
			"a1": {GitCommit: "abc", SourceFingerprint: "fp1", GoVersion: "go1.27.3-X:simd", SIMDEnabled: true, UnameRelease: "6.18", CPUAffinity: "0", HostTopology: topo},
		},
		BinarySize: map[string]BinarySizeEntry{
			"goblin_default": {GitCommit: "abc", SourceFingerprint: "fp1", DefaultGoVersion: "go1.27.3", SIMDGoVersion: "go1.27.3-X:simd", UnameRelease: "6.18"},
		},
		MAD: map[string]MADBenchResult{
			"m1": {GitCommit: "abc", SourceFingerprint: "fp1", GoVersion: "go1.27.3", UnameRelease: "6.18", CPUAffinity: "0", HostTopology: topo},
		},
		PythonMAD: map[string]PythonMADBaselineEntry{
			"m1": {GitCommit: "abc", SourceFingerprint: "fp1", UnameRelease: "6.18", CPUAffinity: "0", HostTopology: topo},
		},
	}
	staleDoc := "<!-- BEGIN GENERATED:HOST_HARDWARE_BULLET -->\n- **CPU**: `Stale CPU`.\n<!-- END GENERATED:HOST_HARDWARE_BULLET -->\n" +
		"<!-- BEGIN GENERATED:HOST_TOPOLOGY_BULLET -->\n- **Single-threaded, sequential, pinned execution**: stale.\n<!-- END GENERATED:HOST_TOPOLOGY_BULLET -->\n"
	synced, err := SyncMarkdownContent(staleDoc, tb)
	if err != nil {
		t.Fatalf("SyncMarkdownContent: %v", err)
	}
	if synced == staleDoc {
		t.Fatal("expected SyncMarkdownContent to detect and replace stale host topology bullets")
	}
	if !strings.Contains(synced, "`Mock CPU`") || !strings.Contains(synced, "sibling status `1`") {
		t.Fatalf("unexpected synced topology doc:\n%s", synced)
	}
}
