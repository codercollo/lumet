package exposure

type FrozenSnapshot struct {
	StructureID int64  `json:"structure_id"`
	MethodLabel string `json:"method_label"`
	WeeklyP10   int    `json:"weekly_p10"`
	WeeklyP50   int    `json:"weekly_p50"`
	WeeklyP90   int    `json:"weekly_p90"`
	PriceKES    int    `json:"price_kes"`
}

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

func EffectiveCPM(priceKES int, weeklyAudience int, flightDays int) float64 {
	if weeklyAudience <= 0 || flightDays <= 0 {
		return 0
	}
	weeks := float64(flightDays) / 7.0
	return (float64(priceKES) / (float64(weeklyAudience) * weeks)) * 1000.0
}
