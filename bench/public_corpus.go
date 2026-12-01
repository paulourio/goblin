package bench

import (
	"encoding/json/v2"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
)

// PublicInstanceSpec mirrors one entry of testdata/public/manifest.json.
type PublicInstanceSpec struct {
	ID                 string  `json:"id"`
	Collection         string  `json:"collection"`
	UpstreamName       string  `json:"upstream_name"`
	IsMIP              bool    `json:"is_mip"`
	NumVars            int     `json:"num_vars"`
	NumConstraints     int     `json:"num_constraints"`
	ReferenceObjective float64 `json:"reference_objective"`
	GoMaxNodes         int     `json:"go_max_nodes,omitzero"`
}

// PublicBenchResult holds repeated, order-alternating (AB/BA) interleaved timing
// measurements comparing pure-Go Goblin against in-process C++ CBC on one held-out
// public Netlib, MIPLIB 3.0, or COIN-OR instance pinned to a single core.
type PublicBenchResult struct {
	ID                 string        `json:"id"`
	Collection         string        `json:"collection"`
	UpstreamName       string        `json:"upstream_name"`
	IsMIP              bool          `json:"is_mip"`
	Sense              string        `json:"sense"`
	NumVars            int           `json:"num_vars"`
	NumConstraints     int           `json:"num_constraints"`
	ReferenceObjective float64       `json:"reference_objective"`
	Trials             int           `json:"trials"`
	TimeLimitMS        int           `json:"time_limit_ms"`
	PairedABBA         bool          `json:"paired_ab_ba"`
	GoStatus           string        `json:"go_status"`
	GoObjective        float64       `json:"go_objective"`
	GoBestBound        float64       `json:"go_best_bound"`
	GoNodes            int           `json:"go_nodes"`
	GoIterations       int           `json:"go_iterations"`
	GoCutsAdded        int           `json:"go_cuts_added"`
	GoMedianMS         float64       `json:"go_median_ms"`
	GoIQRMS            float64       `json:"go_iqr_ms"`
	GoMinMS            float64       `json:"go_min_ms"`
	GoMaxMS            float64       `json:"go_max_ms"`
	GoMeanMS           float64       `json:"go_mean_ms"`
	GoSDMS             float64       `json:"go_sd_ms"`
	GoTrialsMS         []float64     `json:"go_trials_ms"`
	CBCStatus          string        `json:"cbc_status"`
	CBCObjective       float64       `json:"cbc_objective"`
	CBCBestBound       float64       `json:"cbc_best_bound"`
	CBCNodes           int           `json:"cbc_nodes"`
	CBCIterations      int           `json:"cbc_iterations"`
	CBCMedianMS        float64       `json:"cbc_median_ms"`
	CBCIQRMS           float64       `json:"cbc_iqr_ms"`
	CBCMinMS           float64       `json:"cbc_min_ms"`
	CBCMaxMS           float64       `json:"cbc_max_ms"`
	CBCMeanMS          float64       `json:"cbc_mean_ms"`
	CBCSDMS            float64       `json:"cbc_sd_ms"`
	CBCTrialsMS        []float64     `json:"cbc_trials_ms"`
	ParityOK           bool          `json:"parity_ok"`
	SIMDEnabled        bool          `json:"simd_enabled"`
	SIMDTier           string        `json:"simd_tier,omitempty"`
	CPUModel           string        `json:"cpu_model,omitempty"`
	GOAMD64            string        `json:"goamd64,omitempty"`
	GitCommit          string        `json:"git_commit,omitempty"`
	GitDirty           bool          `json:"git_dirty,omitzero"`
	GoVersion          string        `json:"go_version,omitempty"`
	SourceFingerprint  string        `json:"source_fingerprint,omitempty"`
	CPUAffinity        string        `json:"cpu_affinity,omitempty"`
	HostTopology       *HostTopology `json:"host_topology,omitempty"`
	UnameRelease       string        `json:"uname_release,omitempty"`
	MeasuredAt         string        `json:"measured_at,omitempty"`
}

// LoadPublicManifest loads the held-out public benchmark manifest from dir.
func LoadPublicManifest(dir string) ([]PublicInstanceSpec, error) {
	path := filepath.Join(dir, "manifest.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read public manifest %s: %w", path, err)
	}
	var specs []PublicInstanceSpec
	if err := json.Unmarshal(raw, &specs); err != nil {
		return nil, fmt.Errorf("unmarshal public manifest %s: %w", path, err)
	}
	if len(specs) == 0 {
		return nil, fmt.Errorf("public manifest %s is empty", path)
	}
	return specs, nil
}

