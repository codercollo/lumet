package exposure

type Summary struct {
	TotalStructures       int     `json:"total_structures"`
	CalibratedStructures  int     `json:"calibrated_structures"`
	TotalDailyImpressions int     `json:"total_daily_impressions"`
	AverageConfidence     float64 `json:"average_confidence"`
}

func Summarize(estimates []Estimate) Summary {
	if len(estimates) == 0 {
		return Summary{}
	}
	var totalDaily int
	var sumConf float64
	var calibrated int
	for _, e := range estimates {
		totalDaily += e.DailyImpressions
		sumConf += e.ConfidenceScore
		if e.Method == MethodManualCount || e.Method == MethodTrafficSensor {
			calibrated++
		}
	}
	return Summary{
		TotalStructures:       len(estimates),
		CalibratedStructures:  calibrated,
		TotalDailyImpressions: totalDaily,
		AverageConfidence:     sumConf / float64(len(estimates)),
	}
}
