package exposure

import "time"

type CountRecord struct {
	StructureID int64
	DailyVolume int
	ObservedAt  time.Time
	Verified    bool
}

type CountCheckResult struct {
	Accepted bool
	Reason   string
}

func CheckCount(rec CountRecord, now time.Time) CountCheckResult {
	if rec.DailyVolume < 0 {
		return CountCheckResult{Accepted: false, Reason: "negative_volume"}
	}
	if rec.DailyVolume > 2_000_000 {
		return CountCheckResult{Accepted: false, Reason: "implausible_volume"}
	}
	if !rec.ObservedAt.IsZero() && rec.ObservedAt.After(now.Add(24*time.Hour)) {
		return CountCheckResult{Accepted: false, Reason: "future_timestamp"}
	}
	return CountCheckResult{Accepted: true, Reason: "ok"}
}