// SpreadStatsMS computes median, IQR (Q3-Q1), min, max, mean, and sample SD
// in milliseconds over a non-empty slice of positive durations in ms.
func SpreadStatsMS(samples []float64) (med, iqr, minV, maxV, mean, sd float64) {
	if len(samples) == 0 {
		return 0, 0, 0, 0, 0, 0
	}
	cp := slices.Clone(samples)
	slices.Sort(cp)
	n := len(cp)
	minV = cp[0]
	maxV = cp[n-1]
	med = percentileSorted(cp, 0.50)
	q1 := percentileSorted(cp, 0.25)
	q3 := percentileSorted(cp, 0.75)
	iqr = max(0.0, q3-q1)
	sum := 0.0
	for _, v := range cp {
		sum += v
	}
	mean = sum / float64(n)
	if n >= 2 {
		sq := 0.0
		for _, v := range cp {
			d := v - mean
			sq += d * d
		}
		sd = math.Sqrt(sq / float64(n-1))
	}
	return med, iqr, minV, maxV, mean, sd
}

func percentileSorted(sorted []float64, p float64) float64 {
	n := len(sorted)
	if n == 0 {
		return 0
	}
	if n == 1 {
		return sorted[0]
	}
	pos := p * float64(n-1)
	lo := int(math.Floor(pos))
	hi := int(math.Ceil(pos))
	if lo == hi {
		return sorted[lo]
	}
	frac := pos - float64(lo)
	return sorted[lo]*(1-frac) + sorted[hi]*frac
}

// CheckPublicParity verifies trial completeness, AB/BA pairing, spread invariants,
// and objective/bound parity against ReferenceObjective for one public benchmark entry.
func CheckPublicParity(r PublicBenchResult) []string {
	var errs []string
	if !r.PairedABBA {
		errs = append(errs, r.ID+": paired_ab_ba must be true")
	}
	if r.Trials < 3 {
		errs = append(errs, fmt.Sprintf("%s: trials=%d, want >= 3", r.ID, r.Trials))
	}
	if len(r.GoTrialsMS) != r.Trials || len(r.CBCTrialsMS) != r.Trials {
		errs = append(errs, fmt.Sprintf("%s: trial array lengths go=%d cbc=%d, want %d",
			r.ID, len(r.GoTrialsMS), len(r.CBCTrialsMS), r.Trials))
	}
	if r.GoMedianMS <= 0 || r.CBCMedianMS <= 0 {
		errs = append(errs, fmt.Sprintf("%s: non-positive median go=%g cbc=%g", r.ID, r.GoMedianMS, r.CBCMedianMS))
	}
	if r.GoMinMS > r.GoMedianMS+1e-9 || r.GoMedianMS > r.GoMaxMS+1e-9 || r.GoIQRMS < 0 {
		errs = append(errs, fmt.Sprintf("%s: invalid Go spread min=%g med=%g max=%g iqr=%g",
			r.ID, r.GoMinMS, r.GoMedianMS, r.GoMaxMS, r.GoIQRMS))
	}
	if r.CBCMinMS > r.CBCMedianMS+1e-9 || r.CBCMedianMS > r.CBCMaxMS+1e-9 || r.CBCIQRMS < 0 {
		errs = append(errs, fmt.Sprintf("%s: invalid CBC spread min=%g med=%g max=%g iqr=%g",
			r.ID, r.CBCMinMS, r.CBCMedianMS, r.CBCMaxMS, r.CBCIQRMS))
	}
	ref := r.ReferenceObjective
	scale := max(1.0, math.Abs(ref))
	checkObj := func(label, status string, obj, bound float64) {
		switch status {
		case "Optimal":
			if rel := math.Abs(obj-ref) / scale; rel > 1e-5 {
				errs = append(errs, fmt.Sprintf("%s/%s: objective=%.10g vs ref=%.10g (rel=%.2e)",
					r.ID, label, obj, ref, rel))
			}
		case "TimeLimit", "NodeLimit":
			if !math.IsNaN(bound) && !math.IsInf(bound, 0) {
				if r.Sense == "Maximize" {
					if bound < ref-1e-4*scale {
						errs = append(errs, fmt.Sprintf("%s/%s: invalid upper bound %.10g < ref %.10g",
							r.ID, label, bound, ref))
					}
				} else if bound > ref+1e-4*scale {
					errs = append(errs, fmt.Sprintf("%s/%s: invalid lower bound %.10g > ref %.10g",
						r.ID, label, bound, ref))
				}
			}
		default:
			errs = append(errs, fmt.Sprintf("%s/%s: unexpected status %q", r.ID, label, status))
		}
	}
	checkObj("go", r.GoStatus, r.GoObjective, r.GoBestBound)
	checkObj("cbc", r.CBCStatus, r.CBCObjective, r.CBCBestBound)
	if !r.ParityOK {
		errs = append(errs, r.ID+": parity_ok is false")
	}
	return errs
}
